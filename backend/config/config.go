package config

import (
	"os"
)

var (
	JWTSecret    string
	DatabasePath string
	ServerPort   string
)

func Init() {
	JWTSecret = getEnv("JWT_SECRET", "your-secret-key-change-in-production")
	DatabasePath = getEnv("DATABASE_PATH", "./attendance.db")
	ServerPort = getEnv("SERVER_PORT", "8080")
}

func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}
