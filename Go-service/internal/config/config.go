package config

import (
	"bufio"
	"os"
	"strings"
)

// Config holds the runtime settings for the report service.
type Config struct {
	Port            string
	NodeAPIBaseURL  string
	NodeAPIUsername string
	NodeAPIPassword string
}

// Load reads configuration from the environment, falling back to values
// from a local .env file (if present) and then to sane defaults that match
// the Node.js backend's documented setup and demo admin credentials.
func Load() Config {
	loadDotEnv(".env")

	return Config{
		Port:            getEnv("PORT", "8090"),
		NodeAPIBaseURL:  getEnv("NODE_API_BASE_URL", "http://localhost:5007/api/v1"),
		NodeAPIUsername: getEnv("NODE_API_USERNAME", "admin@school-admin.com"),
		NodeAPIPassword: getEnv("NODE_API_PASSWORD", "3OU4zn3q6Zh9"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// loadDotEnv applies KEY=VALUE pairs from a .env file to the process
// environment. Variables already set in the environment take precedence.
func loadDotEnv(path string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		key, value, found := strings.Cut(line, "=")
		if !found {
			continue
		}

		key = strings.TrimSpace(key)
		value = strings.Trim(strings.TrimSpace(value), `"'`)
		if _, exists := os.LookupEnv(key); !exists {
			os.Setenv(key, value)
		}
	}
}
