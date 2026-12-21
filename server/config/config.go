package config

import "os"

// Config holds runtime settings loaded from the environment.
type Config struct {
	Port        string
	ServiceName string
	DBPath      string
}

func Load() Config {
	return Config{
		Port:        envOr("PORT", "3000"),
		ServiceName: "zerohole",
		DBPath:      envOr("DB_PATH", "zerohole.db"),
	}
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
