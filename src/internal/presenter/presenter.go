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
	winMain, MainWindowInitErr := goncursesinit.MainWindowInit(stdscr)
	if MainWindowInitErr != nil {
		End()
		cancel()
		fmt.Println(MainWindowInitErr)
		return
	}
	winStats, StatsWindowInitErr := goncursesinit.StatsWindowInit(stdscr)
	if StatsWindowInitErr != nil {
		End()
		cancel()
		fmt.Println(StatsWindowInitErr)
		return
	}

	winMain.Print("Main Window")
	winMain.Refresh()

	wg.Add(1)

	go refreshLoop(ctx2, wg, winMain, winStats)
	domain.Init()
	gameLoop(ctx2, winMain, cancel)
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

func refreshLoop(ctx context.Context, wg *sync.WaitGroup, winMain *gc.Window, winStats *gc.Window) {
	defer wg.Done()
	for {
		select {
		case <-ctx.Done():
			return
		case GM := <-domain.GetMapChannel():
			PrintMap(GM, winMain)

		//  TODO: presenter.PrintStats function and domain logic for it.
			// GS := <-domain.GetStatsChannel()

			PrintStats(domain.GameStats{
				Level:   1,
				Hits:    10,
				HitsMax: 20,
				Str:     7,
				StrMax:  70,
				Gold:    9000,
				Armor:   37,
				Exp:     177,
				ExpMax:  797,
				Message: "Broooooo, do you ...?",
			}, winMain, winStats)
		}
	}
}

func PrintMap(GM domain.GameMap, win *gc.Window) {
	// win.Clear()
	for i, a := range GM {
		for j, v := range a {

			if v > 0 {
				win.MoveAddChar(i + 2, j + 1, data.Pixels[v/data.ObjectSubTypeMask])
			}
		}
	}
	win.Refresh()
}

func PrintStats(GS domain.GameStats, winMain *gc.Window, winStats *gc.Window) {
	winStats.MovePrintf(1, 15, "%d", GS.Level)
	winStats.MovePrintf(1, 27, "%d(%d)", GS.Hits, GS.HitsMax)
	winStats.MovePrintf(1, 42, "%d(%d)", GS.Str, GS.StrMax)
	
	winStats.MovePrintf(1, 58, "%d", GS.Gold)
	winStats.MovePrintf(1, 75, "%d", GS.Armor)
	winStats.MovePrintf(1, 88, "%d(%d)", GS.Exp, GS.ExpMax)
	winMain.MovePrintf(1, 1, "%s", GS.Message)


	winStats.Refresh()
}
