package docker

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/api/types/volume"
	"github.com/rubens/docker-space-manager/internal/config"
)

const composeProjectLabel = "com.docker.compose.project"

var systemNetworks = map[string]struct{}{
	"bridge": {},
	"host":   {},
	"none":   {},
}

// Image is a local Docker image candidate for review.
type Image struct {
	ID         string
	Repository string
	Tag        string
	Size       int64
	Created    time.Time
}

// Ref returns repository:tag.
func (i Image) Ref() string {
	return i.Repository + ":" + i.Tag
}

// Container is a Docker container candidate for review.
type Container struct {
	ID             string
	Name           string
	Status         string
	State          string
	Image          string
	ComposeProject string
}

// Running reports whether the container is currently running.
func (c Container) Running() bool {
	return c.State == "running"
}

// Volume is a Docker volume candidate for review.
type Volume struct {
	Name       string
	Driver     string
	Mountpoint string
	Created    time.Time
	Labels     map[string]string
	Context    VolumeContext
}

// Network is a Docker network candidate for review.
type Network struct {
	ID             string
	Name           string
	Driver         string
	Scope          string
	ConnectedCount int
}

// Resources holds all non-whitelisted Docker resources discovered on the host.
type Resources struct {
	Images     []Image
	Containers []Container
	Volumes    []Volume
	Networks   []Network
}

// ListResources fetches images, containers, volumes, and networks, excluding
// entries that match the config whitelist and built-in system networks.
func (c *Client) ListResources(ctx context.Context, cfg *config.Config) (*Resources, error) {
	images, err := c.ListImages(ctx, cfg)
	if err != nil {
		return nil, err
	}
	containers, err := c.ListContainers(ctx, cfg)
	if err != nil {
		return nil, err
	}
	volumes, err := c.ListVolumes(ctx, cfg)
	if err != nil {
		return nil, err
	}
	networks, err := c.ListNetworks(ctx, cfg)
	if err != nil {
		return nil, err
	}

	return &Resources{
		Images:     images,
		Containers: containers,
		Volumes:    volumes,
		Networks:   networks,
	}, nil
}

// ListImages returns local images not covered by the image whitelist.
func (c *Client) ListImages(ctx context.Context, cfg *config.Config) ([]Image, error) {
	summaries, err := c.cli.ImageList(ctx, types.ImageListOptions{All: true})
	if err != nil {
		return nil, fmt.Errorf("list images: %w", err)
	}

	var images []Image
	for _, summary := range summaries {
		if len(summary.RepoTags) == 0 {
			if !cfg.IncludeDanglingImages {
				continue
			}
			img := Image{
				ID:         shortID(summary.ID),
				Repository: "<none>",
				Tag:        "<none>",
				Size:       summary.Size,
				Created:    time.Unix(summary.Created, 0),
			}
			if !cfg.IsImageWhitelisted(img.Repository, img.Tag) && !cfg.IsImageIDWhitelisted(img.ID) {
				images = append(images, img)
			}
			continue
		}

		for _, ref := range summary.RepoTags {
			repository, tag := parseRepoTag(ref)
			if cfg.IsImageWhitelisted(repository, tag) {
				continue
			}
			images = append(images, Image{
				ID:         shortID(summary.ID),
				Repository: repository,
				Tag:        tag,
				Size:       summary.Size,
				Created:    time.Unix(summary.Created, 0),
			})
		}
	}

	return images, nil
}

// ListContainers returns all containers not covered by the container whitelist.
func (c *Client) ListContainers(ctx context.Context, cfg *config.Config) ([]Container, error) {
	summaries, err := c.cli.ContainerList(ctx, types.ContainerListOptions{All: true})
	if err != nil {
		return nil, fmt.Errorf("list containers: %w", err)
	}

	var containers []Container
	for _, summary := range summaries {
		name := containerName(summary.Names)
		if cfg.IsContainerWhitelisted(name) {
			continue
		}

		containers = append(containers, Container{
			ID:             shortID(summary.ID),
			Name:           name,
			Status:         summary.Status,
			State:          summary.State,
			Image:          summary.Image,
			ComposeProject: summary.Labels[composeProjectLabel],
		})
	}

	return containers, nil
}

// ListVolumes returns all volumes not covered by the volume whitelist.
func (c *Client) ListVolumes(ctx context.Context, cfg *config.Config) ([]Volume, error) {
	list, err := c.cli.VolumeList(ctx, volume.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("list volumes: %w", err)
	}

	var volumes []Volume
	for _, v := range list.Volumes {
		if cfg.IsVolumeWhitelisted(v.Name) {
			continue
		}

		created := time.Time{}
		if v.CreatedAt != "" {
			if t, err := time.Parse(time.RFC3339Nano, v.CreatedAt); err == nil {
				created = t
			}
		}

		volumes = append(volumes, Volume{
			Name:       v.Name,
			Driver:     v.Driver,
			Mountpoint: v.Mountpoint,
			Created:    created,
			Labels:     v.Labels,
		})
	}

	if err := c.enrichVolumes(ctx, volumes); err != nil {
		return nil, err
	}

	return volumes, nil
}

// ListNetworks returns user-defined networks not covered by the network whitelist.
// Built-in networks (bridge, host, none) are always excluded.
func (c *Client) ListNetworks(ctx context.Context, cfg *config.Config) ([]Network, error) {
	summaries, err := c.cli.NetworkList(ctx, types.NetworkListOptions{})
	if err != nil {
		return nil, fmt.Errorf("list networks: %w", err)
	}

	var networks []Network
	for _, summary := range summaries {
		if isSystemNetwork(summary.Name) {
			continue
		}
		if cfg.IsNetworkWhitelisted(summary.Name) {
			continue
		}

		networks = append(networks, Network{
			ID:             shortID(summary.ID),
			Name:           summary.Name,
			Driver:         summary.Driver,
			Scope:          summary.Scope,
			ConnectedCount: len(summary.Containers),
		})
	}

	return networks, nil
}

func shortID(id string) string {
	id = strings.TrimPrefix(id, "sha256:")
	if len(id) > 12 {
		return id[:12]
	}
	return id
}

func parseRepoTag(ref string) (repository, tag string) {
	if ref == "" {
		return "<none>", "<none>"
	}

	idx := strings.LastIndex(ref, ":")
	if idx == -1 {
		return ref, "latest"
	}

	repository = ref[:idx]
	tag = ref[idx+1:]
	if strings.Contains(repository, "@") {
		return "<none>", "<none>"
	}

	return repository, tag
}

func containerName(names []string) string {
	if len(names) == 0 {
		return ""
	}
	return strings.TrimPrefix(names[0], "/")
}

func isSystemNetwork(name string) bool {
	_, ok := systemNetworks[name]
	return ok
}
