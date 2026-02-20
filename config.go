package main

import (
	"fmt"
	"os"
)

// Config holds all runtime configuration loaded from environment variables.
type Config struct {
	PangolinAPIURL   string
	PangolinAPIKey   string
	PangolinOrgID    string
	PangolinSiteID   string
	PangolinDomainID string
	CleanupOnStop    bool
	StateFile        string
	HealthPort       string
}

// LoadConfig reads configuration from environment variables and validates required fields.
func LoadConfig() (*Config, error) {
	cfg := &Config{
		PangolinAPIURL:   envOrDefault("PANGOLIN_API_URL", "http://10.1.100.2:3003"),
		PangolinAPIKey:   os.Getenv("PANGOLIN_API_KEY"),
		PangolinOrgID:    os.Getenv("PANGOLIN_ORG_ID"),
		PangolinSiteID:   os.Getenv("PANGOLIN_SITE_ID"),
		PangolinDomainID: os.Getenv("PANGOLIN_DOMAIN_ID"),
		CleanupOnStop:    envOrDefault("CLEANUP_ON_STOP", "true") == "true",
		StateFile:        envOrDefault("STATE_FILE", "/data/state.json"),
		HealthPort:       envOrDefault("HEALTH_PORT", "8080"),
	}

	if cfg.PangolinAPIKey == "" {
		return nil, fmt.Errorf("PANGOLIN_API_KEY is required")
	}
	if cfg.PangolinOrgID == "" {
		return nil, fmt.Errorf("PANGOLIN_ORG_ID is required")
	}
	if cfg.PangolinSiteID == "" {
		return nil, fmt.Errorf("PANGOLIN_SITE_ID is required")
	}
	if cfg.PangolinDomainID == "" {
		return nil, fmt.Errorf("PANGOLIN_DOMAIN_ID is required")
	}

	return cfg, nil
}

func envOrDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
