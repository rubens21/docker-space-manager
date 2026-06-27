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

// ExecuteDeletions removes resources in order: containers, networks, volumes, images.
// Failures are recorded and processing continues.
func (c *Client) ExecuteDeletions(ctx context.Context, plan DeletionPlan) ExecuteResult {
	var result ExecuteResult

	for _, ctr := range plan.Containers {
		line, err := c.removeContainer(ctx, ctr)
		if err != nil {
			result.Errors = append(result.Errors, err.Error())
			result.Lines = append(result.Lines, "✗ "+err.Error())
			continue
		}
		result.Lines = append(result.Lines, "✓ "+line)
	}

	for _, net := range plan.Networks {
		line, err := c.removeNetwork(ctx, net)
		if err != nil {
			result.Errors = append(result.Errors, err.Error())
			result.Lines = append(result.Lines, "✗ "+err.Error())
			continue
		}
		result.Lines = append(result.Lines, "✓ "+line)
	}

	for _, vol := range plan.Volumes {
		line, err := c.removeVolume(ctx, vol)
		if err != nil {
			result.Errors = append(result.Errors, err.Error())
			result.Lines = append(result.Lines, "✗ "+err.Error())
			continue
		}
		result.Lines = append(result.Lines, "✓ "+line)
	}

	for _, img := range plan.Images {
		line, err := c.removeImage(ctx, img)
		if err != nil {
			result.Errors = append(result.Errors, err.Error())
			result.Lines = append(result.Lines, "✗ "+err.Error())
			continue
		}
		result.Lines = append(result.Lines, "✓ "+line)
	}

	return result
}

func (c *Client) removeContainer(ctx context.Context, ctr Container) (string, error) {
	if ctr.Running() {
		timeout := 10
		if err := c.cli.ContainerStop(ctx, ctr.ID, container.StopOptions{Timeout: &timeout}); err != nil {
			return "", fmt.Errorf("stop container %s: %w", ctr.Name, err)
		}
	}

	if err := c.cli.ContainerRemove(ctx, ctr.ID, types.ContainerRemoveOptions{Force: true}); err != nil {
		return "", fmt.Errorf("remove container %s: %w", ctr.Name, err)
	}

	return fmt.Sprintf("removed container %s", ctr.Name), nil
}

func (c *Client) removeNetwork(ctx context.Context, net Network) (string, error) {
	if err := c.cli.NetworkRemove(ctx, net.ID); err != nil {
		return "", fmt.Errorf("remove network %s: %w", net.Name, err)
	}
	return fmt.Sprintf("removed network %s", net.Name), nil
}

func (c *Client) removeVolume(ctx context.Context, vol Volume) (string, error) {
	if err := c.cli.VolumeRemove(ctx, vol.Name, true); err != nil {
		return "", fmt.Errorf("remove volume %s: %w", vol.Name, err)
	}
	return fmt.Sprintf("removed volume %s", vol.Name), nil
}

func (c *Client) removeImage(ctx context.Context, img Image) (string, error) {
	ref := img.Ref()
	if img.Repository == "<none>" {
		ref = img.ID
	}

	_, err := c.cli.ImageRemove(ctx, ref, types.ImageRemoveOptions{
		Force:         true,
		PruneChildren: true,
	})
	if err != nil {
		return "", fmt.Errorf("remove image %s: %w", ref, err)
	}

	return fmt.Sprintf("removed image %s", ref), nil
}