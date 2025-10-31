package presenter

import (
	"rogue/internal/data"
	"rogue/internal/domain"
	"sync"

	"github.com/rthornton128/goncurses"
)

type Drawer struct {
	exitChannel     chan struct{}
	mapChannnel     chan domain.GameMap
	statsChannnel   chan domain.GameStats
	messageChannnel chan string
	keysChannel     chan goncurses.Key
	winMap          *goncurses.Window
	winStats        *goncurses.Window
	winMessage      *goncurses.Window
	locker          sync.Mutex
}

func NewDrawer(winMap *goncurses.Window, winStats *goncurses.Window, winMessage *goncurses.Window) *Drawer {
	return &Drawer{make(chan struct{}), make(chan domain.GameMap),
		make(chan domain.GameStats), make(chan string), make(chan goncurses.Key), winMap, winStats, winMessage, sync.Mutex{}}
}

func (d *Drawer) Close() {
	close(d.exitChannel)
	for {
		select {
		case <-d.keysChannel:
		case <-d.mapChannnel:
		case <-d.statsChannnel:
		case <-d.messageChannnel:
		default:
			close(d.mapChannnel)
			close(d.statsChannnel)
			close(d.messageChannnel)
			close(d.keysChannel)
			return
		}
	}
}

func (d *Drawer) GetKeysChannel() chan goncurses.Key {
	return d.keysChannel
}

func (d *Drawer) DrawMap(GM domain.GameMap) {
	select {
	case <-d.exitChannel:
		return
	default:
		d.mapChannnel <- GM
	}

}

func (d *Drawer) DrawStats(GS domain.GameStats) {
	select {
	case <-d.exitChannel:
		return
	default:
		d.statsChannnel <- GS
	}
}

func (d *Drawer) DrawMessage(msg string) {
	select {
	case <-d.exitChannel:
	default:
		d.messageChannnel <- msg + " Press Space to continue..."
		for {
			select {
			case <-d.exitChannel:
				return
			default:
				key := <-d.keysChannel
				if messageStrokes(key, func() {}) {
					d.messageChannnel <- msg
					return
				}
			}
		}
	}
}

func (d *Drawer) Run(wg *sync.WaitGroup) {
	go d.refreshLoop(wg)
	go d.keyListener(wg)
}

func (d *Drawer) refreshLoop(wg *sync.WaitGroup) {
	wg.Add(1)
	defer wg.Done()
	for {
		select {
		case <-d.exitChannel:
			return
		case GM := <-d.mapChannnel:
			d.locker.Lock()
			d.printMap(GM)
			d.locker.Unlock()
		case GS := <-d.statsChannnel:
			d.locker.Lock()
			d.printStats(GS)
			d.locker.Unlock()
		case msg := <-d.messageChannnel:
			d.locker.Lock()
			d.printMessage(msg)
			d.locker.Unlock()
		}
	}
}

func (d *Drawer) keyListener(wg *sync.WaitGroup) {
	wg.Add(1)
	defer wg.Done()

	for {
		var key goncurses.Key = 0
		for key == 0 {
			select {
			case <-d.exitChannel:
				return
			default:
				key = d.getKey()
			}
		}
		select {
		case <-d.keysChannel:
			return
		case <-d.exitChannel:
			return
		case <-d.exitChannel:
			return
		default:
		case d.keysChannel <- key:
		}

	}
}

func (d *Drawer) getKey() goncurses.Key {
	var key goncurses.Key
	d.locker.Lock()
	d.winMessage.Timeout(5)
	key = d.winMessage.GetChar()
	d.locker.Unlock()
	return key
}

func (d *Drawer) printMap(GM domain.GameMap) {
	d.winMap.Erase()
	d.winMap.Box(goncurses.ACS_VLINE, goncurses.ACS_HLINE)
	var indexChar int
	d.winMap.AttrOn(goncurses.A_BOLD)
	for y, a := range GM {
		for x, v := range a {
			indexChar = v/data.ObjectSubTypeMask
			if data.Pixels[indexChar] != 0 {
				if c, ok :=data.PixelsColors[indexChar]; ok {
					d.winMap.AttrOn(goncurses.ColorPair(c))
				}
				d.winMap.MoveAddChar(y+2, x+1, data.Pixels[indexChar])
				if c, ok :=data.PixelsColors[indexChar]; ok {
					d.winMap.AttrOff(goncurses.ColorPair(c))
				}
			}
		}
	}
	d.winMap.AttrOff(goncurses.A_BOLD)
	d.winMap.Refresh()
}

func (d *Drawer) printStats(GS domain.GameStats) {
	d.winStats.Erase()
	d.statsPrintTitle()
	d.winStats.Box(goncurses.ACS_VLINE, goncurses.ACS_HLINE)
	d.winStats.MovePrintf(1, 8, "%d", GS.Level)
	d.winStats.MovePrintf(1, 18, "%d(%d)", GS.Hits, GS.HitsMax)
	d.winStats.MovePrintf(1, 32, "%d", GS.Str)
	d.winStats.MovePrintf(1, 41, "%d", GS.Dex)
	d.winStats.MovePrintf(1, 52, "%d", GS.Armor)
	d.winStats.MovePrintf(1, 61, "%d", GS.Gold)
	d.winStats.Refresh()
}

func (d *Drawer) printMessage(msg string) {
	d.winMessage.Erase()
	d.winMessage.Box(goncurses.ACS_VLINE, goncurses.ACS_HLINE)
	d.winMessage.MovePrint(1, 1, msg)
	d.winMessage.Refresh()
}

func (d *Drawer) statsPrintTitle() {
	d.winStats.MovePrint(1, 1, "Level:")
	d.winStats.MovePrint(1, 11, "Hits:")
	d.winStats.MovePrint(1, 26, "Str:")
	d.winStats.MovePrint(1, 35, "Dex:")
	d.winStats.MovePrint(1, 44, "Armor:")
	d.winStats.MovePrint(1, 54, "Gold:")

}

func (d *Drawer) printInventory(store []ItemS, selected int) {
	d.locker.Lock()
	defer d.locker.Unlock()
	win := d.winMap
	win.Clear()
	for id, item := range store {

		if id == selected {
			win.AttrOn(goncurses.ColorPair(1))
		}

		win.MovePrint((id*2)+3, 10, item.GetName())

		if id == selected {
			win.AttrOff(goncurses.ColorPair(1))
		}
	}
	win.Refresh()

}
