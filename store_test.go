package main

import (
	"os"
	"testing"
)

func TestStore_SetGetDelete(t *testing.T) {
	f := tempStateFile(t)

	s, err := NewStore(f)
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}

	// Container mappings.
	s.SetContainer("container1", "resource1")
	id, ok := s.GetContainer("container1")
	if !ok || id != "resource1" {
		t.Errorf("GetContainer: got %q, %v; want resource1, true", id, ok)
	}

	s.DeleteContainer("container1")
	_, ok = s.GetContainer("container1")
	if ok {
		t.Error("expected container1 to be deleted")
	}

	// Service mappings.
	s.SetService("proj/svc", "resource2")
	id, ok = s.GetService("proj/svc")
	if !ok || id != "resource2" {
		t.Errorf("GetService: got %q, %v; want resource2, true", id, ok)
	}

	s.DeleteService("proj/svc")
	_, ok = s.GetService("proj/svc")
	if ok {
		t.Error("expected proj/svc to be deleted")
	}
}

func TestStore_Persistence(t *testing.T) {
	f := tempStateFile(t)

	s1, err := NewStore(f)
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	s1.SetContainer("container1", "resource1")
	s1.SetService("proj/svc", "resource1")

	// Load a fresh instance from the same file.
	s2, err := NewStore(f)
	if err != nil {
		t.Fatalf("NewStore (reload): %v", err)
	}
	id, ok := s2.GetContainer("container1")
	if !ok || id != "resource1" {
		t.Errorf("persistence GetContainer: got %q, %v", id, ok)
	}
	id, ok = s2.GetService("proj/svc")
	if !ok || id != "resource1" {
		t.Errorf("persistence GetService: got %q, %v", id, ok)
	}
}

func TestStore_NewFile(t *testing.T) {
	// File doesn't exist yet — NewStore should succeed with an empty state.
	f := tempStateFile(t)
	os.Remove(f) // ensure it doesn't exist

	s, err := NewStore(f)
	if err != nil {
		t.Fatalf("NewStore on missing file: %v", err)
	}
	if s.Count() != 0 {
		t.Errorf("expected 0 containers, got %d", s.Count())
	}
}

func TestStore_Count(t *testing.T) {
	f := tempStateFile(t)
	s, err := NewStore(f)
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}

	if s.Count() != 0 {
		t.Errorf("initial count: got %d, want 0", s.Count())
	}
	s.SetContainer("c1", "r1")
	s.SetContainer("c2", "r2")
	if s.Count() != 2 {
		t.Errorf("after 2 inserts: got %d, want 2", s.Count())
	}
}

func TestStore_Snapshot(t *testing.T) {
	f := tempStateFile(t)
	s, err := NewStore(f)
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	s.SetContainer("c1", "r1")
	s.SetService("p/s", "r1")

	snap := s.Snapshot()
	if snap.Containers["c1"] != "r1" {
		t.Errorf("snapshot containers: got %v", snap.Containers)
	}
	if snap.Services["p/s"] != "r1" {
		t.Errorf("snapshot services: got %v", snap.Services)
	}

	// Mutating the snapshot must not affect the store.
	snap.Containers["c2"] = "r2"
	if s.Count() != 1 {
		t.Error("snapshot mutation leaked into store")
	}
}

// tempStateFile creates a temporary file and registers cleanup, returning its path.
func tempStateFile(t *testing.T) string {
	t.Helper()
	f, err := os.CreateTemp("", "pangolin-companion-store-*.json")
	if err != nil {
		t.Fatalf("create temp file: %v", err)
	}
	f.Close()
	t.Cleanup(func() { os.Remove(f.Name()) })
	return f.Name()
}
