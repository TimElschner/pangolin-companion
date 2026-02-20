package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// PangolinClient talks to the Pangolin Integration API.
type PangolinClient struct {
	cfg    *Config
	client *http.Client
}

// NewPangolinClient creates a new Pangolin API client.
func NewPangolinClient(cfg *Config) *PangolinClient {
	return &PangolinClient{
		cfg:    cfg,
		client: &http.Client{Timeout: 10 * time.Second},
	}
}

// ---- request / response types ----

type createResourceReq struct {
	Name      string `json:"name"`
	Subdomain string `json:"subdomain"`
	DomainID  string `json:"domainId"`
	SSL       bool   `json:"ssl"`
	SSO       bool   `json:"sso"`
}

type createResourceResp struct {
	Data struct {
		ResourceID string `json:"resourceId"`
		FullDomain string `json:"fullDomain"`
	} `json:"data"`
	Success bool `json:"success"`
}

type createTargetReq struct {
	Method  string `json:"method"`
	Address string `json:"address"`
	Port    int    `json:"port"`
	Enabled bool   `json:"enabled"`
}

type listResourcesResp struct {
	Data struct {
		Resources []struct {
			ResourceID string `json:"resourceId"`
			Name       string `json:"name"`
			Subdomain  string `json:"subdomain"`
			FullDomain string `json:"fullDomain"`
		} `json:"resources"`
		Pagination struct {
			Total    int `json:"total"`
			Page     int `json:"page"`
			PageSize int `json:"pageSize"`
		} `json:"pagination"`
	} `json:"data"`
	Success bool `json:"success"`
}

// ---- public methods ----

// CreateResource creates a new Pangolin resource and returns its resource ID.
func (c *PangolinClient) CreateResource(siteID string, spec *ResourceSpec) (string, error) {
	path := fmt.Sprintf("/v1/org/%s/site/%s/resource", c.cfg.PangolinOrgID, siteID)
	body := createResourceReq{
		Name:      spec.Name,
		Subdomain: spec.Subdomain,
		DomainID:  spec.DomainID,
		SSL:       spec.SSL,
		SSO:       spec.SSO,
	}
	respBytes, err := c.apiRequest(http.MethodPut, path, body)
	if err != nil {
		return "", fmt.Errorf("create resource %q: %w", spec.Subdomain, err)
	}
	var resp createResourceResp
	if err := json.Unmarshal(respBytes, &resp); err != nil {
		return "", fmt.Errorf("parse create resource response: %w", err)
	}
	if !resp.Success {
		return "", fmt.Errorf("API returned success=false for create resource")
	}
	return resp.Data.ResourceID, nil
}

// CreateTarget adds a backend target to an existing resource.
func (c *PangolinClient) CreateTarget(resourceID, address string, port int) error {
	path := fmt.Sprintf("/v1/resource/%s/target", resourceID)
	body := createTargetReq{
		Method:  "http",
		Address: address,
		Port:    port,
		Enabled: true,
	}
	if _, err := c.apiRequest(http.MethodPut, path, body); err != nil {
		return fmt.Errorf("create target for resource %s: %w", resourceID, err)
	}
	return nil
}

// DeleteResource removes a resource by ID.
func (c *PangolinClient) DeleteResource(resourceID string) error {
	path := fmt.Sprintf("/v1/resource/%s", resourceID)
	if _, err := c.apiRequest(http.MethodDelete, path, nil); err != nil {
		return fmt.Errorf("delete resource %s: %w", resourceID, err)
	}
	return nil
}

// ResourceSummary is a minimal view of an existing Pangolin resource.
type ResourceSummary struct {
	ResourceID string
	Subdomain  string
}

// ListResources fetches all resources for the configured org (paginated).
func (c *PangolinClient) ListResources() ([]ResourceSummary, error) {
	var all []ResourceSummary
	page := 1
	for {
		path := fmt.Sprintf("/v1/org/%s/resources?page=%d&pageSize=100", c.cfg.PangolinOrgID, page)
		respBytes, err := c.apiRequest(http.MethodGet, path, nil)
		if err != nil {
			return nil, fmt.Errorf("list resources (page %d): %w", page, err)
		}
		var resp listResourcesResp
		if err := json.Unmarshal(respBytes, &resp); err != nil {
			return nil, fmt.Errorf("parse list resources response: %w", err)
		}
		if !resp.Success {
			return nil, fmt.Errorf("API returned success=false for list resources")
		}
		for _, r := range resp.Data.Resources {
			all = append(all, ResourceSummary{ResourceID: r.ResourceID, Subdomain: r.Subdomain})
		}
		if resp.Data.Pagination.Total == 0 || len(all) >= resp.Data.Pagination.Total {
			break
		}
		page++
	}
	return all, nil
}

// ---- internal ----

func (c *PangolinClient) apiRequest(method, path string, body any) ([]byte, error) {
	url := strings.TrimRight(c.cfg.PangolinAPIURL, "/") + path

	var reqBody io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("marshal request body: %w", err)
		}
		reqBody = bytes.NewReader(data)
	}

	req, err := http.NewRequest(method, url, reqBody)
	if err != nil {
		return nil, err
	}
	req.Header.Set("x-api-key", c.cfg.PangolinAPIKey)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response body: %w", err)
	}
	if resp.StatusCode >= 300 {
		return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(respBytes))
	}
	return respBytes, nil
}
