package goncursesinit

import (
	"fmt"
	"rogue/internal/data"

	gc "github.com/rthornton128/goncurses"
)

func MainWindowInit(stdscr *gc.Window) (*gc.Window, error) {
	height, widht := stdscr.MaxYX()
	if height < data.MainWindowHeight || widht < data.MainWindowWidth {
		gc.ResizeTerm(data.MainWindowHeight, data.MainWindowWidth)
		height, widht = stdscr.MaxYX()
		//return nil, fmt.Errorf("ошибка в размерах экрана. Увеличьте размер консоли c %dx%d на %dx%d", height, widht, data.MainWindowHeight, data.MainWindowWidth)
	}

	win, err := gc.NewWindow(
		data.MainWindowHeight,
		data.MainWindowWidth,
		(height - data.MainWindowHeight) / 2,
		(widht - data.MainWindowWidth) / 2,
	)

	if err != nil {
		return nil, fmt.Errorf("ошибочка в mainWindow: %s", err)
	}

	win.Box(gc.ACS_VLINE, gc.ACS_HLINE)

	win.Keypad(true)

	return win, nil
}

func StatsWindowInit(stdscr *gc.Window) (*gc.Window, error) {
	heightScr, widhtScr := stdscr.MaxYX()

	if heightScr < data.MainWindowHeight + 4 || widhtScr < data.MainWindowWidth {
		gc.ResizeTerm(data.MainWindowHeight + 4, data.MainWindowWidth)
		heightScr, widhtScr = stdscr.MaxYX()
		//return nil, fmt.Errorf("ошибка в размерах экрана. Увеличьте размер консоли c %dx%d на %dx%d", height, widht, data.MainWindowHeight, data.MainWindowWidth)
	}

	win, err := gc.NewWindow(
		3,
		data.MainWindowWidth,
		(heightScr - data.MainWindowHeight) / 2 + data.MainWindowHeight,
		(widhtScr - data.MainWindowWidth) / 2,
	)

	if err != nil {
		return nil, fmt.Errorf("ошибочка в mainWindow: %s", err)
	}

	statsPrintTitle(win)

	win.Box(gc.ACS_VLINE, gc.ACS_HLINE)

	return win, nil
}

func statsPrintTitle(win *gc.Window) {
	win.MovePrint(1, 8, "Level:")
	win.MovePrint(1, 21, "Hits:")
	win.MovePrint(1, 37, "Str:")
	win.MovePrint(1, 52, "Gold:")
	win.MovePrint(1, 68, "Armor:")
	win.MovePrint(1, 83, "Exp:")
}