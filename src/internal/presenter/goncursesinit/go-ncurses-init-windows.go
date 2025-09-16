package goncursesinit

import (
	"fmt"
	"rogue/internal/data"

	gc "github.com/rthornton128/goncurses"
)

func MainWindowInit(stdscr *gc.Window) (*gc.Window, error) {
	y, x := 0, 0
	height, widht := stdscr.MaxYX()
	if height > data.MainWindowHeight {
		y = (height - data.MainWindowHeight) / 2
	}
	if widht > data.MainWindowWidth {
		x = (widht - data.MainWindowWidth) / 2
	}

	win, err := gc.NewWindow(
		height,
		widht,
		y,
		x,
	)
	if err != nil {
		fmt.Println("Ошибочка в mainWindow:", err)
		return nil, err
	}

	win.Box(gc.ACS_VLINE, gc.ACS_HLINE)

	return win, nil

}
