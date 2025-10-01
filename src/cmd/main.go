package main

import (
	"context"
	"os/signal"
	"rogue/internal/presenter"
	"sync"
	"syscall"
)

func main() {
	defer presenter.End()
	wg := &sync.WaitGroup{}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	presenter.Init(ctx, wg)
	wg.Wait() // Wait for all workers to finish
}
