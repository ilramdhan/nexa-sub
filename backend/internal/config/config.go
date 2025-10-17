package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	ServerPort                 string
	APIVersion                 string
	DBHost                     string
	DBPort                     string
	DBUser                     string
	DBPassword                 string
	DBName                     string
	DBSslMode                  string
	JWTSecret                  string
	RateLimiterRequests        string
	RateLimiterDurationMinutes string
}

func LoadConfig() (*Config, error) {
	if os.Getenv("APP_ENV") != "production" {
		err := godotenv.Load()
		if err != nil {
			log.Println("Warning: .env file not found, using environment variables")
		}
	}

	return &Config{
		ServerPort:                 getEnv("SERVER_PORT", "8080"),
		APIVersion:                 getEnv("API_VERSION", "v1"),
		DBHost:                     getEnv("DB_HOST", "localhost"),
		DBPort:                     getEnv("DB_PORT", "5432"),
		DBUser:                     getEnv("DB_USER", "postgres"),
		DBPassword:                 getEnv("DB_PASSWORD", "postgres"),
		DBName:                     getEnv("DB_NAME", "task_management_db"),
		DBSslMode:                  getEnv("DB_SSLMODE", "disable"),
		JWTSecret:                  getEnv("JWT_SECRET_KEY", "a_very_secret_key"),
		RateLimiterRequests:        getEnv("RATE_LIMITER_REQUESTS", "100"),
		RateLimiterDurationMinutes: getEnv("RATE_LIMITER_DURATION_MINUTES", "1"),
	}, nil
}

func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}
