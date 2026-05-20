package main

import (
	"log"

	"github.com/username/go-api-boilerplate/internal/config"
	"github.com/username/go-api-boilerplate/internal/database"
	"github.com/username/go-api-boilerplate/internal/router"
)

// @title           Go API Boilerplate
// @version         1.0
// @description     This is a sample server for a Go REST API boilerplate.

// @host      localhost:8080
// @BasePath  /

// @securityDefinitions.apikey Bearer
// @in header
// @name Authorization
func main() {
	// 1. Load Configuration
	log.Println("Loading configuration...")
	cfg := config.LoadConfig()

	// 2. Initialize Database Connection & Run Migrations
	log.Println("Initializing database...")
	db := database.InitDB(cfg)

	// 3. Setup Gin Router & Register Routes
	log.Println("Setting up router...")
	r := router.SetupRouter(db, cfg)

	// 4. Start the Server
	log.Printf("Starting server on port %s...", cfg.Port)
	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
