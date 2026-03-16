package config

import (
	"os"

	"github.com/joho/godotenv"
)

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func init() {
	// Load .env file if present
	_ = godotenv.Load()
}

// Database connection string and Cloudinary credentials
var (
	DBUrl          = getEnv("DB_URL", "postgres://mistir_user:amurslattt@localhost:5432/mistir_db")
	CloudName      = getEnv("CLOUD_NAME", "dnwxzuesj")
	CloudApiKey    = getEnv("CLOUD_API_KEY", "381762656394932")
	CloudApiSecret = getEnv("CLOUD_API_SECRET", "4CbywG5UsiokUjWA29kwz4DsBaE")
)
