package presenter

import (
	"context"
	"fmt"
	"rogue/internal/datalayer"
	"rogue/internal/domain"
	"rogue/internal/presenter/drawer"
	"rogue/internal/presenter/goncursesinit"
	"rogue/internal/presenter/keystrokes"
	"sync"

	"github.com/rthornton128/goncurses"
)

type Drawer interface {
	Run(wg *sync.WaitGroup)
	GetKeysChannel() chan goncurses.Key
	GetExitChannel() chan struct{}
	DrawMap(GM domain.GameMap)
	DrawStats(GS domain.GameStats)
	DrawMessage(msg string)
	NavigateInventory(store *domain.Backpack)
	WaitForSpace()
	Close()
}

func Init(ctx context.Context, wg *sync.WaitGroup) {
	stdscr := goncursesinit.Init()

	winMain, MainWindowInitErr := goncursesinit.MainWindowInit(stdscr)
	if MainWindowInitErr != nil {
		End()
		fmt.Println(MainWindowInitErr)
		return
	}
	winMsg, MessageWindowInitErr := goncursesinit.MessageWindowInit(stdscr)
	if MessageWindowInitErr != nil {
		End()
		fmt.Println(MessageWindowInitErr)
		return
	}

	winStats, StatsWindowInitErr := goncursesinit.StatsWindowInit(stdscr)
	if StatsWindowInitErr != nil {
		End()
		fmt.Println(StatsWindowInitErr)
		return
	}

	drawer := drawer.NewDrawer(winMain, winStats, winMsg)
	saver := &datalayer.JSONSaver{}
	//ToDo, если загрузка сохранения, то эту версию:
	domain.InitFromJSON(drawer, saver)

	//domain.Init(drawer, saver)
	drawer.Run(wg)

	gameLoop(ctx, drawer)

	wg.Wait()
	winMain.Delete()
	winMsg.Delete()
	winStats.Delete()
}

func End() {
	domain.End()
	goncursesinit.End()
}

func gameLoop(ctx context.Context, drawer Drawer) {
	domain.RefreshMap()
	domain.RefreshStats()
	drawer.DrawMessage("Welcome to Rogue! ")

	for {
		select {
		case <-ctx.Done():
			drawer.Close()
			return
		case <-drawer.GetExitChannel():
			return
		case key := <-drawer.GetKeysChannel():
			keystrokes.MoveStrokes(key, drawer.Close)
		}
	}
}
