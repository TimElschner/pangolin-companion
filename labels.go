package main

import (
	"fmt"
	"strconv"
)

// ResourceSpec holds the parsed pangolin.* labels from a container.
type ResourceSpec struct {
	Name       string
	Subdomain  string
	SiteID     string
	DomainID   string
	TargetPort int
	SSL        bool
	SSO        bool
}

// ParseLabels reads pangolin.* labels and returns a ResourceSpec.
// Returns nil, nil if pangolin.enable != "true" (container should be ignored).
// Returns an error if required labels are missing or invalid.
func ParseLabels(labels map[string]string, cfg *Config) (*ResourceSpec, error) {
	if labels["pangolin.enable"] != "true" {
		return nil, nil
	}

	spec := &ResourceSpec{
		Name:     labels["pangolin.name"],
		Subdomain: labels["pangolin.subdomain"],
		SiteID:   labels["pangolin.site-id"],
		DomainID: labels["pangolin.domain-id"],
		SSL:      labels["pangolin.ssl"] == "true",
		SSO:      labels["pangolin.sso"] == "true",
	}

	if spec.Name == "" {
		return nil, fmt.Errorf("pangolin.name is required")
	}
	if spec.Subdomain == "" {
		return nil, fmt.Errorf("pangolin.subdomain is required")
	}

	portStr := labels["pangolin.target.port"]
	if portStr == "" {
		return nil, fmt.Errorf("pangolin.target.port is required")
	}
	port, err := strconv.Atoi(portStr)
	if err != nil || port < 1 || port > 65535 {
		return nil, fmt.Errorf("invalid pangolin.target.port: %q", portStr)
	}
	spec.TargetPort = port

	// Apply defaults from config if not overridden by label.
	if spec.SiteID == "" {
		spec.SiteID = cfg.PangolinSiteID
	}
	if spec.DomainID == "" {
		spec.DomainID = cfg.PangolinDomainID
	}

	return spec, nil
}
