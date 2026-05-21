package config

import (
	"log"
	"log/slog"

	"github.com/caarlos0/env/v10"
	"github.com/joho/godotenv"
)

// Config holds all the environment variables needed for the application
type Config struct {
	Port       string `env:"PORT" envDefault:"8080"`
	DBHost     string `env:"DB_HOST,required"`
	DBUser     string `env:"DB_USER,required"`
	DBPassword string `env:"DB_PASSWORD,required"`
	DBName     string `env:"DB_NAME,required"`
	DBPort     string `env:"DB_PORT" envDefault:"5432"`
	JWTSecret  string `env:"JWT_SECRET,required"`
}

// LoadConfig reads the .env file and populates the Config struct, enforcing requirements
func LoadConfig() *Config {
	// Attempt to load .env file, ignore if not found (e.g., in production)
	err := godotenv.Load()
	if err != nil {
		slog.Warn("No .env file found, using system environment variables")
	}

	var config Config
	if err := env.Parse(&config); err != nil {
		slog.Error("Failed to parse environment variables", "error", err)
		log.Fatalf("Critical configuration error: %v", err)
	}

	return &config
}
