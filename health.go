package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"sync/atomic"
	"time"
)

// HealthServer provides /healthz and /status HTTP endpoints.
type HealthServer struct {
	cfg       *Config
	store     *Store
	lastEvent atomic.Value // stores time.Time
}

// NewHealthServer creates a new HealthServer.
func NewHealthServer(cfg *Config, store *Store) *HealthServer {
	h := &HealthServer{cfg: cfg, store: store}
	h.lastEvent.Store(time.Time{}) // initialise so Load() never returns nil
	return h
}

// RecordEvent updates the timestamp of the most recently processed Docker event.
func (h *HealthServer) RecordEvent() {
	h.lastEvent.Store(time.Now())
}

// Run starts the HTTP server and blocks until ctx is cancelled.
func (h *HealthServer) Run(ctx context.Context) {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", h.handleHealthz)
	mux.HandleFunc("/status", h.handleStatus)

	srv := &http.Server{Addr: ":" + h.cfg.HealthPort, Handler: mux}

	go func() {
		<-ctx.Done()
		shutCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutCtx)
	}()

	log.Printf("health: listening on :%s", h.cfg.HealthPort)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Printf("health: server error: %v", err)
	}
}

// GET /healthz — lightweight liveness check.
func (h *HealthServer) handleHealthz(w http.ResponseWriter, _ *http.Request) {
	lastEvent := h.lastEvent.Load().(time.Time)
	lastEventStr := ""
	if !lastEvent.IsZero() {
		lastEventStr = lastEvent.Format(time.RFC3339)
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"status":            "ok",
		"managed_resources": h.store.Count(),
		"last_event":        lastEventStr,
	})
}

type statusEntry struct {
	ContainerID string `json:"container_id"`
	ResourceID  string `json:"resource_id"`
}

// GET /status — lists all tracked container → resource mappings.
func (h *HealthServer) handleStatus(w http.ResponseWriter, _ *http.Request) {
	snap := h.store.Snapshot()
	entries := make([]statusEntry, 0, len(snap.Containers))
	for containerID, resourceID := range snap.Containers {
		entries = append(entries, statusEntry{
			ContainerID: containerID,
			ResourceID:  resourceID,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"resources": entries,
	})
}
