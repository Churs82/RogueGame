package presenter

import (
	"context"
	"fmt"
	"rogue/internal/data"
	"rogue/internal/domain"
	"rogue/internal/presenter/goncursesinit"
	"sync"

	"github.com/rthornton128/goncurses"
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

	winMsg.MovePrintf(1, 1, "Get ready!!!")
	winMsg.Refresh()

	wg.Add(1)

	domain.Init()

	go refreshLoop(ctx2, wg, winMain, winStats)

	gameLoop(ctx2, winMsg, cancel)
}

func End() {
	domain.End()
	goncursesinit.End()
}

func gameLoop(ctx context.Context, win *gc.Window, cancel context.CancelFunc) {
	domain.RefreshMap()
	domain.RefreshStats()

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
		case GS := <-domain.GetStatsChannel():
			PrintStats(GS, winStats)
		}
	}
}

func PrintMap(GM domain.GameMap, win *gc.Window) {
	//win.Clear()
	for y, a := range GM {
		for x, v := range a {
			win.MoveAddChar(y+2, x+1, data.Pixels[v/data.ObjectSubTypeMask])
		}
	}
	win.Refresh()
}

func PrintStats(GS domain.GameStats, winStats *gc.Window) {
	//winStats.Clear()
	winStats.MovePrintf(1, 15, "%d", GS.Level)
	winStats.MovePrintf(1, 27, "%d(%d)", GS.Hits, GS.HitsMax)
	winStats.MovePrintf(1, 42, "%d", GS.Str)
	winStats.MovePrintf(1, 58, "%d", GS.Gold)
	winStats.MovePrintf(1, 75, "%d", GS.Armor)
	winStats.Refresh()
}

func showMessages(mchan chan string, win *goncurses.Window) {
	win.Clear()
	for ch := range mchan {
		win.MovePrint(1, 1, ch)
		win.Refresh()
		win.GetChar()
	}
}
