package config

import (
	"os"
	"testing"
)

const key = "0123456789abcdef"

func TestShippedConfig(t *testing.T) {
	t.Setenv("KAFKA_BROKERS", "")
	t.Setenv("DEVICE_API_KEYS", "gate-1:"+key+", gate-2:"+key)
	data, err := os.ReadFile("config.yaml")
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := parse(data)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Server.Port != 8080 || len(cfg.MessageQueue.Brokers) != 1 || cfg.MessageQueue.Brokers[0] != "kafka:9092" {
		t.Fatalf("config.yaml not mapped: %+v", cfg)
	}
	if len(cfg.DeviceKeys) != 2 || cfg.DeviceKeys["gate-2"] != key {
		t.Fatalf("device keys = %v", cfg.DeviceKeys)
	}
}

func TestDeviceKeysFailClosed(t *testing.T) {
	for _, s := range []string{"", " , ", "gate-1", "gate-1:short", ":" + key, "a:" + key + ",a:" + key} {
		if _, err := parseDeviceKeys(s); err == nil {
			t.Errorf("%q accepted", s)
		}
	}
}
