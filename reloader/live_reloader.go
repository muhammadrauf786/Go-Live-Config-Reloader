package reloader

import (
	"encoding/json"
	"log"
	"os"
	"sync/atomic"
	"time"
)

// AppConfig represents our dynamic application configuration.
type AppConfig struct {
	APIKey     string `json:"api_key"`
	MaxRetries int    `json:"max_retries"`
	TimeoutMS  int    `json:"timeout_ms"`
}

// ConfigManager handles live reloading of AppConfig.
type ConfigManager struct {
	configPtr atomic.Pointer[AppConfig]
	filePath  string
	lastMod   time.Time
	stopChan  chan struct{}
}

// NewConfigManager creates and starts a new ConfigManager.
func NewConfigManager(filePath string, pollInterval time.Duration) (*ConfigManager, error) {
	cm := &ConfigManager{
		filePath: filePath,
		stopChan: make(chan struct{}),
	}

	// Load initially
	if err := cm.load(); err != nil {
		return nil, err
	}

	// Start polling
	go cm.poll(pollInterval)

	return cm, nil
}

// Get returns the current configuration safely.
func (cm *ConfigManager) Get() *AppConfig {
	return cm.configPtr.Load()
}

// Stop halts the polling goroutine.
func (cm *ConfigManager) Stop() {
	close(cm.stopChan)
}

func (cm *ConfigManager) load() error {
	info, err := os.Stat(cm.filePath)
	if err != nil {
		return err
	}

	// If unmodified, skip
	if !info.ModTime().After(cm.lastMod) {
		return nil
	}

	data, err := os.ReadFile(cm.filePath)
	if err != nil {
		return err
	}

	var newConfig AppConfig
	if err := json.Unmarshal(data, &newConfig); err != nil {
		return err // JSON parse error, don't update state
	}

	cm.configPtr.Store(&newConfig)
	cm.lastMod = info.ModTime()
	log.Printf("Configuration reloaded successfully from %s", cm.filePath)
	
	return nil
}

func (cm *ConfigManager) poll(interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			if err := cm.load(); err != nil {
				log.Printf("Config reload failed, maintaining previous state: %v", err)
			}
		case <-cm.stopChan:
			return
		}
	}
}
