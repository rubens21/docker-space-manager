package config

import (
	"fmt"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

const (
	DefaultPath = "config.yaml"
	ExamplePath = "config.example.yaml"
)

type Config struct {
	Whitelist Whitelist `yaml:"whitelist"`

	// IncludeDanglingImages lists untagged <none>:<none> images in the review UI.
	IncludeDanglingImages bool `yaml:"include_dangling_images"`
}

type Whitelist struct {
	Images     []string `yaml:"images"`
	Containers []string `yaml:"containers"`
	Volumes    []string `yaml:"volumes"`
	Networks   []string `yaml:"networks"`
}

func DefaultConfig() *Config {
	return &Config{
		Whitelist: Whitelist{
			Images: []string{
				"891377035081.dkr.ecr.us-east-1.amazonaws.com/doorway",
				"165558572577.dkr.ecr.us-east-1.amazonaws.com/portal",
				"891377035081.dkr.ecr.us-east-1.amazonaws.com/eyes",
				"lugobots/vs-code-for-lugo",
				"grpc_builder",
				"studio",
				"tradetopia-web",
				"mauve8kustomize",
				"timescale/timescaledb-ha",
				"chromadb",
				"ollama",
			},
			Containers: []string{},
			Volumes:    []string{},
			Networks:   []string{},
		},
	}
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}

	cfg := &Config{}
	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}

	normalize(cfg)
	return cfg, nil
}

func Save(path string, cfg *Config) error {
	normalize(cfg)

	data, err := yaml.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("marshal config: %w", err)
	}

	if err := os.WriteFile(path, data, 0o644); err != nil {
		return fmt.Errorf("write config: %w", err)
	}

	return nil
}

// LoadOrCreate loads config from path. If the file is missing, it is created
// from config.example.yaml when present, otherwise from built-in defaults.
// The second return value is true when a new file was created.
func LoadOrCreate(path string) (*Config, bool, error) {
	if path == "" {
		path = DefaultPath
	}

	if _, err := os.Stat(path); err == nil {
		cfg, err := Load(path)
		return cfg, false, err
	} else if !os.IsNotExist(err) {
		return nil, false, fmt.Errorf("stat config: %w", err)
	}

	cfg, err := defaultFromExample()
	if err != nil {
		return nil, false, err
	}

	if err := Save(path, cfg); err != nil {
		return nil, false, err
	}

	return cfg, true, nil
}

func defaultFromExample() (*Config, error) {
	if _, err := os.Stat(ExamplePath); err == nil {
		return Load(ExamplePath)
	} else if !os.IsNotExist(err) {
		return nil, fmt.Errorf("stat example config: %w", err)
	}

	return DefaultConfig(), nil
}

func normalize(cfg *Config) {
	if cfg.Whitelist.Images == nil {
		cfg.Whitelist.Images = []string{}
	}
	if cfg.Whitelist.Containers == nil {
		cfg.Whitelist.Containers = []string{}
	}
	if cfg.Whitelist.Volumes == nil {
		cfg.Whitelist.Volumes = []string{}
	}
	if cfg.Whitelist.Networks == nil {
		cfg.Whitelist.Networks = []string{}
	}
}

func (c *Config) IsImageWhitelisted(repository, tag string) bool {
	ref := repository + ":" + tag
	for _, entry := range c.Whitelist.Images {
		if matchesImageEntry(ref, repository, entry) {
			return true
		}
	}
	return false
}

// IsImageIDWhitelisted reports whether a dangling image ID is whitelisted.
func (c *Config) IsImageIDWhitelisted(id string) bool {
	for _, entry := range c.Whitelist.Images {
		if matchesImageID(id, entry) {
			return true
		}
	}
	return false
}

func (c *Config) IsContainerWhitelisted(name string) bool {
	return containsExact(c.Whitelist.Containers, name)
}

func (c *Config) IsVolumeWhitelisted(name string) bool {
	return containsExact(c.Whitelist.Volumes, name)
}

func (c *Config) IsNetworkWhitelisted(name string) bool {
	return containsExact(c.Whitelist.Networks, name)
}

func (c *Config) AddWhitelistedImage(entry string) {
	if c.IsImageWhitelistedByEntry(entry) {
		return
	}
	c.Whitelist.Images = append(c.Whitelist.Images, entry)
}

func (c *Config) AddWhitelistedContainer(name string) {
	if containsExact(c.Whitelist.Containers, name) {
		return
	}
	c.Whitelist.Containers = append(c.Whitelist.Containers, name)
}

func (c *Config) AddWhitelistedVolume(name string) {
	if containsExact(c.Whitelist.Volumes, name) {
		return
	}
	c.Whitelist.Volumes = append(c.Whitelist.Volumes, name)
}

func (c *Config) AddWhitelistedNetwork(name string) {
	if containsExact(c.Whitelist.Networks, name) {
		return
	}
	c.Whitelist.Networks = append(c.Whitelist.Networks, name)
}

func (c *Config) IsImageWhitelistedByEntry(entry string) bool {
	for _, existing := range c.Whitelist.Images {
		if existing == entry {
			return true
		}
	}
	return false
}

func matchesImageEntry(imageRef, repository, entry string) bool {
	if strings.Contains(entry, ":") {
		return imageRef == entry
	}
	return strings.HasPrefix(repository, entry)
}

func matchesImageID(id, entry string) bool {
	if id == "" || entry == "" {
		return false
	}
	if strings.Contains(entry, ":") {
		return false
	}
	id = strings.TrimPrefix(id, "sha256:")
	entry = strings.TrimPrefix(entry, "sha256:")
	return id == entry || strings.HasPrefix(entry, id) || strings.HasPrefix(id, entry)
}

func containsExact(items []string, value string) bool {
	for _, item := range items {
		if item == value {
			return true
		}
	}
	return false
}
