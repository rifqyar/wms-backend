//go:build ignore
// main.go is the entry point for the WMS/OMS backend platform.
// It loads configuration, initializes the application, and starts the server.
package main

import (
	"fmt"
	"log"
	"os"

	"github.com/rifqyar/wms-backend/configs"
	"github.com/rifqyar/wms-backend/internal/bootstrap"
	"github.com/rifqyar/wms-backend/pkg/logger"
)

func main() {
	// Determine config path from environment or use default.
	configPath := os.Getenv("CONFIG_PATH")
	if configPath == "" {
		configPath = "./configs"
	}

	// Load configuration.
	cfg, err := configs.Load(configPath)
	if err != nil {
		log.Fatalf("failed to load configuration: %v", err)
	}

	// Initialize structured logger.
	log_, err := logger.New(cfg.Logging.Level, cfg.Logging.Format)
	if err != nil {
		log.Fatalf("failed to initialize logger: %v", err)
	}
	defer func() { _ = log_.Sync() }()

	// Bootstrap application and wire all dependencies.
	app, err := bootstrap.New(cfg, log_)
	if err != nil {
		log_.Fatal(fmt.Sprintf("failed to initialize application: %v", err))
	}

	// Run the application (blocks until shutdown signal).
	if err := app.Run(); err != nil {
		log_.Fatal(fmt.Sprintf("application error: %v", err))
	}
}

