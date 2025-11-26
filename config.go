package main

import (
	"fmt"
	"log"
	"os"

	"gopkg.in/yaml.v3"
)

// ScreensaverConfig holds the subset of configuration we care about for this program.
type ScreensaverConfig struct {
	Host            string `yaml:"host"`
	Port            int    `yaml:"port"`
	RotationSeconds int    `yaml:"rotation_seconds"`
}

// Config is the root config structure for config.yaml.
type Config struct {
	Screensaver ScreensaverConfig `yaml:"screensaver"`
}

// LoadConfig reads config.yaml, applies defaults, and validates values.
//
// Behaviour on missing file:
//   - If the file does not exist, we log a warning and return default values.
//   - If the file exists but cannot be read or parsed, we treat that as fatal
//     and return an error so the caller can exit.
func LoadConfig(path string) (Config, error) {
	// Defaults
	cfg := Config{
		Screensaver: ScreensaverConfig{
			Host:            "0.0.0.0",
			Port:            8090,
			RotationSeconds: 60,
		},
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			log.Printf("config file %s not found; using default configuration", path)
			return cfg, nil
		}
		return cfg, fmt.Errorf("reading config file %s: %w", path, err)
	}

	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return cfg, fmt.Errorf("parsing config file %s: %w", path, err)
	}

	// Apply defaults / validation in case fields are missing or invalid.
	if cfg.Screensaver.Host == "" {
		cfg.Screensaver.Host = "0.0.0.0"
	}
	if cfg.Screensaver.Port <= 0 {
		log.Printf("screensaver.port is missing or invalid (%d); using default 8090", cfg.Screensaver.Port)
		cfg.Screensaver.Port = 8090
	}
	if cfg.Screensaver.RotationSeconds <= 0 {
		log.Printf("screensaver.rotation_seconds is missing or invalid (%d); using default 60", cfg.Screensaver.RotationSeconds)
		cfg.Screensaver.RotationSeconds = 60
	}

	return cfg, nil
}


