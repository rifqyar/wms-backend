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
	_ "github.com/rifqyar/wms-backend/docs"
)

// @title           WMS/OMS Backend API
// @version         1.0
// @description     Enterprise Warehouse & Order Management System API
// @termsOfService  http://swagger.io/terms/

// @contact.name   API Support
// @contact.url    http://www.swagger.io/support
// @contact.email  support@swagger.io

// @license.name  Apache 2.0
// @license.url   http://www.apache.org/licenses/LICENSE-2.0.html

// @host      localhost:8080
// @BasePath  /
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
func main() {
	configPath := os.Getenv("CONFIG_PATH")
	if configPath == "" {
		configPath = "./configs"
	}

	cfg, err := configs.Load(configPath)
	if err != nil {
		log.Fatalf("failed to load configuration: %v", err)
	}

	log_, logCloser, err := logger.NewWithFileWriter(cfg.Logging.Level, cfg.Logging.Format, cfg.Logging.EnableFile, cfg.Logging.FilePath)
	if err != nil {
		log.Fatalf("failed to initialize logger: %v", err)
	}
	defer func() {
		_ = log_.Sync()
		_ = logCloser.Close()
	}()

	app, err := bootstrap.New(cfg, log_)
	if err != nil {
		log_.Fatal(fmt.Sprintf("failed to initialize application: %v", err))
	}

	if err := app.Run(); err != nil {
		log_.Fatal(fmt.Sprintf("application error: %v", err))
	}
}
