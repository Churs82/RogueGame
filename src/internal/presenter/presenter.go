package presenter

import (
	"rogue/internal/data"
	"rogue/internal/domain"
	"rogue/internal/presenter/goncursesinit"
	"context"
	"github.com/rthornton128/goncurses"
	"sync"
)

func Init(ctx context.Context, wg *sync.WaitGroup) {
	stdscr := goncursesinit.Init()
	ctx2, cancel := context.WithCancel(ctx)
	win, _ := goncursesinit.MainWindowInit(stdscr)

	win.Print("Main Window")
	win.Refresh()
	

	domain.Init(ctx2, wg)
	wg.Add(1)
	go RefreshLoop(ctx2,wg,win,cancel)
	
}

func End() {
	goncursesinit.End()
}



func waitChar(win *goncurses.Window,cancel context.CancelFunc) {
	
		char := win.GetChar()
		if char == 'q' {
			win.MovePrint(1,1,"Main Window CLOSING", char)	
			End()
			cancel()
		} else {
			win.MovePrint(1,1,"Main Window ", char)
		}
	
}


func RefreshLoop(ctx context.Context,wg *sync.WaitGroup, win *goncurses.Window, cancel context.CancelFunc) {
	defer wg.Done()
	for{
		select {
		case <-ctx.Done():
			return
		case GM := <-domain.GetMapChannel():
			PrintMap(GM, win)
			waitChar(win,cancel)
		}
	}
}

func PrintMap(GM domain.GameMap, win *goncurses.Window) {
	for i := 0; i < data.GameHight; i++ {
		for j := 0; j < data.GameWidth; j++ {
			if GM[i][j] >0 {win.MovePrint(i, j, GM[i][j])}
		}
	}
	win.Refresh()
}
