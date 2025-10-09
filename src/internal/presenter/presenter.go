package presenter

import (
	"context"
	"fmt"
	"rogue/internal/domain"
	"rogue/internal/presenter/goncursesinit"
	"sync"

	"github.com/rthornton128/goncurses"
)

func Init(ctx context.Context, wg *sync.WaitGroup) {
	stdscr := goncursesinit.Init()
	ctx2, cancel := context.WithCancel(ctx)

	winMain, MainWindowInitErr := goncursesinit.MainWindowInit(stdscr)
	if MainWindowInitErr != nil {
		End()
		cancel()
		fmt.Println(MainWindowInitErr)
		return
	}
	winMsg, MessageWindowInitErr := goncursesinit.MessageWindowInit(stdscr)
	if MessageWindowInitErr != nil {
		End()
		cancel()
		fmt.Println(MessageWindowInitErr)
		return
	}

	winStats, StatsWindowInitErr := goncursesinit.StatsWindowInit(stdscr)
	if StatsWindowInitErr != nil {
		End()
		cancel()
		fmt.Println(StatsWindowInitErr)
		return
	}

	drawer := NewDrawer(winMain, winStats, winMsg)
	domain.Init(drawer)
	drawer.Run(ctx2, wg)

	gameLoop(ctx2, drawer, winMsg, cancel)

	winMain.Delete()
	winMsg.Delete()
	winStats.Delete()

}

func End() {
	domain.End()
	goncursesinit.End()
}

func gameLoop(ctx context.Context, drawer *Drawer, win *goncurses.Window, cancel context.CancelFunc) {
	domain.RefreshMap()
	domain.RefreshStats()

	for {
		select {
		case <-ctx.Done():
			return
		case key := <-drawer.GetKeysChannel():
			moveStrokes(key, cancel)
		}
	}
}
