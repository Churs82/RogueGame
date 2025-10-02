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

	domain.Init(ctx2, wg)
	wg.Add(1)
	go RefreshLoop(ctx2, wg, win, cancel)
}

func End() {
	goncursesinit.End()
}

func RefreshLoop(ctx context.Context, wg *sync.WaitGroup, win *gc.Window, cancel context.CancelFunc) {
	defer wg.Done()
	PrintMap(<-domain.GetMapChannel(), win)
	for {
		select {
		case <-ctx.Done():
			return
		case <-domain.GetMapChannel():
			keystrokes(ctx, win, cancel)
			PrintMap(<-domain.GetMapChannel(), win)
		}
	}
}

func PrintMap(GM domain.GameMap, win *gc.Window) {
	win.Clear()
	win.Box(gc.ACS_VLINE, gc.ACS_HLINE)

	for i, a := range GM {
		for j, v := range a {
			if v > -1 {
				win.MoveAddChar(i+1, j+1, data.Pixels[v/data.ObjectSubTypeMask])
			}
		}
	}

	win.Refresh()
}
