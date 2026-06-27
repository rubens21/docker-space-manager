package main

import (
	"fmt"
	"log"
	"os"

	"github.com/rubens/docker-space-manager/internal/config"
)

func main() {
	cfgPath := "config.yaml"
	if len(os.Args) > 1 {
		cfgPath = os.Args[1]
	}

	cfg, created, err := config.LoadOrCreate(cfgPath)
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	if created {
		fmt.Printf("Created %s from defaults\n", cfgPath)
	}

	fmt.Printf("Loaded config with %d whitelisted images\n", len(cfg.Whitelist.Images))
}
