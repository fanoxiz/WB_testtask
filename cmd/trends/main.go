package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"wb_test/internal/aggregator"
	"wb_test/internal/antifraud"
	"wb_test/internal/api"
	"wb_test/internal/config"
	"wb_test/internal/consumer"
	"wb_test/internal/stoplist"
	"wb_test/internal/topcache"
)

const (
	readHeaderTimeout = 5 * time.Second
	shutdownTimeout   = 10 * time.Second
)

func main() {
	cfg := config.MustLoad()

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: cfg.LogLevel,
	}))
	slog.SetDefault(logger)

	cache, err := topcache.New(cfg.TopMaxN)
	if err != nil {
		slog.Error("top cache init failed", "err", err)
		return
	}
	agg, err := aggregator.New(cfg.Window, cfg.Bucket)
	if err != nil {
		slog.Error("aggregator init failed", "err", err)
		return
	}
	stopList := stoplist.New(cfg.StoplistInit)
	deduper, err := antifraud.New(cfg.Window, cfg.Bucket)
	if err != nil {
		slog.Error("antifraud init failed", "err", err)
		return
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go topcache.RunRefresher(ctx, agg, cache, cfg.TopRefresh, stopList)

	consumerLogger := slog.Default().With("component", "consumer")
	cons, err := consumer.New(consumer.Config{
		Brokers: cfg.KafkaBrokers,
		Topic:   cfg.KafkaTopic,
		GroupID: cfg.KafkaGroupID,
	}, agg, deduper, consumerLogger)
	if err != nil {
		slog.Error("consumer init failed", "err", err)
		return
	}
	defer func() {
		if err := cons.Close(); err != nil {
			slog.Warn("consumer close failed", "err", err)
		}
	}()
	go func() {
		if err := cons.Run(ctx); err != nil {
			slog.Error("consumer stopped", "err", err)
		}
	}()

	ready := api.NewReadiness()
	topHandler := api.NewTopHandler(cache, cfg.TopMaxN)
	stoplistHandler := api.NewStoplistHandler(stopList)

	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", api.HealthzHandler)
	mux.HandleFunc("/readyz", ready.ReadyzHandler)
	mux.HandleFunc("/api/v1/trends/top", topHandler)
	mux.HandleFunc("/api/v1/admin/stoplist", stoplistHandler)
	mux.HandleFunc("/api/v1/admin/stoplist/", stoplistHandler)

	srv := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           mux,
		ReadHeaderTimeout: readHeaderTimeout,
	}

	errCh := make(chan error, 1)
	go func() {
		ready.SetReady()
		slog.Info("http server started", "addr", cfg.HTTPAddr)
		errCh <- srv.ListenAndServe()
	}()

	select {
	case <-ctx.Done():
		slog.Info("shutdown signal received")
	case err := <-errCh:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("http server error", "err", err)
		}
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		slog.Error("http server shutdown failed", "err", err)
	}

	slog.Info("shutdown complete")
}
