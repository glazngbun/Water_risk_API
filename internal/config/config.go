package config

import (
	"os"
	"strconv"
)

type Config struct {
	Port            string
	UseRealAPIs     bool
	GeoNamesAPIKey  string
	GroqAPIKey      string
	EnvironmentMode string
	LogLevel        string
}

func Load() *Config {
	return &Config{
		Port:            getEnv("PORT", "8080"),
		UseRealAPIs:     getEnvBool("USE_REAL_APIS", false),
		GeoNamesAPIKey:  getEnv("GEONAMES_API_KEY", "demo"),
		GroqAPIKey:      getEnv("GROQ_API_KEY", ""),
		EnvironmentMode: getEnv("ENVIRONMENT", "development"),
		LogLevel:        getEnv("LOG_LEVEL", "info"),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvBool(key string, defaultValue bool) bool {
	if value := os.Getenv(key); value != "" {
		boolValue, err := strconv.ParseBool(value)
		if err != nil {
			return defaultValue
		}
		return boolValue
	}
	return defaultValue
}
