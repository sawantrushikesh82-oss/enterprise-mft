package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"enterprise-mft/sync-engine/internal/config"
	"enterprise-mft/sync-engine/internal/logger"
	"enterprise-mft/sync-engine/internal/metrics"
	"enterprise-mft/sync-engine/internal/rsync"
	"enterprise-mft/sync-engine/internal/watcher"
)

func main() {
	cfg := config.Load()
	log := logger.New(cfg.LogLevel)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	log.Info("starting sync-engine", "env", cfg.AppEnv)

	metricsServer := metrics.NewServer(cfg.MetricsAddr, log)
	go metricsServer.Start(ctx)

	rsyncClient := rsync.NewClient(log)
	fileWatcher := watcher.New(log, rsyncClient)

	if err := fileWatcher.Run(ctx); err != nil {
		log.Error("watcher stopped with error", "error", err)
		os.Exit(1)
	}

	log.Info("sync-engine stopped")
}
