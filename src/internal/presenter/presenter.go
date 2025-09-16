package presenter

import (
	"rogue/internal/domain"
	"rogue/internal/presenter/goncursesinit"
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
