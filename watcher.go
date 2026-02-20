package main

import (
	"context"
	"log"

	"github.com/docker/docker/api/types/events"
	"github.com/docker/docker/api/types/filters"
	"github.com/docker/docker/client"
)

// Watcher streams Docker container events and dispatches them to the Reconciler.
type Watcher struct {
	docker       *client.Client
	reconciler   *Reconciler
	healthServer *HealthServer
}

// NewWatcher creates a new Watcher.
func NewWatcher(docker *client.Client, reconciler *Reconciler, healthServer *HealthServer) *Watcher {
	return &Watcher{
		docker:       docker,
		reconciler:   reconciler,
		healthServer: healthServer,
	}
}

// Run streams Docker events until ctx is cancelled.
func (w *Watcher) Run(ctx context.Context) {
	eventsCh, errsCh := w.docker.Events(ctx, events.ListOptions{
		Filters: filters.NewArgs(
			filters.Arg("type", "container"),
			filters.Arg("event", "start"),
			filters.Arg("event", "die"),
		),
	})

	log.Println("watcher: listening for Docker container events")

	for {
		select {
		case <-ctx.Done():
			log.Println("watcher: shutting down")
			return
		case err := <-errsCh:
			if err != nil && ctx.Err() == nil {
				log.Printf("watcher: Docker events error: %v", err)
			}
			return
		case ev := <-eventsCh:
			w.handle(ctx, ev)
		}
	}
}

func (w *Watcher) handle(ctx context.Context, ev events.Message) {
	w.healthServer.RecordEvent()

	switch string(ev.Action) {
	case "start":
		log.Printf("watcher: container start %s", shortID(ev.Actor.ID))
		if err := w.reconciler.HandleStart(ctx, ev.Actor.ID); err != nil {
			log.Printf("watcher: handle start %s: %v", shortID(ev.Actor.ID), err)
		}
	case "die":
		log.Printf("watcher: container die %s", shortID(ev.Actor.ID))
		w.reconciler.HandleDie(ctx, ev.Actor.ID, ev.Actor.Attributes)
	}
}
