package main

import (
	"context"
	"fmt"
	"log"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/rubens/docker-space-manager/internal/config"
	"github.com/rubens/docker-space-manager/internal/docker"
	"github.com/rubens/docker-space-manager/internal/ui"
)

func main() {
	cfgPath := config.DefaultPath
	if len(os.Args) > 1 {
		cfgPath = os.Args[1]
	}

	cfg, created, err := config.LoadOrCreate(cfgPath)
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	client, err := docker.New()
	if err != nil {
		log.Fatalf("docker: %v", err)
	}
	defer client.Close()

	ctx := context.Background()
	if err := client.Ping(ctx); err != nil {
		log.Fatalf("docker: %v", err)
	}

	resources, err := client.ListResources(ctx, cfg)
	if err != nil {
		log.Fatalf("docker: %v", err)
	}

	if created {
		fmt.Fprintf(os.Stderr, "Created %s from defaults\n", cfgPath)
	}

	app := ui.NewApp(cfgPath, cfg, client, resources)
	if _, err := tea.NewProgram(app, tea.WithAltScreen()).Run(); err != nil {
		log.Fatalf("ui: %v", err)
	}
}
