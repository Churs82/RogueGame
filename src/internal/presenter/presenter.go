package presenter

import (
	"context"
	"fmt"
	"rogue/internal/datalayer"
	"rogue/internal/domain"
	"rogue/internal/presenter/goncursesinit"
	"sync"
)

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

	drawer := NewDrawer(winMain, winStats, winMsg)
	saver := &datalayer.JSONSaver{}
	domain.Init(drawer, saver)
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

func gameLoop(ctx context.Context, drawer *Drawer) {
	domain.RefreshMap()
	domain.RefreshStats()
	drawer.DrawMessage("Welcome to Rogue! ")

	for {
		select {
		case <-ctx.Done():
			drawer.Close()
			return
		case <-drawer.exitChannel:
			return
		case key := <-drawer.GetKeysChannel():
			moveStrokes(key, drawer.Close, drawer)
		}
	}
}
