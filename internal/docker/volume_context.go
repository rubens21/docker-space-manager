package docker

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/docker/docker/api/types"
	"github.com/docker/go-units"
)

const (
	composeServiceLabel     = "com.docker.compose.service"
	composeVolumeLabel      = "com.docker.compose.volume"
	composeWorkingDirLabel  = "com.docker.compose.project.working_dir"
	composeConfigFilesLabel = "com.docker.compose.project.config_files"
)

// VolumeContext holds enriched metadata to help identify opaque volume names.
type VolumeContext struct {
	Project         string
	Service         string
	ComposeVolume   string
	WorkingDir      string
	ConfigFiles     string
	UsedBy          []string
	InferredProject string
	Size            int64 // bytes; -1 when unavailable
}

// Description formats context for the TUI description line.
func (vc VolumeContext) Description(mountpoint string) string {
	var parts []string
	if vc.Project != "" {
		parts = append(parts, "project="+vc.Project)
	}
	if vc.Service != "" {
		parts = append(parts, "service="+vc.Service)
	}
	if len(vc.UsedBy) > 0 {
		parts = append(parts, fmt.Sprintf("used_by=[%s]", strings.Join(vc.UsedBy, ", ")))
	}
	if vc.WorkingDir != "" {
		parts = append(parts, "dir="+shortenHomePath(vc.WorkingDir))
	} else if !vc.hasComposeContext() && mountpoint != "" {
		parts = append(parts, "mountpoint="+truncatePath(mountpoint, 60))
	}
	if vc.Size >= 0 {
		parts = append(parts, "size="+formatVolumeSize(vc.Size))
	}
	return strings.Join(parts, "  ")
}

func (vc VolumeContext) hasComposeContext() bool {
	return vc.Project != "" ||
		vc.Service != "" ||
		vc.ComposeVolume != "" ||
		vc.WorkingDir != "" ||
		vc.ConfigFiles != ""
}

type containerRef struct {
	name    string
	project string
	service string
}

func extractComposeLabels(labels map[string]string) (project, service, composeVolume, workingDir, configFiles string) {
	if labels == nil {
		return
	}
	return labels[composeProjectLabel],
		labels[composeServiceLabel],
		labels[composeVolumeLabel],
		labels[composeWorkingDirLabel],
		labels[composeConfigFilesLabel]
}

// inferProjectFromVolumeName applies the Compose named-volume heuristic:
// "{project}_{suffix}" → project is the segment before the first underscore.
func inferProjectFromVolumeName(name string) string {
	idx := strings.Index(name, "_")
	if idx <= 0 {
		return ""
	}
	return name[:idx]
}

func buildVolumeContext(v Volume, sizes map[string]int64, containerIndex map[string][]containerRef) VolumeContext {
	project, service, composeVol, workingDir, configFiles := extractComposeLabels(v.Labels)

	vc := VolumeContext{
		Project:       project,
		Service:       service,
		ComposeVolume: composeVol,
		WorkingDir:    workingDir,
		ConfigFiles:   configFiles,
	}

	if size, ok := sizes[v.Name]; ok {
		vc.Size = size
	} else {
		vc.Size = -1
	}

	seen := make(map[string]struct{})
	for _, ref := range containerIndex[v.Name] {
		if _, ok := seen[ref.name]; !ok {
			seen[ref.name] = struct{}{}
			vc.UsedBy = append(vc.UsedBy, ref.name)
		}
		if vc.Project == "" && ref.project != "" {
			vc.Project = ref.project
		}
		if vc.Service == "" && ref.service != "" {
			vc.Service = ref.service
		}
	}

	if vc.Project == "" {
		if inferred := inferProjectFromVolumeName(v.Name); inferred != "" {
			vc.InferredProject = inferred
			vc.Project = inferred
		}
	}

	return vc
}

func (c *Client) enrichVolumes(ctx context.Context, volumes []Volume) error {
	if len(volumes) == 0 {
		return nil
	}

	sizes, err := c.buildVolumeUsageIndex(ctx)
	if err != nil {
		return err
	}

	containerIndex, err := c.buildVolumeContainerIndex(ctx)
	if err != nil {
		return err
	}

	for i := range volumes {
		volumes[i].Context = buildVolumeContext(volumes[i], sizes, containerIndex)
	}
	return nil
}

func (c *Client) buildVolumeUsageIndex(ctx context.Context) (map[string]int64, error) {
	du, err := c.cli.DiskUsage(ctx, types.DiskUsageOptions{
		Types: []types.DiskUsageObject{types.VolumeObject},
	})
	if err != nil {
		return nil, fmt.Errorf("volume disk usage: %w", err)
	}

	sizes := make(map[string]int64, len(du.Volumes))
	for _, v := range du.Volumes {
		if v == nil || v.UsageData == nil || v.UsageData.Size < 0 {
			continue
		}
		sizes[v.Name] = v.UsageData.Size
	}
	return sizes, nil
}

func (c *Client) buildVolumeContainerIndex(ctx context.Context) (map[string][]containerRef, error) {
	summaries, err := c.cli.ContainerList(ctx, types.ContainerListOptions{All: true})
	if err != nil {
		return nil, fmt.Errorf("list containers for volume context: %w", err)
	}

	index := make(map[string][]containerRef)
	for _, summary := range summaries {
		inspect, err := c.cli.ContainerInspect(ctx, summary.ID)
		if err != nil {
			continue
		}

		name := strings.TrimPrefix(inspect.Name, "/")
		project, service := "", ""
		if inspect.Config != nil && inspect.Config.Labels != nil {
			project, service, _, _, _ = extractComposeLabels(inspect.Config.Labels)
		}

		ref := containerRef{name: name, project: project, service: service}
		for _, mp := range inspect.Mounts {
			if mp.Name == "" {
				continue
			}
			index[mp.Name] = append(index[mp.Name], ref)
		}
	}
	return index, nil
}

func formatVolumeSize(size int64) string {
	return units.HumanSize(float64(size))
}

func shortenHomePath(path string) string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" || !strings.HasPrefix(path, home) {
		return path
	}
	return "~" + strings.TrimPrefix(path, home)
}

func truncatePath(path string, maxLen int) string {
	if len(path) <= maxLen {
		return path
	}
	return "..." + path[len(path)-maxLen+3:]
}
