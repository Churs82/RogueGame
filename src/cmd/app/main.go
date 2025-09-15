package main

import (
	"fmt"
	goncursesinit "rogue/internal/presentation/goncursesinit"
	gc "github.com/rthornton128/goncurses"
)

func main() {
	stdscr := goncursesinit.Init()
	defer goncursesinit.End()
	height, widht := stdscr.MaxYX()
	win, err := gc.NewWindow(
		goncursesinit.MainWindowHeight,
		goncursesinit.MainWindowWidth,
		(height - goncursesinit.MainWindowHeight) / 2,
		(widht - goncursesinit.MainWindowWidth) / 2,
	)
	if err != nil {
		fmt.Println("Ошибочка")
	}

	win.Box(gc.ACS_VLINE, gc.ACS_HLINE)

	win.Print(height, widht)
	win.Refresh()


	stdscr.Print(height, widht)
	stdscr.GetChar()
}
