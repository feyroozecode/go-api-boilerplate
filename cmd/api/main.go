package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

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
	// Initialize default structured logger
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	// 1. Load Configuration
	slog.Info("Loading configuration...")
	cfg := config.LoadConfig()

	// 2. Initialize Database Connection & Run Migrations
	slog.Info("Initializing database...")
	db := database.InitDB(cfg)

	// 3. Setup Gin Router & Register Routes
	slog.Info("Setting up router...")
	r := router.SetupRouter(db, cfg)

	// 4. Create HTTP Server
	srv := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: r,
	}

	// 5. Start Server in a goroutine
	go func() {
		slog.Info("Starting server", "port", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("Failed to start server", "error", err)
			os.Exit(1)
		}
	}()

	// 6. Graceful Shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	slog.Info("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		slog.Error("Server forced to shutdown", "error", err)
	}

	slog.Info("Server exiting")
}
