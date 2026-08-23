package main

import (
	"context"
	"github.com/example/feature-config-service/internal/adapter/cache"
	"github.com/example/feature-config-service/internal/adapter/http"
	"github.com/example/feature-config-service/internal/application"
	"github.com/example/feature-config-service/internal/infrastructure/config"
	"github.com/example/feature-config-service/internal/infrastructure/logging"
	"github.com/example/feature-config-service/internal/infrastructure/metrics"
	"github.com/example/feature-config-service/internal/infrastructure/repository"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	cfg := config.Load()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	store := repository.NewMemory()
	svc := application.NewService(store, cache.NewMemory())
	srv := httpadapter.New(svc, logging.New(), metrics.New())
	if err := httpadapter.Serve(ctx, cfg.HTTPAddr, cfg.ShutdownSeconds, srv.Handler()); err != nil {
		panic(err)
	}
}
