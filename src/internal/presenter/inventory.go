package presenter

import (
	// "rogue/internal/data"
	"rogue/internal/domain"

	gc "github.com/rthornton128/goncurses"
)

type itemItem struct {
	title string
}

func (i *itemItem) Drop() {
	// выбросили предмет
}

func (i *itemItem) GetTitle() string {
	return i.title
}

var store = []itemItem{
	{title: "Sword"},
	{title: "Potion"},
	{title: "Apple"},
	{title: "Potion"},
	{title: "Tomato"},
	{title: "Sword"},
	{title: "Potion"},
	{title: "Apple"},
	{title: "Potion"},
	{title: "Tomato"},
}

func openInventory(drawer *Drawer) {
	var index int = 0
	var exit bool = false
	drawer.locker.Lock()
	win := drawer.winMap
	win.Clear()
	win.MovePrint(1, 45, "Player's backpack")
	drawer.locker.Unlock()

	for !exit {
		drawer.locker.Lock()
		for id, item := range store {

			if id == index {
				win.AttrOn(gc.ColorPair(1))
			}

			win.MovePrint((id*2)+3, 10, item.GetTitle())

			if id == index {
				win.AttrOff(gc.ColorPair(1))
			}

		}
		win.MovePrintf(20, 60, "%d", index)
		win.Refresh()
		drawer.locker.Unlock()

		switch <-drawer.GetKeysChannel() {
		case gc.KEY_DOWN:
			index++
			if index >= len(store) {
				index = 0
			}
		case gc.KEY_UP:
			index--
			if index < 0 {
				index = len(store) - 1
			}

		case 32:
			exit = true
		}

	}
	domain.RefreshMap()
}

// func drawText(win *gc.Window, x, y int, title string) {

// }
