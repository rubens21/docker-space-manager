package ui

import (
	"fmt"
	"strings"

	"github.com/docker/go-units"
	"github.com/rubens/docker-space-manager/internal/docker"
)

type decidedImage struct {
	docker.Image
	action Action
}

type decidedContainer struct {
	docker.Container
	action Action
}

type decidedVolume struct {
	docker.Volume
	action Action
}

type decidedNetwork struct {
	docker.Network
	action Action
}

func initImageDecisions(images []docker.Image) []decidedImage {
	out := make([]decidedImage, len(images))
	for i, img := range images {
		out[i] = decidedImage{Image: img, action: ActionDelete}
	}
	return out
}

func initContainerDecisions(containers []docker.Container) []decidedContainer {
	out := make([]decidedContainer, len(containers))
	for i, c := range containers {
		out[i] = decidedContainer{Container: c, action: ActionDelete}
	}
	return out
}

func initVolumeDecisions(volumes []docker.Volume) []decidedVolume {
	out := make([]decidedVolume, len(volumes))
	for i, v := range volumes {
		out[i] = decidedVolume{Volume: v, action: ActionDelete}
	}
	return out
}

func initNetworkDecisions(networks []docker.Network) []decidedNetwork {
	out := make([]decidedNetwork, len(networks))
	for i, n := range networks {
		out[i] = decidedNetwork{Network: n, action: ActionDelete}
	}
	return out
}

func syncImageDecisions(decisions []decidedImage, entries []ResourceEntry) {
	for i := range decisions {
		if i < len(entries) {
			decisions[i].action = entries[i].Action
		}
	}
}

func syncContainerDecisions(decisions []decidedContainer, entries []ResourceEntry) {
	for i := range decisions {
		if i < len(entries) {
			decisions[i].action = entries[i].Action
		}
	}
}

func syncVolumeDecisions(decisions []decidedVolume, entries []ResourceEntry) {
	for i := range decisions {
		if i < len(entries) {
			decisions[i].action = entries[i].Action
		}
	}
}

func syncNetworkDecisions(decisions []decidedNetwork, entries []ResourceEntry) {
	for i := range decisions {
		if i < len(entries) {
			decisions[i].action = entries[i].Action
		}
	}
}

func imageList(decisions []decidedImage, width, height int) ResourceList {
	entries := make([]ResourceEntry, len(decisions))
	for i, d := range decisions {
		entries[i] = imageEntry(d.Image)
		entries[i].Action = d.action
	}
	return NewResourceList("Images (step 1/4)", entries, width, height)
}

func containerList(decisions []decidedContainer, width, height int) ResourceList {
	entries := make([]ResourceEntry, len(decisions))
	for i, d := range decisions {
		entries[i] = containerEntry(d.Container)
		entries[i].Action = d.action
	}
	return NewResourceList("Containers (step 2/4)", entries, width, height)
}

func volumeList(decisions []decidedVolume, width, height int) ResourceList {
	entries := make([]ResourceEntry, len(decisions))
	for i, d := range decisions {
		entries[i] = volumeEntry(d.Volume)
		entries[i].Action = d.action
	}
	return NewResourceList("Volumes (step 3/4)", entries, width, height)
}

func networkList(decisions []decidedNetwork, width, height int) ResourceList {
	entries := make([]ResourceEntry, len(decisions))
	for i, d := range decisions {
		entries[i] = networkEntry(d.Network)
		entries[i].Action = d.action
	}
	return NewResourceList("Networks (step 4/4)", entries, width, height)
}

func imageEntry(img docker.Image) ResourceEntry {
	return ResourceEntry{
		Title: img.Ref(),
		Description: fmt.Sprintf(
			"id=%s  size=%s  created=%s",
			img.ID,
			units.HumanSize(float64(img.Size)),
			img.Created.Format("2006-01-02"),
		),
	}
}

func containerEntry(c docker.Container) ResourceEntry {
	parts := []string{
		fmt.Sprintf("status=%s", c.Status),
		fmt.Sprintf("image=%s", c.Image),
	}
	if c.ComposeProject != "" {
		parts = append(parts, "project="+c.ComposeProject)
	}
	if c.Running() {
		parts = append(parts, "warning: running — will be stopped before removal")
	}
	return ResourceEntry{
		Title:       c.Name,
		Description: strings.Join(parts, "  "),
	}
}

func volumeEntry(v docker.Volume) ResourceEntry {
	return ResourceEntry{
		Title:       v.Name,
		Description: v.Context.Description(v.Mountpoint),
	}
}

func networkEntry(n docker.Network) ResourceEntry {
	return ResourceEntry{
		Title: n.Name,
		Description: fmt.Sprintf(
			"driver=%s  scope=%s  containers=%d",
			n.Driver,
			n.Scope,
			n.ConnectedCount,
		),
	}
}
