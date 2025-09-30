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
	for {
		select {
		case <-ctx.Done():
			return
		case GM, ok := <-domain.GetMapChannel():
			if !ok {
				return
			}
			PrintMap(GM, win)
			if keystrokes(ctx, win, cancel) { // если вернуло true — выходим
				return
			}
		}
	}
}

func PrintMap(GM domain.GameMap, win *gc.Window) {
	win.Clear()
	win.Box(gc.ACS_VLINE, gc.ACS_HLINE)

	// Рисуем тайлы
	for i := 0; i < len(GM); i++ {
		for j := 0; j < len(GM[i]); j++ {
			val := GM[i][j]
			tileType := val / data.ObjectSubTypeMask
			if char, ok := data.Pixels[tileType]; ok {
				win.MoveAddChar(i+1, j+1, char)
			}
		}
	}

	// Рисуем игрока
	player := domain.GetPlayer()
	x, y := player.Location.X, player.Location.Y
	if x >= 0 && x < data.GameWidth && y >= 0 && y < data.GameHeight {
		win.MoveAddChar(y+1, x+1, '@')
	}

	win.Refresh()
}
