package docker

import (
	"context"
	"fmt"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/api/types/container"
)

// DeletionPlan lists resources to remove in dependency-safe order.
type DeletionPlan struct {
	Containers []Container
	Networks   []Network
	Volumes    []Volume
	Images     []Image
}

// ExecuteResult collects per-resource outcomes from a deletion run.
type ExecuteResult struct {
	Lines  []string
	Errors []string
}

type dockerAPI interface {
	ContainerStop(ctx context.Context, containerID string, options container.StopOptions) error
	ContainerRemove(ctx context.Context, containerID string, options types.ContainerRemoveOptions) error
	NetworkRemove(ctx context.Context, networkID string) error
	VolumeRemove(ctx context.Context, volumeID string, force bool) error
	ImageRemove(ctx context.Context, imageID string, options types.ImageRemoveOptions) ([]types.ImageDeleteResponseItem, error)
}

// ExecuteDeletions removes resources in order: containers, networks, volumes, images.
// Failures are recorded and processing continues.
func (c *Client) ExecuteDeletions(ctx context.Context, plan DeletionPlan) ExecuteResult {
	return executeDeletions(ctx, c.cli, plan)
}

func executeDeletions(ctx context.Context, api dockerAPI, plan DeletionPlan) ExecuteResult {
	var result ExecuteResult

	for _, ctr := range plan.Containers {
		line, err := removeContainer(ctx, api, ctr)
		if err != nil {
			result.Errors = append(result.Errors, err.Error())
			result.Lines = append(result.Lines, "✗ "+err.Error())
			continue
		}
		result.Lines = append(result.Lines, "✓ "+line)
	}

	for _, net := range plan.Networks {
		line, err := removeNetwork(ctx, api, net)
		if err != nil {
			result.Errors = append(result.Errors, err.Error())
			result.Lines = append(result.Lines, "✗ "+err.Error())
			continue
		}
		result.Lines = append(result.Lines, "✓ "+line)
	}

	for _, vol := range plan.Volumes {
		line, err := removeVolume(ctx, api, vol)
		if err != nil {
			result.Errors = append(result.Errors, err.Error())
			result.Lines = append(result.Lines, "✗ "+err.Error())
			continue
		}
		result.Lines = append(result.Lines, "✓ "+line)
	}

	for _, img := range plan.Images {
		line, err := removeImage(ctx, api, img)
		if err != nil {
			result.Errors = append(result.Errors, err.Error())
			result.Lines = append(result.Lines, "✗ "+err.Error())
			continue
		}
		result.Lines = append(result.Lines, "✓ "+line)
	}

	return result
}

func removeContainer(ctx context.Context, api dockerAPI, ctr Container) (string, error) {
	if ctr.Running() {
		timeout := 10
		if err := api.ContainerStop(ctx, ctr.ID, container.StopOptions{Timeout: &timeout}); err != nil {
			return "", fmt.Errorf("stop container %s: %w", ctr.Name, err)
		}
	}

	if err := api.ContainerRemove(ctx, ctr.ID, types.ContainerRemoveOptions{Force: true}); err != nil {
		return "", fmt.Errorf("remove container %s: %w", ctr.Name, err)
	}

	return fmt.Sprintf("removed container %s", ctr.Name), nil
}

func removeNetwork(ctx context.Context, api dockerAPI, net Network) (string, error) {
	if err := api.NetworkRemove(ctx, net.ID); err != nil {
		return "", fmt.Errorf("remove network %s: %w", net.Name, err)
	}
	return fmt.Sprintf("removed network %s", net.Name), nil
}

func removeVolume(ctx context.Context, api dockerAPI, vol Volume) (string, error) {
	if err := api.VolumeRemove(ctx, vol.Name, true); err != nil {
		return "", fmt.Errorf("remove volume %s: %w", vol.Name, err)
	}
	return fmt.Sprintf("removed volume %s", vol.Name), nil
}

func removeImage(ctx context.Context, api dockerAPI, img Image) (string, error) {
	ref := img.Ref()
	if img.Repository == "<none>" {
		ref = img.ID
	}

	_, err := api.ImageRemove(ctx, ref, types.ImageRemoveOptions{
		Force:         true,
		PruneChildren: true,
	})
	if err != nil {
		return "", fmt.Errorf("remove image %s: %w", ref, err)
	}

	return fmt.Sprintf("removed image %s", ref), nil
}
