package presenter

import (
	"rogue/internal/data"
	"rogue/internal/domain"
	"rogue/internal/presenter/goncursesinit"

	goncurses "github.com/rthornton128/goncurses"
)

func Init() {
	stdscr := goncursesinit.Init()
	defer goncursesinit.End()

	win, _ := goncursesinit.MainWindowInit(stdscr)

	win.Print("Main Window")
	win.Refresh()

	domain.Init()

	stdscr.GetChar()

}

func End() {
	goncursesinit.End()
}

func RefreshLoop(win *goncurses.Window) {
	for {
		GM := <-domain.GetMapChannel()
		PrintMap(GM, win)
	}
}

func PrintMap(GM domain.GameMap, win *goncurses.Window) {
	for i := 0; i < data.GameHight; i++ {
		for j := 0; j < data.GameWidth; j++ {
			win.Print(i, j, GM[i][j])
		}
	}
}
