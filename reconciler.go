package main

import (
	"context"
	"fmt"
	"log"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/client"
)

// Reconciler manages the lifecycle of Pangolin resources driven by Docker events.
type Reconciler struct {
	cfg      *Config
	docker   *client.Client
	pangolin *PangolinClient
	store    *Store
}

// NewReconciler creates a new Reconciler.
func NewReconciler(cfg *Config, docker *client.Client, pangolin *PangolinClient, store *Store) *Reconciler {
	return &Reconciler{
		cfg:      cfg,
		docker:   docker,
		pangolin: pangolin,
		store:    store,
	}
}

// Reconcile scans all running containers and creates missing Pangolin resources.
// Called once on startup before event streaming begins.
func (r *Reconciler) Reconcile(ctx context.Context) {
	containers, err := r.docker.ContainerList(ctx, container.ListOptions{})
	if err != nil {
		log.Printf("reconciler: list containers: %v", err)
		return
	}
	log.Printf("reconciler: scanning %d running container(s)", len(containers))
	for _, c := range containers {
		if err := r.HandleStart(ctx, c.ID); err != nil {
			log.Printf("reconciler: startup reconcile %s: %v", shortID(c.ID), err)
		}
	}
}

// HandleStart creates a Pangolin resource for a started container if it carries
// the required pangolin.* labels. Idempotent: already-tracked containers are skipped.
func (r *Reconciler) HandleStart(ctx context.Context, containerID string) error {
	// Skip if already tracked.
	if _, ok := r.store.GetContainer(containerID); ok {
		return nil
	}

	inspect, err := r.docker.ContainerInspect(ctx, containerID)
	if err != nil {
		return fmt.Errorf("inspect %s: %w", shortID(containerID), err)
	}

	spec, err := ParseLabels(inspect.Config.Labels, r.cfg)
	if err != nil {
		return fmt.Errorf("parse labels on %s: %w", shortID(containerID), err)
	}
	if spec == nil {
		return nil // not a pangolin-managed container
	}

	// Deduplicate Compose replicas: if another replica already created the resource, reuse it.
	serviceKey := composeServiceKey(inspect.Config.Labels)
	if serviceKey != "" {
		if existingID, ok := r.store.GetService(serviceKey); ok {
			log.Printf("reconciler: reusing resource %s for replica container %s (service %s)",
				existingID, shortID(containerID), serviceKey)
			r.store.SetContainer(containerID, existingID)
			return nil
		}
	}

	// Determine container IP for the backend target.
	ip, err := containerIP(inspect)
	if err != nil {
		return fmt.Errorf("get IP for %s: %w", shortID(containerID), err)
	}

	// Create the Pangolin resource.
	resourceID, err := r.pangolin.CreateResource(spec.SiteID, spec)
	if err != nil {
		return fmt.Errorf("create resource for %s (%s): %w", spec.Subdomain, shortID(containerID), err)
	}
	log.Printf("reconciler: created resource %s → subdomain=%s container=%s",
		resourceID, spec.Subdomain, shortID(containerID))

	// Create the backend target; clean up the resource on failure.
	if err := r.pangolin.CreateTarget(resourceID, ip, spec.TargetPort); err != nil {
		_ = r.pangolin.DeleteResource(resourceID)
		return fmt.Errorf("create target %s:%d: %w", ip, spec.TargetPort, err)
	}
	log.Printf("reconciler: created target %s:%d for resource %s", ip, spec.TargetPort, resourceID)

	// Persist the mapping.
	r.store.SetContainer(containerID, resourceID)
	if serviceKey != "" {
		r.store.SetService(serviceKey, resourceID)
	}
	return nil
}

// HandleDie deletes the Pangolin resource for a stopped container (when CLEANUP_ON_STOP=true).
// labels is the map from ev.Actor.Attributes and may contain Compose labels.
func (r *Reconciler) HandleDie(ctx context.Context, containerID string, labels map[string]string) {
	resourceID, ok := r.store.GetContainer(containerID)
	if !ok {
		return // not a managed container
	}

	if !r.cfg.CleanupOnStop {
		log.Printf("reconciler: CLEANUP_ON_STOP=false, keeping resource %s for container %s",
			resourceID, shortID(containerID))
		return
	}

	if err := r.pangolin.DeleteResource(resourceID); err != nil {
		log.Printf("reconciler: delete resource %s (container %s): %v",
			resourceID, shortID(containerID), err)
	} else {
		log.Printf("reconciler: deleted resource %s for container %s",
			resourceID, shortID(containerID))
	}

	r.store.DeleteContainer(containerID)

	// Remove the service key if this was the representative container for that service.
	serviceKey := composeServiceKey(labels)
	if serviceKey != "" {
		if sid, ok := r.store.GetService(serviceKey); ok && sid == resourceID {
			r.store.DeleteService(serviceKey)
		}
	}
}

// ---- helpers ----

// composeServiceKey returns "project/service" when Docker Compose labels are present.
func composeServiceKey(labels map[string]string) string {
	project := labels["com.docker.compose.project"]
	service := labels["com.docker.compose.service"]
	if project != "" && service != "" {
		return project + "/" + service
	}
	return ""
}

// containerIP returns the first usable IP address for a container.
// Prefers the bridge network; falls back to the first network with an assigned IP.
func containerIP(inspect types.ContainerJSON) (string, error) {
	if netw, ok := inspect.NetworkSettings.Networks["bridge"]; ok && netw.IPAddress != "" {
		return netw.IPAddress, nil
	}
	for _, netw := range inspect.NetworkSettings.Networks {
		if netw.IPAddress != "" {
			return netw.IPAddress, nil
		}
	}
	return "", fmt.Errorf("no IP address found for container %s", shortID(inspect.ID))
}

// shortID returns the first 12 characters of a container ID.
func shortID(id string) string {
	if len(id) > 12 {
		return id[:12]
	}
	return id
}
