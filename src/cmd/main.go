package main

import (
	"rogue/internal/presenter"
	"context"
	"sync"
	"fmt"
)

func main() {
	wg := &sync.WaitGroup{}
	presenter.Init(context.Background(), wg)
	wg.Wait()           // Wait for all workers to finish
	fmt.Println("All workers have exited.")
}
