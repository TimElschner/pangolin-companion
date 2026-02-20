package main

import (
	"testing"
)

func TestParseLabels_NotEnabled(t *testing.T) {
	spec, err := ParseLabels(map[string]string{}, &Config{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if spec != nil {
		t.Fatal("expected nil spec for non-pangolin container")
	}
}

func TestParseLabels_EnableFalse(t *testing.T) {
	spec, err := ParseLabels(map[string]string{"pangolin.enable": "false"}, &Config{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if spec != nil {
		t.Fatal("expected nil spec when pangolin.enable=false")
	}
}

func TestParseLabels_RequiredFields(t *testing.T) {
	cfg := &Config{PangolinSiteID: "site1", PangolinDomainID: "dom1"}
	labels := map[string]string{
		"pangolin.enable":      "true",
		"pangolin.name":        "Test App",
		"pangolin.subdomain":   "test",
		"pangolin.target.port": "8080",
	}
	spec, err := ParseLabels(labels, cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if spec == nil {
		t.Fatal("expected non-nil spec")
	}
	if spec.Name != "Test App" {
		t.Errorf("Name: got %q, want %q", spec.Name, "Test App")
	}
	if spec.Subdomain != "test" {
		t.Errorf("Subdomain: got %q, want %q", spec.Subdomain, "test")
	}
	if spec.TargetPort != 8080 {
		t.Errorf("TargetPort: got %d, want 8080", spec.TargetPort)
	}
	if spec.SiteID != "site1" {
		t.Errorf("SiteID: got %q, want %q", spec.SiteID, "site1")
	}
	if spec.DomainID != "dom1" {
		t.Errorf("DomainID: got %q, want %q", spec.DomainID, "dom1")
	}
}

func TestParseLabels_MissingName(t *testing.T) {
	cfg := &Config{PangolinSiteID: "site1", PangolinDomainID: "dom1"}
	labels := map[string]string{
		"pangolin.enable":      "true",
		"pangolin.subdomain":   "test",
		"pangolin.target.port": "8080",
	}
	_, err := ParseLabels(labels, cfg)
	if err == nil {
		t.Fatal("expected error for missing pangolin.name")
	}
}

func TestParseLabels_MissingPort(t *testing.T) {
	cfg := &Config{PangolinSiteID: "site1", PangolinDomainID: "dom1"}
	labels := map[string]string{
		"pangolin.enable":    "true",
		"pangolin.name":      "App",
		"pangolin.subdomain": "app",
	}
	_, err := ParseLabels(labels, cfg)
	if err == nil {
		t.Fatal("expected error for missing pangolin.target.port")
	}
}

func TestParseLabels_InvalidPort(t *testing.T) {
	cfg := &Config{PangolinSiteID: "site1", PangolinDomainID: "dom1"}
	labels := map[string]string{
		"pangolin.enable":      "true",
		"pangolin.name":        "App",
		"pangolin.subdomain":   "app",
		"pangolin.target.port": "notaport",
	}
	_, err := ParseLabels(labels, cfg)
	if err == nil {
		t.Fatal("expected error for invalid pangolin.target.port")
	}
}

func TestParseLabels_LabelOverrides(t *testing.T) {
	cfg := &Config{PangolinSiteID: "default-site", PangolinDomainID: "default-dom"}
	labels := map[string]string{
		"pangolin.enable":      "true",
		"pangolin.name":        "App",
		"pangolin.subdomain":   "app",
		"pangolin.target.port": "3000",
		"pangolin.site-id":     "custom-site",
		"pangolin.domain-id":   "custom-dom",
		"pangolin.ssl":         "true",
		"pangolin.sso":         "true",
	}
	spec, err := ParseLabels(labels, cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if spec.SiteID != "custom-site" {
		t.Errorf("SiteID: got %q, want %q", spec.SiteID, "custom-site")
	}
	if spec.DomainID != "custom-dom" {
		t.Errorf("DomainID: got %q, want %q", spec.DomainID, "custom-dom")
	}
	if !spec.SSL {
		t.Error("expected SSL=true")
	}
	if !spec.SSO {
		t.Error("expected SSO=true")
	}
	if spec.TargetPort != 3000 {
		t.Errorf("TargetPort: got %d, want 3000", spec.TargetPort)
	}
}
