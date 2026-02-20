package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"sync"
)

// State is the persisted containerID → resourceID mapping.
type State struct {
	// Containers maps containerID → pangolinResourceID.
	Containers map[string]string `json:"containers"`
	// Services maps "project/service" → pangolinResourceID for Compose deduplication.
	Services map[string]string `json:"services"`
}

// Store is a thread-safe, JSON-backed persistent state store.
type Store struct {
	mu    sync.Mutex
	path  string
	state State
}

// NewStore loads state from path (creating an empty store if the file doesn't exist).
func NewStore(path string) (*Store, error) {
	s := &Store{
		path: path,
		state: State{
			Containers: make(map[string]string),
			Services:   make(map[string]string),
		},
	}
	if err := s.load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("load state from %s: %w", path, err)
	}
	return s, nil
}

func (s *Store) load() error {
	data, err := os.ReadFile(s.path)
	if err != nil {
		return err
	}
	if len(data) == 0 {
		return nil
	}
	if err := json.Unmarshal(data, &s.state); err != nil {
		return fmt.Errorf("parse state file: %w", err)
	}
	// Ensure maps are initialised even if they were absent in the JSON.
	if s.state.Containers == nil {
		s.state.Containers = make(map[string]string)
	}
	if s.state.Services == nil {
		s.state.Services = make(map[string]string)
	}
	log.Printf("store: loaded %d container(s) from %s", len(s.state.Containers), s.path)
	return nil
}

func (s *Store) save() {
	data, err := json.MarshalIndent(s.state, "", "  ")
	if err != nil {
		log.Printf("store: marshal: %v", err)
		return
	}
	if err := os.WriteFile(s.path, data, 0644); err != nil {
		log.Printf("store: write %s: %v", s.path, err)
	}
}

// SetContainer associates a containerID with a pangolinResourceID and persists.
func (s *Store) SetContainer(containerID, resourceID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.state.Containers[containerID] = resourceID
	s.save()
}

// GetContainer returns the resourceID for a containerID.
func (s *Store) GetContainer(containerID string) (string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	id, ok := s.state.Containers[containerID]
	return id, ok
}

// DeleteContainer removes a containerID mapping and persists.
func (s *Store) DeleteContainer(containerID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.state.Containers, containerID)
	s.save()
}

// SetService associates a "project/service" key with a pangolinResourceID and persists.
func (s *Store) SetService(serviceKey, resourceID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.state.Services[serviceKey] = resourceID
	s.save()
}

// GetService returns the resourceID for a "project/service" key.
func (s *Store) GetService(serviceKey string) (string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	id, ok := s.state.Services[serviceKey]
	return id, ok
}

// DeleteService removes a "project/service" mapping and persists.
func (s *Store) DeleteService(serviceKey string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.state.Services, serviceKey)
	s.save()
}

// Snapshot returns a copy of the current state (safe to read without holding the lock).
func (s *Store) Snapshot() State {
	s.mu.Lock()
	defer s.mu.Unlock()
	containers := make(map[string]string, len(s.state.Containers))
	for k, v := range s.state.Containers {
		containers[k] = v
	}
	services := make(map[string]string, len(s.state.Services))
	for k, v := range s.state.Services {
		services[k] = v
	}
	return State{Containers: containers, Services: services}
}

// Count returns the number of tracked containers.
func (s *Store) Count() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.state.Containers)
}
