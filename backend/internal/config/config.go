package config

import "os"

type Config struct {
	Port         string
	DBPath       string
	StoragePath  string
	StaticPath   string
	Environment  string
}

func Load() *Config {
	return &Config{
		Port:        getEnv("PORT", "8080"),
		DBPath:      getEnv("DB_PATH", "./data/albums.db"),
		StoragePath: getEnv("STORAGE_PATH", "./storage"),
		StaticPath:  getEnv("STATIC_PATH", "./static"),
		Environment: getEnv("ENV", "dev"),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
