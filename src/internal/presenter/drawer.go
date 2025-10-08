package presenter

import (
	"context"
	"rogue/internal/data"
	"rogue/internal/domain"
	"sync"

	"github.com/rthornton128/goncurses"
)

type Drawer struct {
	mapChannnel     chan domain.GameMap
	statsChannnel   chan domain.GameStats
	messageChannnel chan string
	winMap          *goncurses.Window
	winStats        *goncurses.Window
	winMessage      *goncurses.Window
}

func NewDrawer(winMap *goncurses.Window, winStats *goncurses.Window, winMessage *goncurses.Window) *Drawer {
	return &Drawer{make(chan domain.GameMap), make(chan domain.GameStats), make(chan string), winMap, winStats, winMessage}
}

func (d *Drawer) DrawMap(GM domain.GameMap) {
	d.mapChannnel <- GM
}

func (d *Drawer) DrawStats(GS domain.GameStats) {
	d.statsChannnel <- GS
}

func (d *Drawer) DrawMessage(msg string) {
	d.messageChannnel <- msg
}

func (d *Drawer) Run(ctx context.Context, wg *sync.WaitGroup) {
	wg.Add(1)

	go d.refreshLoop(ctx, wg)
}

func (d *Drawer) refreshLoop(ctx context.Context, wg *sync.WaitGroup) {
	defer wg.Done()
	for {
		select {
		case <-ctx.Done():
			close(d.mapChannnel)
			close(d.statsChannnel)
			close(d.messageChannnel)
			return
		case GM := <-d.mapChannnel:
			d.printMap(GM)
		case GS := <-d.statsChannnel:
			d.printStats(GS)
		case msg := <-d.messageChannnel:
			d.printMessage(ctx, msg)
		}

	}
}

func (d *Drawer) printMap(GM domain.GameMap) {
	d.winMessage.Erase()
	d.winMessage.Box(goncurses.ACS_VLINE, goncurses.ACS_HLINE)
	for y, a := range GM {
		for x, v := range a {
			d.winMap.MoveAddChar(y+2, x+1, data.Pixels[v/data.ObjectSubTypeMask])
		}
	}
	d.winMap.Refresh()
}

func (d *Drawer) printStats(GS domain.GameStats) {
	d.winStats.Erase()
	d.statsPrintTitle()
	d.winStats.Box(goncurses.ACS_VLINE, goncurses.ACS_HLINE)
	d.winStats.MovePrintf(1, 15, "%d", GS.Level)
	d.winStats.MovePrintf(1, 27, "%d(%d)", GS.Hits, GS.HitsMax)
	d.winStats.MovePrintf(1, 42, "%d", GS.Str)
	d.winStats.MovePrintf(1, 58, "%d", GS.Gold)
	d.winStats.MovePrintf(1, 75, "%d", GS.Armor)
	d.winStats.Refresh()
}

func (d *Drawer) printMessage(ctx context.Context, msg string) {
	d.winStats.Erase()
	d.winStats.Box(goncurses.ACS_VLINE, goncurses.ACS_HLINE)
	d.winMessage.MovePrint(1, 1, msg)
	d.winMessage.Refresh()
	messageStrokes(ctx, d.winMessage)
}

func (d *Drawer) statsPrintTitle() {
	d.winStats.MovePrint(1, 8, "Level:")
	d.winStats.MovePrint(1, 21, "Hits:")
	d.winStats.MovePrint(1, 37, "Str:")
	d.winStats.MovePrint(1, 52, "Gold:")
	d.winStats.MovePrint(1, 68, "Armor:")
}
