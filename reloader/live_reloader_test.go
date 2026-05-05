package reloader

import (
	"os"
	"testing"
	"time"
)

func TestConfigManager_LiveReload(t *testing.T) {
	// Create a temporary config file
	tmpFile, err := os.CreateTemp("", "config_*.json")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())

	// Write initial config
	initialJSON := `{"api_key": "first_key", "max_retries": 1, "timeout_ms": 1000}`
	os.WriteFile(tmpFile.Name(), []byte(initialJSON), 0644)

	// Start manager with 50ms polling
	cm, err := NewConfigManager(tmpFile.Name(), 50*time.Millisecond)
	if err != nil {
		t.Fatalf("Failed to start ConfigManager: %v", err)
	}
	defer cm.Stop()

	// Verify initial config
	cfg := cm.Get()
	if cfg.APIKey != "first_key" || cfg.MaxRetries != 1 {
		t.Fatalf("Initial config load failed. Got: %v", cfg)
	}

	// Update the config file
	updatedJSON := `{"api_key": "second_key", "max_retries": 5, "timeout_ms": 2000}`
	os.WriteFile(tmpFile.Name(), []byte(updatedJSON), 0644)

	// Wait for poller to pick it up
	time.Sleep(100 * time.Millisecond)

	// Verify updated config
	updatedCfg := cm.Get()
	if updatedCfg.APIKey != "second_key" || updatedCfg.MaxRetries != 5 {
		t.Fatalf("Live reload failed. Expected second_key, got: %v", updatedCfg.APIKey)
	}

	// Write bad JSON
	badJSON := `{"api_key": "third_key", ` // missing ending
	os.WriteFile(tmpFile.Name(), []byte(badJSON), 0644)

	// Wait for poller
	time.Sleep(100 * time.Millisecond)

	// Should still be second_key, since bad JSON load failed
	safeCfg := cm.Get()
	if safeCfg.APIKey != "second_key" {
		t.Fatalf("Fallback failed. Expected second_key, got: %v", safeCfg.APIKey)
	}
}
