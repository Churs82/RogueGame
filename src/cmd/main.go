package main

import (
	"context"
	"fmt"
	"rogue/internal/presenter"
	"sync"
)

func main() {
	wg := &sync.WaitGroup{}
	presenter.Init(context.Background(), wg)
	defer presenter.End()
	wg.Wait() // Wait for all workers to finish
	fmt.Println("All workers have exited.")
}
