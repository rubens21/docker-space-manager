package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMatchesImageEntry(t *testing.T) {
	tests := []struct {
		name       string
		repository string
		tag        string
		entry      string
		want       bool
	}{
		{
			name:       "exact repo tag match",
			repository: "chromadb",
			tag:        "latest",
			entry:      "chromadb:latest",
			want:       true,
		},
		{
			name:       "exact repo tag mismatch on tag",
			repository: "chromadb",
			tag:        "0.4",
			entry:      "chromadb:latest",
			want:       false,
		},
		{
			name:       "repo prefix match",
			repository: "891377035081.dkr.ecr.us-east-1.amazonaws.com/doorway",
			tag:        "v1",
			entry:      "891377035081.dkr.ecr.us-east-1.amazonaws.com/doorway",
			want:       true,
		},
		{
			name:       "repo prefix match nested path",
			repository: "891377035081.dkr.ecr.us-east-1.amazonaws.com/doorway/api",
			tag:        "latest",
			entry:      "891377035081.dkr.ecr.us-east-1.amazonaws.com/doorway",
			want:       true,
		},
		{
			name:       "repo prefix no match",
			repository: "redis",
			tag:        "latest",
			entry:      "chromadb",
			want:       false,
		},
		{
			name:       "repo prefix match simple name",
			repository: "chromadb",
			tag:        "latest",
			entry:      "chromadb",
			want:       true,
		},
		{
			name:       "repo prefix matches extended repo name",
			repository: "chromadb-extra",
			tag:        "latest",
			entry:      "chromadb",
			want:       true,
		},
		{
			name:       "repo tag entry does not prefix match",
			repository: "chromadb",
			tag:        "latest",
			entry:      "chromadb:latest",
			want:       true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ref := tt.repository + ":" + tt.tag
			if got := matchesImageEntry(ref, tt.repository, tt.entry); got != tt.want {
				t.Fatalf("matchesImageEntry(%q, %q, %q) = %v, want %v", ref, tt.repository, tt.entry, got, tt.want)
			}
		})
	}
}

func TestDefaultConfigExcludesDanglingImages(t *testing.T) {
	cfg := DefaultConfig()
	if cfg.IncludeDanglingImages {
		t.Fatal("expected dangling images to be excluded by default")
	}
}

func TestConfigIsImageWhitelisted(t *testing.T) {
	cfg := DefaultConfig()

	if !cfg.IsImageWhitelisted(
		"891377035081.dkr.ecr.us-east-1.amazonaws.com/doorway",
		"abc123",
	) {
		t.Fatal("expected doorway image to be whitelisted")
	}

	if cfg.IsImageWhitelisted("redis", "latest") {
		t.Fatal("expected redis to not be whitelisted")
	}
}

func TestExactNameMatching(t *testing.T) {
	cfg := &Config{
		Whitelist: Whitelist{
			Containers: []string{"my-app-db"},
			Volumes:    []string{"myapp_data"},
			Networks:   []string{"myapp_default"},
		},
	}

	if !cfg.IsContainerWhitelisted("my-app-db") {
		t.Fatal("expected container whitelist match")
	}
	if cfg.IsContainerWhitelisted("my-app-db-extra") {
		t.Fatal("expected no prefix match for containers")
	}

	if !cfg.IsVolumeWhitelisted("myapp_data") {
		t.Fatal("expected volume whitelist match")
	}
	if !cfg.IsNetworkWhitelisted("myapp_default") {
		t.Fatal("expected network whitelist match")
	}
}

func TestIsImageIDWhitelisted(t *testing.T) {
	cfg := &Config{
		Whitelist: Whitelist{
			Images: []string{"abcdef123456"},
		},
	}

	if !cfg.IsImageIDWhitelisted("abcdef123456") {
		t.Fatal("expected exact ID match")
	}
	if !cfg.IsImageIDWhitelisted("abcdef") {
		t.Fatal("expected short ID prefix match")
	}
	if cfg.IsImageIDWhitelisted("fedcba") {
		t.Fatal("expected no match for unrelated ID")
	}
}

func TestAddWhitelistedDedup(t *testing.T) {
	cfg := DefaultConfig()
	initialImages := len(cfg.Whitelist.Images)

	cfg.AddWhitelistedImage("redis:7")
	cfg.AddWhitelistedImage("redis:7")
	cfg.AddWhitelistedContainer("web")
	cfg.AddWhitelistedContainer("web")
	cfg.AddWhitelistedVolume("data")
	cfg.AddWhitelistedVolume("data")
	cfg.AddWhitelistedNetwork("app_default")
	cfg.AddWhitelistedNetwork("app_default")

	if len(cfg.Whitelist.Images) != initialImages+1 {
		t.Fatalf("images len = %d, want %d", len(cfg.Whitelist.Images), initialImages+1)
	}
	if len(cfg.Whitelist.Containers) != 1 {
		t.Fatalf("containers len = %d, want 1", len(cfg.Whitelist.Containers))
	}
	if len(cfg.Whitelist.Volumes) != 1 {
		t.Fatalf("volumes len = %d, want 1", len(cfg.Whitelist.Volumes))
	}
	if len(cfg.Whitelist.Networks) != 1 {
		t.Fatalf("networks len = %d, want 1", len(cfg.Whitelist.Networks))
	}
}

func TestLoadOrCreate(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")

	cfg, created, err := LoadOrCreate(path)
	if err != nil {
		t.Fatalf("LoadOrCreate: %v", err)
	}
	if !created {
		t.Fatal("expected created=true on first run")
	}
	if len(cfg.Whitelist.Images) != 11 {
		t.Fatalf("expected 11 default images, got %d", len(cfg.Whitelist.Images))
	}

	_, created, err = LoadOrCreate(path)
	if err != nil {
		t.Fatalf("LoadOrCreate second time: %v", err)
	}
	if created {
		t.Fatal("expected created=false when file exists")
	}
}

func TestSaveAndLoad(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")

	cfg := DefaultConfig()
	cfg.Whitelist.Containers = append(cfg.Whitelist.Containers, "web")
	cfg.IncludeDanglingImages = true

	if err := Save(path, cfg); err != nil {
		t.Fatalf("Save: %v", err)
	}

	loaded, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	if !loaded.IsContainerWhitelisted("web") {
		t.Fatal("expected saved container whitelist entry")
	}
	if !loaded.IncludeDanglingImages {
		t.Fatal("expected include_dangling_images to persist as true")
	}
}

func TestLoadOrCreateFromExample(t *testing.T) {
	dir := t.TempDir()
	examplePath := filepath.Join(dir, ExamplePath)
	configPath := filepath.Join(dir, DefaultPath)

	example := []byte("whitelist:\n  images:\n    - custom:latest\n  containers: []\n  volumes: []\n  networks: []\n")
	if err := os.WriteFile(examplePath, example, 0o644); err != nil {
		t.Fatalf("write example: %v", err)
	}

	cwd, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	t.Cleanup(func() { _ = os.Chdir(cwd) })
	if err := os.Chdir(dir); err != nil {
		t.Fatalf("chdir: %v", err)
	}

	cfg, created, err := LoadOrCreate(configPath)
	if err != nil {
		t.Fatalf("LoadOrCreate: %v", err)
	}
	if !created {
		t.Fatal("expected created=true")
	}
	if len(cfg.Whitelist.Images) != 1 || cfg.Whitelist.Images[0] != "custom:latest" {
		t.Fatalf("expected example config image, got %#v", cfg.Whitelist.Images)
	}
}
