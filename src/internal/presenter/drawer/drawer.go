package drawer

import (
	"errors"
	"rogue/internal/data"
	"rogue/internal/domain"
	"rogue/internal/presenter/keystrokes"
	"sync"

	"strings"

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

type IItem interface {
	GetName() string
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

func (d *Drawer) GetExitChannel() chan struct{} {
	return d.exitChannel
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
		d.messageChannnel <- msg
	}
}

func (d *Drawer) WaitForSpace() {
	d.DrawMessage("")
	mymsg := " Press Space to continue..."
	d.locker.Lock()
	cursorY, cursorX := d.winMessage.CursorYX()
	d.winMessage.Print(mymsg)
	d.winMessage.Refresh()
	d.locker.Unlock()
	for {
		select {
		case <-d.GetExitChannel():
			return
		default:
			key := <-d.GetKeysChannel()
			if keystrokes.MessageStrokes(key, d.Close) {
				d.locker.Lock()
				d.winMessage.Move(cursorY, cursorX)
				d.winMessage.Print(strings.Repeat(" ", len(mymsg)))
				d.winMessage.Refresh()
				d.locker.Unlock()
				return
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
			d.printMap(GM)
		case GS := <-d.statsChannnel:
			d.printStats(GS)
		case msg := <-d.messageChannnel:
			d.printMessage(msg)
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
		case <-d.exitChannel:
			return
		case d.keysChannel <- key:

		default:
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
	d.locker.Lock()
	defer d.locker.Unlock()
	d.winMap.Erase()
	d.winMap.Border(goncurses.ACS_VLINE, goncurses.ACS_VLINE, goncurses.ACS_HLINE, goncurses.ACS_HLINE, goncurses.ACS_LTEE, goncurses.ACS_RTEE, goncurses.ACS_LTEE, goncurses.ACS_RTEE)
	var indexChar int
	d.winMap.AttrOn(goncurses.A_BOLD)
	for y, a := range GM {
		for x, v := range a {
			indexChar = v / data.ObjectSubTypeMask
			if data.Pixels[indexChar] != 0 {
				if c, ok := data.PixelsColors[indexChar]; ok {
					d.winMap.AttrOn(goncurses.ColorPair(c) + goncurses.A_BOLD)
				}
				d.winMap.MoveAddChar(y+2, x+1, data.Pixels[indexChar])
				if c, ok := data.PixelsColors[indexChar]; ok {
					d.winMap.AttrOff(goncurses.ColorPair(c) + goncurses.A_BOLD)
				}
			}
		}
	}
	d.winMap.AttrOff(goncurses.A_BOLD)
	d.winMap.Refresh()
}

func (d *Drawer) printStats(GS domain.GameStats) {
	d.locker.Lock()
	defer d.locker.Unlock()
	d.winStats.Erase()
	d.statsPrintTitle()
	d.winStats.Border(goncurses.ACS_VLINE, goncurses.ACS_VLINE, goncurses.ACS_HLINE, goncurses.ACS_HLINE, goncurses.ACS_LTEE, goncurses.ACS_RTEE, goncurses.ACS_LLCORNER, goncurses.ACS_LRCORNER)
	d.winStats.MovePrintf(1, 8, "%d", GS.Level)
	d.winStats.MovePrintf(1, 18, "%d(%d)", GS.Hits, GS.HitsMax)
	d.winStats.MovePrintf(1, 32, "%d + %d", GS.Str, GS.WpnStr)
	d.winStats.MovePrintf(1, 46, "%d", GS.Dex)
	d.winStats.MovePrintf(1, 56, "%d", GS.Gold)
	d.winStats.Refresh()
}

func (d *Drawer) printMessage(msg string) {
	if msg == "" {
		return
	}
	d.locker.Lock()
	defer d.locker.Unlock()
	d.winMessage.Erase()
	d.winMessage.Border(goncurses.ACS_VLINE, goncurses.ACS_VLINE, goncurses.ACS_HLINE, goncurses.ACS_HLINE, goncurses.ACS_ULCORNER, goncurses.ACS_URCORNER, goncurses.ACS_LTEE, goncurses.ACS_RTEE)
	d.winMessage.MovePrint(1, 1, msg)

	d.winMessage.Refresh()
}

func (d *Drawer) statsPrintTitle() {
	d.winStats.MovePrint(1, 1, "Level:")
	d.winStats.MovePrint(1, 11, "Hits:")
	d.winStats.MovePrint(1, 27, "Str:")
	d.winStats.MovePrint(1, 41, "Dex:")
	d.winStats.MovePrint(1, 50, "Gold: ")

}

// ИНВЕНТАРЬ

func (d *Drawer) printWrappedText(x, y int, text string, width int) {
	words := strings.Fields(text)

	var numLetter int
	var strNum int
	var numWord int
	for _, word := range words {
		d.winMap.MovePrint(y+strNum, x+numLetter, word)

		numLetter += len([]rune(word)) + 1
		numWord++

		if numWord >= width-1 {
			numLetter = 0
			numWord = 0
			strNum++
		}
	}

	for id := range 17 {
		d.winMap.MovePrint(id+3, 51, "|")
	}
}

func (d *Drawer) PrintInventory(store []domain.Item, selected int) {
	d.locker.Lock()
	defer d.locker.Unlock()
	win := d.winMap

	win.Border(goncurses.ACS_VLINE, goncurses.ACS_VLINE, goncurses.ACS_HLINE, goncurses.ACS_HLINE, goncurses.ACS_LTEE, goncurses.ACS_RTEE, goncurses.ACS_LTEE, goncurses.ACS_RTEE)

	if len(store) == 0 {
		win.MovePrint(11, 50, "empty")
	}

	for id, item := range store {
		if id == selected {
			d.printWrappedText(53, 6, item.Description, 5)

			win.AttrOn(goncurses.ColorPair(3))

			if item.HealthBonus != 0 {
				win.MovePrint(3, 53, "Health Bonus: ", item.HealthBonus)
			}
			if item.MaxHealthBonus != 0 {
				win.MovePrint(3, 53, "Max Health Bonus: ", item.MaxHealthBonus)
			}
			if item.DexterityBonus != 0 {
				win.MovePrint(3, 53, "Dexterity Bonus: ", item.DexterityBonus)
			}
			if item.StrengthBonus != 0 {
				win.MovePrint(3, 53, "Strength Bonus: ", item.StrengthBonus)
			}

			if item.Value != 0 && item.SubType == data.Weapon {
				win.MovePrint(3, 53, "Demage: ", item.Value)
			}

			if item.TimeAction != 0 {
				win.MovePrint(4, 53, "Time of action: ", item.TimeAction, " step")
			}
			win.AttrOn(goncurses.ColorPair(6))
		}

		win.MovePrint((id*2)+3, 10, item.GetName())
		if id == selected {
			win.AttrOff(goncurses.ColorPair(6))
		}

	}
	win.AttrOn(goncurses.ColorPair(5))
	win.MovePrint(22, 40, "Use - (U)   Drop - (B)")
	win.AttrOff(goncurses.ColorPair(5))

	win.MovePrint(data.MainWindowHeight-2, 49, len(store), " / 9")
	win.Refresh()
}

func (d *Drawer) reflectTitleGroupInventory(store *domain.Backpack, indexGroup int) *[]domain.Item {
	d.locker.Lock()
	defer d.locker.Unlock()

	var arr *[]domain.Item

	for i := 0; i < 4; i++ {
		if i == indexGroup {
			d.winMap.AttrOn(goncurses.ColorPair(6))
		}

		d.winMap.MovePrint(1, 30+(i*12), data.NameTitleInventory[i])

		if i == indexGroup {
			d.winMap.AttrOff(goncurses.ColorPair(6))
		}
	}

	switch indexGroup {
	case 0:
		arr = &store.Foods
	case 1:
		arr = &store.Potions
	case 2:
		arr = &store.Scripts
	case 3:
		arr = &store.Weapons
	}

	return arr
}

func (d *Drawer) printDropOk(ok bool) {
	// d.locker.Lock()
	// defer d.locker.Unlock()

	if ok {
		d.printMessage("Successfully threw the item")
	} else {
		d.printMessage("I can't throw away the item, there's not enough space")
	}
}

func (d *Drawer) NavigateInventory(store *domain.Backpack) {
	index := 0
	groupIndex := 0
	exit := false

	for !exit {
		d.winMap.Clear()

		group := d.reflectTitleGroupInventory(store, groupIndex)

		d.PrintInventory(*group, index)

		select {
		case <-d.GetExitChannel():
			return
		default:
			switch <-d.GetKeysChannel() {
			case goncurses.KEY_DOWN:
				index++
				if index >= len(*group) {
					index = 0
				}
			case goncurses.KEY_UP:
				index--
				if index < 0 {
					index = len(*group) - 1
				}

			case goncurses.KEY_LEFT:
				groupIndex--
				if groupIndex < 0 {
					groupIndex = 3
				}
				index = 0
			case goncurses.KEY_RIGHT:
				groupIndex++
				if groupIndex >= 4 {
					groupIndex = 0
				}
				index = 0

			case 'b', 'B':
				if len(*group) > index {
					d.printDropOk((*group)[index].DropFromBP(index))
				}

			case 'u', 'U':
				if len(*group) > index {
					(*group)[index].UseFromBP(index)
				}
			case ' ':
				exit = true
			}
		}

	}
	d.DrawMessage("")
}

func (d *Drawer) WelcomeScreen(haveSave bool) (name string, err error) {
	win := d.winMap
	d.locker.Lock()
	defer d.locker.Unlock()
	win.Erase()
	win.Border(goncurses.ACS_VLINE, goncurses.ACS_VLINE, goncurses.ACS_HLINE, goncurses.ACS_HLINE, goncurses.ACS_LTEE, goncurses.ACS_RTEE, goncurses.ACS_LTEE, goncurses.ACS_RTEE)

	win.MovePrintln(1, 2, "-- What's your name, hero?")
	win.MovePrint(3, 2, "-->")
	if haveSave {
		Y, X := win.CursorYX()
		win.MovePrint(10, 2, "* Press enter to load saved game")
		win.Move(Y, X)
	}
	win.Refresh()

	goncurses.CBreak(false)
	goncurses.Echo(true)

	name, err = win.GetString(32)
	if !haveSave && name == "" {
		err = errors.New("Name can't be empty")
	}
	goncurses.CBreak(true)
	goncurses.Echo(false)

	return

}
