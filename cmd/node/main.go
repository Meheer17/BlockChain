package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"blockchain/internal/config"
	"blockchain/internal/node"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config error: %v", err)
	}

	n, err := node.New(cfg)
	if err != nil {
		log.Fatalf("node init error: %v", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := n.Start(ctx); err != nil {
		log.Fatalf("node start error: %v", err)
	}

	<-ctx.Done()
}
