package config

import "testing"

func TestLoadDefaults(t *testing.T) {
	t.Setenv("PORT", "")
	t.Setenv("DB_PATH", "")
	cfg := Load()
	if cfg.Port != "3000" || cfg.DBPath != "zerohole.db" || cfg.ServiceName != "zerohole" {
		t.Fatalf("unexpected defaults: %+v", cfg)
	}
}

func TestLoadFromEnv(t *testing.T) {
	t.Setenv("PORT", "8080")
	t.Setenv("DB_PATH", "/tmp/x.db")
	cfg := Load()
	if cfg.Port != "8080" || cfg.DBPath != "/tmp/x.db" {
		t.Fatalf("env not applied: %+v", cfg)
	}
}
