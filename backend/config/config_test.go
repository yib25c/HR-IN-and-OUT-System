package config

import (
	"os"
	"testing"
	"time"
)

func TestShippedConfigHasClockURL(t *testing.T) {
	t.Setenv("CLOCK_SERVICE_URL", "")
	data, err := os.ReadFile("config.yaml")
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := parse(data)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.MessageQueue.URL == "" || cfg.Server.Port != 8080 {
		t.Fatalf("config.yaml not mapped: %+v", cfg)
	}
}

func TestEnvOverrides(t *testing.T) {
	t.Setenv("CLOCK_SERVICE_URL", "http://app/api/clock/")
	t.Setenv("DB_PORT", "6543")
	cfg, err := parse([]byte("database: {port: 5432}"))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.MessageQueue.URL != "http://app/api/clock/" || cfg.Database.Port != 6543 {
		t.Fatalf("env not applied: %+v", cfg)
	}
	t.Setenv("DB_PORT", "abc")
	if _, err := parse(nil); err == nil {
		t.Fatal("bad DB_PORT accepted")
	}
}

func TestLeakedSecretRejected(t *testing.T) {
	old := time.Local
	t.Cleanup(func() { time.Local = old })
	t.Setenv("CONFIG_DIR", ".")
	t.Setenv("JWT_SECRET", "your-secret-key")
	if _, err := LoadConfig(); err == nil {
		t.Fatal("leaked JWT secret accepted")
	}
	t.Setenv("JWT_SECRET", "a-fresh-secret-for-this-test-only")
	if _, err := LoadConfig(); err != nil {
		t.Fatal(err)
	}
	if time.Local.String() != "Asia/Taipei" {
		t.Fatalf("timezone = %s", time.Local)
	}
}
