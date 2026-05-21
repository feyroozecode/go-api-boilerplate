package database

import (
	"fmt"
	"log"
	"log/slog"

	"github.com/username/go-api-boilerplate/internal/config"
	"github.com/username/go-api-boilerplate/internal/shared/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// InitDB initializes the database connection and runs auto-migrations
func InitDB(cfg *config.Config) *gorm.DB {
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
		cfg.DBHost, cfg.DBUser, cfg.DBPassword, cfg.DBName, cfg.DBPort)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		slog.Error("Failed to connect to database", "error", err)
		log.Fatalf("Failed to connect to database: %v", err)
	}

	slog.Info("Database connection successfully opened")

	// Auto-migrate the models
	err = db.AutoMigrate(&models.User{}, &models.Todo{})
	if err != nil {
		slog.Error("Failed to auto-migrate database", "error", err)
		log.Fatalf("Failed to auto-migrate database: %v", err)
	}

	slog.Info("Database migration completed successfully")

	return db
}
