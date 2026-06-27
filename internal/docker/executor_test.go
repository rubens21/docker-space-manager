package docker

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/api/types/container"
)

type fakeDockerAPI struct {
	stoppedContainers   []string
	removedContainers   []string
	removedNetworks     []string
	removedVolumes      []string
	removedImages       []string
	failContainerStop   string
	failContainerRemove string
	failNetworkRemove   string
	failVolumeRemove    string
	failImageRemove     string
}

func (f *fakeDockerAPI) ContainerStop(_ context.Context, containerID string, _ container.StopOptions) error {
	if containerID == f.failContainerStop {
		return errors.New("stop failed")
	}
	f.stoppedContainers = append(f.stoppedContainers, containerID)
	return nil
}

func (f *fakeDockerAPI) ContainerRemove(_ context.Context, containerID string, _ types.ContainerRemoveOptions) error {
	if containerID == f.failContainerRemove {
		return errors.New("remove failed")
	}
	f.removedContainers = append(f.removedContainers, containerID)
	return nil
}

func (f *fakeDockerAPI) NetworkRemove(_ context.Context, networkID string) error {
	if networkID == f.failNetworkRemove {
		return errors.New("network remove failed")
	}
	f.removedNetworks = append(f.removedNetworks, networkID)
	return nil
}

func (f *fakeDockerAPI) VolumeRemove(_ context.Context, volumeID string, _ bool) error {
	if volumeID == f.failVolumeRemove {
		return errors.New("volume remove failed")
	}
	f.removedVolumes = append(f.removedVolumes, volumeID)
	return nil
}

func (f *fakeDockerAPI) ImageRemove(_ context.Context, imageID string, _ types.ImageRemoveOptions) ([]types.ImageDeleteResponseItem, error) {
	if imageID == f.failImageRemove {
		return nil, errors.New("image remove failed")
	}
	f.removedImages = append(f.removedImages, imageID)
	return nil, nil
}

func TestExecuteDeletionsOrder(t *testing.T) {
	api := &fakeDockerAPI{}
	plan := DeletionPlan{
		Containers: []Container{{ID: "c1", Name: "web", State: "exited"}},
		Networks:   []Network{{ID: "n1", Name: "app_default"}},
		Volumes:    []Volume{{Name: "app_data"}},
		Images:     []Image{{Repository: "redis", Tag: "7", ID: "img1"}},
	}

	result := executeDeletions(context.Background(), api, plan)

	if len(result.Errors) != 0 {
		t.Fatalf("unexpected errors: %v", result.Errors)
	}
	if len(result.Lines) != 4 {
		t.Fatalf("expected 4 result lines, got %d", len(result.Lines))
	}

	wantOrder := [][]string{
		api.removedContainers,
		api.removedNetworks,
		api.removedVolumes,
		api.removedImages,
	}
	for i, got := range wantOrder {
		if len(got) != 1 {
			t.Fatalf("step %d: expected 1 removal, got %v", i, got)
		}
	}

	if api.removedImages[0] != "redis:7" {
		t.Fatalf("image remove ref = %q, want redis:7", api.removedImages[0])
	}
}

func TestExecuteDeletionsStopsRunningContainer(t *testing.T) {
	api := &fakeDockerAPI{}
	plan := DeletionPlan{
		Containers: []Container{{ID: "c1", Name: "web", State: "running"}},
	}

	result := executeDeletions(context.Background(), api, plan)
	if len(result.Errors) != 0 {
		t.Fatalf("unexpected errors: %v", result.Errors)
	}
	if len(api.stoppedContainers) != 1 || api.stoppedContainers[0] != "c1" {
		t.Fatalf("stopped = %v, want [c1]", api.stoppedContainers)
	}
}

func TestExecuteDeletionsDanglingImageUsesID(t *testing.T) {
	api := &fakeDockerAPI{}
	plan := DeletionPlan{
		Images: []Image{{Repository: "<none>", Tag: "<none>", ID: "deadbeef1234"}},
	}

	result := executeDeletions(context.Background(), api, plan)
	if len(result.Errors) != 0 {
		t.Fatalf("unexpected errors: %v", result.Errors)
	}
	if len(api.removedImages) != 1 || api.removedImages[0] != "deadbeef1234" {
		t.Fatalf("removedImages = %v, want [deadbeef1234]", api.removedImages)
	}
}

func TestExecuteDeletionsContinuesOnError(t *testing.T) {
	api := &fakeDockerAPI{failNetworkRemove: "n1"}
	plan := DeletionPlan{
		Containers: []Container{{ID: "c1", Name: "web", State: "exited"}},
		Networks:   []Network{{ID: "n1", Name: "bad_net"}},
		Volumes:    []Volume{{Name: "keep_vol"}},
	}

	result := executeDeletions(context.Background(), api, plan)

	if len(result.Errors) != 1 {
		t.Fatalf("expected 1 error, got %d: %v", len(result.Errors), result.Errors)
	}
	if len(api.removedContainers) != 1 {
		t.Fatal("expected container removal to succeed before network failure")
	}
	if len(api.removedVolumes) != 1 {
		t.Fatal("expected volume removal to continue after network failure")
	}
	if len(result.Lines) != 3 {
		t.Fatalf("expected 3 result lines, got %d", len(result.Lines))
	}
	if !strings.HasPrefix(result.Lines[1], "✗") {
		t.Fatalf("expected failure line for network, got %q", result.Lines[1])
	}
}

func TestExecuteDeletionsErrorMessages(t *testing.T) {
	api := &fakeDockerAPI{failVolumeRemove: "data"}
	plan := DeletionPlan{
		Volumes: []Volume{{Name: "data"}},
	}

	result := executeDeletions(context.Background(), api, plan)
	if len(result.Errors) != 1 {
		t.Fatalf("expected 1 error, got %v", result.Errors)
	}
	want := fmt.Sprintf("remove volume %s: volume remove failed", "data")
	if result.Errors[0] != want {
		t.Fatalf("error = %q, want %q", result.Errors[0], want)
	}
}
