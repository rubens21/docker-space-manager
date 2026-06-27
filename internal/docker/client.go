package docker

import (
	"context"
	"fmt"

	"github.com/docker/docker/client"
)

// Client wraps the Docker Engine API client.
type Client struct {
	cli *client.Client
}

// New connects to the Docker daemon using the environment (DOCKER_HOST, etc.).
func New() (*Client, error) {
	cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		return nil, fmt.Errorf("create docker client: %w", err)
	}
	return &Client{cli: cli}, nil
}

// Ping verifies the daemon is reachable.
func (c *Client) Ping(ctx context.Context) error {
	if _, err := c.cli.Ping(ctx); err != nil {
		return fmt.Errorf("ping docker daemon: %w", err)
	}
	return nil
}

// Close releases the underlying client connection.
func (c *Client) Close() error {
	return c.cli.Close()
}

// API returns the underlying Docker client for advanced operations (e.g. deletion).
func (c *Client) API() *client.Client {
	return c.cli
}
