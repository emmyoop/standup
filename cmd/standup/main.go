package main

import (
	"context"
	"flag"
	"log"
	"os/signal"
	"syscall"

	"github.com/emmyoop/standup/internal/app"
	"github.com/emmyoop/standup/internal/config"
)

func main() {
	defaultPath, err := config.DefaultPath()
	if err != nil {
		log.Fatalf("resolve config path: %v", err)
	}

	configPath := flag.String("config", defaultPath, "path to standup config json")
	flag.Parse()

	if err := config.Ensure(*configPath); err != nil {
		log.Fatalf("prepare config: %v", err)
	}

	cfg, raw, err := config.Load(*configPath)
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	if err := app.New(*configPath, cfg, raw).Run(ctx); err != nil {
		log.Fatalf("run app: %v", err)
	}
}
