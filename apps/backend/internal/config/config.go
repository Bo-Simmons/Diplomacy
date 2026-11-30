package config

import "os"

const (
	defaultHTTPAddr       = ":8080"
	defaultDatabaseURL    = "postgres://diplomacy:diplomacy@localhost:5432/diplomacy?sslmode=disable"
	defaultFrontendOrigin = "http://localhost:5173"
)

type Config struct {
	HTTPAddr       string
	DatabaseURL    string
	FrontendOrigin string
}

func LoadFromEnvironment() Config {
	return Config{
		HTTPAddr:       readEnvironmentValue("HTTP_ADDR", defaultHTTPAddr),
		DatabaseURL:    readEnvironmentValue("DATABASE_URL", defaultDatabaseURL),
		FrontendOrigin: readEnvironmentValue("FRONTEND_ORIGIN", defaultFrontendOrigin),
	}
}

func readEnvironmentValue(name string, defaultValue string) string {
	value := os.Getenv(name)
	if value == "" {
		return defaultValue
	}

	return value
}
