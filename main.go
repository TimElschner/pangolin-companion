package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/docker/docker/client"
)

func main() {
	log.SetFlags(log.Ldate | log.Ltime | log.Lmsgprefix)
	log.SetPrefix("[pangolin-companion] ")

	cfg, err := LoadConfig()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	log.Printf("Pangolin API: %s", cfg.PangolinAPIURL)
	log.Printf("Org ID: %s", cfg.PangolinOrgID)
	log.Printf("Site ID: %s", cfg.PangolinSiteID)
	log.Printf("Domain ID: %s", cfg.PangolinDomainID)
	log.Printf("Cleanup on stop: %v", cfg.CleanupOnStop)
	log.Printf("State file: %s", cfg.StateFile)
	log.Printf("Health port: %s", cfg.HealthPort)

	store, err := NewStore(cfg.StateFile)
	if err != nil {
		log.Fatalf("store: %v", err)
	}

	dockerClient, err := client.NewClientWithOpts(
		client.FromEnv,
		client.WithAPIVersionNegotiation(),
	)
	if err != nil {
		log.Fatalf("docker client: %v", err)
	}
	defer dockerClient.Close()

	pangolinClient := NewPangolinClient(cfg)
	healthServer := NewHealthServer(cfg, store)
	reconciler := NewReconciler(cfg, dockerClient, pangolinClient, store)
	watcher := NewWatcher(dockerClient, reconciler, healthServer)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Handle shutdown signals.
	go func() {
		sig := make(chan os.Signal, 1)
		signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
		<-sig
		log.Println("shutting down...")
		cancel()
	}()

	// Startup reconciliation: create resources for already-running containers.
	reconciler.Reconcile(ctx)

	// Start health server in background.
	go healthServer.Run(ctx)

	// Watch Docker events (blocks until ctx cancelled).
	watcher.Run(ctx)
}
