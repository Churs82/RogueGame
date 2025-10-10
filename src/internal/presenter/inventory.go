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

func openInventory(win *gc.Window) {
	win.Clear()
	var index int = 0
	var exit bool = false

	win.MovePrint(1, 45, "Player's backpack")

	for !exit {
		for id, item := range store {
			win.MovePrint((id * 2) + 3, 10, item.GetTitle())
		}

		ch := win.GetChar()
		switch ch {
		case gc.KEY_DOWN:
			index++
			if index >= len(domain.GetGameSession().Level.Items) {
				index = 0
			}
		case gc.KEY_UP:
			index--
			if index < 0 {
				index = len(domain.GetGameSession().Level.Items) - 1
			}
		case 32:
			exit = true
		}
	}

	win.Refresh()
}



// func drawText(win *gc.Window, x, y int, title string) {

// }