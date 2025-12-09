package drawer

import (
	"errors"
	"fmt"
	"rogue/internal/data"
	"rogue/internal/datalayer"
	"rogue/internal/domain"
	"rogue/internal/presenter/keystrokes"
	"strings"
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

type IItem interface {
	GetName() string
}

func NewDrawer(winMap *goncurses.Window, winStats *goncurses.Window, winMessage *goncurses.Window) *Drawer {
	return &Drawer{make(chan struct{}), make(chan domain.GameMap),
		make(chan domain.GameStats), make(chan string), make(chan goncurses.Key), winMap, winStats, winMessage, sync.Mutex{}}
}

func (d *Drawer) Close() {
	select {
	case <-d.exitChannel:
		return
	default:
		close(d.exitChannel)
	}
	domain.WriteSave()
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
	mapBorder(d.winMap)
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
	statsBorder(d.winStats)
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
	messageBorder(d.winMessage)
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

	mapBorder(d.winMap)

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

	var arr *[]domain.Item
	d.locker.Lock()
	d.winMap.Clear()
	for i := 0; i < 4; i++ {
		if i == indexGroup {
			d.winMap.AttrOn(goncurses.ColorPair(6))
		}

		d.winMap.MovePrint(1, 30+(i*12), data.NameTitleInventory[i])

		if i == indexGroup {
			d.winMap.AttrOff(goncurses.ColorPair(6))
		}
	}
	d.locker.Unlock()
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
	if ok {
		d.DrawMessage("Successfully threw the item")
	} else {
		d.DrawMessage("I can't throw away the item, there's not enough space")
	}
}

func (d *Drawer) NavigateInventory(store *domain.Backpack) {
	index := 0
	groupIndex := 0
	exit := false

	for !exit {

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
	d.DrawMessage(" ")
}

func (d *Drawer) WelcomeScreen(haveSave bool) (name string, err error) {
	win := d.winMap
	d.locker.Lock()

	win.Erase()
	mapBorder(win)
	statsBorder(d.winStats)
	d.winStats.Refresh()
	d.locker.Unlock()
	d.printMessage("Welcome to the Dungeon! What`s your name, hero?")
	d.locker.Lock()
	defer d.locker.Unlock()
	win.MovePrint(2, 2, ">")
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
		err = errors.New("name can't be empty")
	}
	goncurses.CBreak(true)
	goncurses.Echo(false)

	return

}

func (d *Drawer) DrawLeaderboard() {
	lbm := &datalayer.LeaderboardManagerImpl{}
	lbm.AddPlayerToLeaderboard(domain.GetPlayer())
	lb := lbm.GetLeaderboard()

	d.locker.Lock()
	defer d.locker.Unlock()
	win := d.winMap
	win.Erase()
	mapBorder(win)

	win.MovePrintln(1, 2, "-- Leaderboard")

	// Print column headers
	win.MovePrint(3, 2, "Place")
	win.MovePrint(3, 10, "Name")
	win.MovePrint(3, 20, "Gold")
	win.MovePrint(3, 28, "Level")
	win.MovePrint(3, 36, "Enemies")
	win.MovePrint(3, 46, "Food")
	win.MovePrint(3, 54, "Elixirs")
	win.MovePrint(3, 62, "Spells")
	win.MovePrint(3, 70, "HitsG")
	win.MovePrint(3, 78, "HitsM")
	win.MovePrint(3, 86, "Cells")

	// Print separator line
	for i := 2; i < 95; i++ {
		win.MoveAddChar(4, i, '-')
	}

	for index, entry := range lb.GetTopEntries() {
		if index >= 15 { // Limit to 15 entries to fit screen
			break
		}
		row := index + 5 // Start after headers and separator
		win.MovePrint(row, 2, fmt.Sprintf("%d", index+1))
		win.MovePrint(row, 10, fmt.Sprintf("%-8s", entry.PlayerName))
		win.MovePrint(row, 20, fmt.Sprintf("%-6d", entry.GoldCollected))
		win.MovePrint(row, 28, fmt.Sprintf("%-4d", entry.DungeonLevel))
		win.MovePrint(row, 36, fmt.Sprintf("%-6d", entry.EnemiesDefeated))
		win.MovePrint(row, 46, fmt.Sprintf("%-4d", entry.FoodEaten))
		win.MovePrint(row, 54, fmt.Sprintf("%-6d", entry.ElixirsDrunk))
		win.MovePrint(row, 62, fmt.Sprintf("%-6d", entry.SpellsRead))
		win.MovePrint(row, 70, fmt.Sprintf("%-4d", entry.HitsGiven))
		win.MovePrint(row, 78, fmt.Sprintf("%-4d", entry.HitsMissed))
		win.MovePrint(row, 86, fmt.Sprintf("%-6d", entry.VisitedCells))
	}

	win.Refresh()
}
