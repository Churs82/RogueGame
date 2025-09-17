package presenter

import (
	"rogue/internal/data"
	"rogue/internal/domain"
	"rogue/internal/presenter/goncursesinit"
	"context"
	"sync"
	"fmt" 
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
	go RefreshLoop(ctx2,wg,win,cancel)
	
}

func End() {
	goncursesinit.End()
}



func RefreshLoop(ctx context.Context,wg *sync.WaitGroup, win *gc.Window, cancel context.CancelFunc) {
	defer wg.Done()
	for{
		select {
		case <-ctx.Done():
			return
		case GM := <-domain.GetMapChannel():
			PrintMap(GM, win)
			keystrokes(ctx, win, cancel)
		}
	}
}

func PrintMap(GM domain.GameMap, win *gc.Window) {
	for i := 0; i < data.GameHeight; i++ {
		for j := 0; j < data.GameWidth; j++ {
			if GM[i][j] > -1 {
				win.MovePrintf(i + 1, j + 1, "%s", data.Pixels[GM[i][j]])
			}
		}
	}
	win.Refresh()
}
