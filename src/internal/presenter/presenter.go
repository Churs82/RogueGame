package presenter

import (
	"context"
	"fmt"
	"rogue/internal/data"
	"rogue/internal/domain"
	"rogue/internal/presenter/goncursesinit"
	"sync"

	gc "github.com/rthornton128/goncurses"
)

func Init(ctx context.Context, wg *sync.WaitGroup) {
	stdscr := goncursesinit.Init()
	ctx2, cancel := context.WithCancel(ctx)
	win, MainWindowInitErr := goncursesinit.MainWindowInit(stdscr)
	if MainWindowInitErr != nil {
		End()
		cancel()
		fmt.Println(MainWindowInitErr)
		return
	}

	win.Print("Main Window")
	win.Refresh()

	wg.Add(1)

	go refreshLoop(ctx2, wg, win)
	domain.Init()
	gameLoop(ctx2, win, cancel)
}

func End() {
	domain.End()
	goncursesinit.End()
}

func gameLoop(ctx context.Context, win *gc.Window, cancel context.CancelFunc) {
	for {
		select {
		case <-ctx.Done():
			return
		default:
			keystrokes(ctx, win, cancel)
		}
	}
}

func refreshLoop(ctx context.Context, wg *sync.WaitGroup, win *gc.Window) {
	defer wg.Done()
	for {
		select {
		case <-ctx.Done():
			return
		case GM := <-domain.GetMapChannel():
			PrintMap(GM, win)

			/* TODO: presenter.PrintStats function and domain logic for it.
			case GS :=<-domain.GetStatsChannel():
			PrintStats(GS, win)
			*/
		}
	}
}

func PrintMap(GM domain.GameMap, win *gc.Window) {
	for i, a := range GM {
		for j, v := range a {
			if v > 0 {
				win.MoveAddChar(i+1, j+1, data.Pixels[v/data.ObjectSubTypeMask])
			}
		}
	}
	win.Refresh()
}
