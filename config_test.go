package main

import (
	"testing"
)

func TestLoadConfig_MissingAPIKey(t *testing.T) {
	t.Setenv("PANGOLIN_API_KEY", "")
	t.Setenv("PANGOLIN_ORG_ID", "")
	t.Setenv("PANGOLIN_SITE_ID", "")
	t.Setenv("PANGOLIN_DOMAIN_ID", "")

	_, err := LoadConfig()
	if err == nil {
		t.Fatal("expected error for missing PANGOLIN_API_KEY")
	}
}

func TestLoadConfig_MissingOrgID(t *testing.T) {
	t.Setenv("PANGOLIN_API_KEY", "test.key")
	t.Setenv("PANGOLIN_ORG_ID", "")
	t.Setenv("PANGOLIN_SITE_ID", "")
	t.Setenv("PANGOLIN_DOMAIN_ID", "")

	_, err := LoadConfig()
	if err == nil {
		t.Fatal("expected error for missing PANGOLIN_ORG_ID")
	}
}

func TestLoadConfig_Valid(t *testing.T) {
	t.Setenv("PANGOLIN_API_KEY", "id.secret")
	t.Setenv("PANGOLIN_ORG_ID", "org1")
	t.Setenv("PANGOLIN_SITE_ID", "site1")
	t.Setenv("PANGOLIN_DOMAIN_ID", "dom1")

	cfg, err := LoadConfig()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.PangolinAPIURL != "http://10.1.100.2:3003" {
		t.Errorf("default API URL: got %q", cfg.PangolinAPIURL)
	}
	if !cfg.CleanupOnStop {
		t.Error("expected CleanupOnStop=true by default")
	}
	if cfg.StateFile != "/data/state.json" {
		t.Errorf("default StateFile: got %q", cfg.StateFile)
	}
	if cfg.HealthPort != "8080" {
		t.Errorf("default HealthPort: got %q", cfg.HealthPort)
	}
}

func TestLoadConfig_Overrides(t *testing.T) {
	t.Setenv("PANGOLIN_API_KEY", "id.secret")
	t.Setenv("PANGOLIN_ORG_ID", "org1")
	t.Setenv("PANGOLIN_SITE_ID", "site1")
	t.Setenv("PANGOLIN_DOMAIN_ID", "dom1")
	t.Setenv("PANGOLIN_API_URL", "http://custom:3003")
	t.Setenv("CLEANUP_ON_STOP", "false")
	t.Setenv("HEALTH_PORT", "9090")

	cfg, err := LoadConfig()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.PangolinAPIURL != "http://custom:3003" {
		t.Errorf("API URL: got %q", cfg.PangolinAPIURL)
	}
	if cfg.CleanupOnStop {
		t.Error("expected CleanupOnStop=false")
	}
	if cfg.HealthPort != "9090" {
		t.Errorf("HealthPort: got %q", cfg.HealthPort)
	}
}
