package watcher

import (
	"context"
	"log/slog"
	"time"
)

type SyncClient interface {
	Check(ctx context.Context) error
}

type Watcher struct {
	log    *slog.Logger
	client SyncClient
}

func New(log *slog.Logger, client SyncClient) *Watcher {
	return &Watcher{
		log:    log,
		client: client,
	}
}

func (w *Watcher) Run(ctx context.Context) error {
	w.log.Info("watcher initialized")

	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			if err := w.client.Check(ctx); err != nil {
				w.log.Warn("sync client check failed", "error", err)
			}
		}
	}
}
