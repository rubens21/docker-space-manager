package ui

import (
	"path/filepath"
	"testing"

	"github.com/rubens/docker-space-manager/internal/config"
	"github.com/rubens/docker-space-manager/internal/docker"
)

func TestBuildDeletionPlan(t *testing.T) {
	a := App{
		images: []decidedImage{
			{Image: docker.Image{Repository: "redis", Tag: "7"}, action: ActionDelete},
			{Image: docker.Image{Repository: "nginx", Tag: "latest"}, action: ActionKeep},
		},
		containers: []decidedContainer{
			{Container: docker.Container{Name: "web"}, action: ActionDelete},
			{Container: docker.Container{Name: "db"}, action: ActionWhitelist},
		},
		volumes: []decidedVolume{
			{Volume: docker.Volume{Name: "data"}, action: ActionDelete},
		},
		networks: []decidedNetwork{
			{Network: docker.Network{Name: "app_default"}, action: ActionKeep},
		},
	}

	plan := a.buildDeletionPlan()

	if len(plan.Images) != 1 || plan.Images[0].Ref() != "redis:7" {
		t.Fatalf("images = %#v, want only redis:7", plan.Images)
	}
	if len(plan.Containers) != 1 || plan.Containers[0].Name != "web" {
		t.Fatalf("containers = %#v, want only web", plan.Containers)
	}
	if len(plan.Volumes) != 1 || plan.Volumes[0].Name != "data" {
		t.Fatalf("volumes = %#v, want only data", plan.Volumes)
	}
	if len(plan.Networks) != 0 {
		t.Fatalf("networks = %#v, want none", plan.Networks)
	}
}

func TestApplyWhitelist(t *testing.T) {
	cfg := config.DefaultConfig()
	a := App{
		images: []decidedImage{
			{Image: docker.Image{Repository: "redis", Tag: "7"}, action: ActionWhitelist},
			{Image: docker.Image{Repository: "<none>", Tag: "<none>", ID: "abc123"}, action: ActionWhitelist},
		},
		containers: []decidedContainer{
			{Container: docker.Container{Name: "db"}, action: ActionWhitelist},
		},
		volumes: []decidedVolume{
			{Volume: docker.Volume{Name: "data"}, action: ActionWhitelist},
		},
		networks: []decidedNetwork{
			{Network: docker.Network{Name: "app_default"}, action: ActionWhitelist},
		},
	}

	a.applyWhitelist(cfg)

	if !cfg.IsImageWhitelisted("redis", "7") {
		t.Fatal("expected redis:7 in image whitelist")
	}
	if !cfg.IsImageIDWhitelisted("abc123") {
		t.Fatal("expected dangling image ID in whitelist")
	}
	if !cfg.IsContainerWhitelisted("db") {
		t.Fatal("expected db container in whitelist")
	}
	if !cfg.IsVolumeWhitelisted("data") {
		t.Fatal("expected data volume in whitelist")
	}
	if !cfg.IsNetworkWhitelisted("app_default") {
		t.Fatal("expected app_default network in whitelist")
	}

	// Applying again should not duplicate entries.
	before := len(cfg.Whitelist.Images) + len(cfg.Whitelist.Containers) +
		len(cfg.Whitelist.Volumes) + len(cfg.Whitelist.Networks)
	a.applyWhitelist(cfg)
	after := len(cfg.Whitelist.Images) + len(cfg.Whitelist.Containers) +
		len(cfg.Whitelist.Volumes) + len(cfg.Whitelist.Networks)
	if before != after {
		t.Fatalf("whitelist grew on second apply: before=%d after=%d", before, after)
	}
}

func TestApplyWhitelistSaveRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")

	cfg := config.DefaultConfig()
	if err := config.Save(path, cfg); err != nil {
		t.Fatalf("Save: %v", err)
	}

	a := App{
		cfgPath: path,
		cfg:     cfg,
		containers: []decidedContainer{
			{Container: docker.Container{Name: "cache"}, action: ActionWhitelist},
		},
	}

	a.applyWhitelist(cfg)
	if err := config.Save(path, cfg); err != nil {
		t.Fatalf("Save: %v", err)
	}

	loaded, err := config.Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if !loaded.IsContainerWhitelisted("cache") {
		t.Fatal("expected persisted container whitelist entry")
	}
}

func TestHasWhitelistUpdates(t *testing.T) {
	a := App{
		images: []decidedImage{
			{action: ActionKeep},
		},
	}
	if a.hasWhitelistUpdates() {
		t.Fatal("expected no whitelist updates")
	}

	a.images[0].action = ActionWhitelist
	if !a.hasWhitelistUpdates() {
		t.Fatal("expected whitelist updates")
	}
}
