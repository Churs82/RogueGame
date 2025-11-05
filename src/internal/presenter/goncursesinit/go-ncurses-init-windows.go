package goncursesinit

import (
	"fmt"
	"rogue/internal/data"

	gc "github.com/rthornton128/goncurses"
)

func MessageWindowInit(stdscr *gc.Window) (*gc.Window, error) {
	height, widht := stdscr.MaxYX()
	win, err := gc.NewWindow(3, data.MainWindowWidth, (height-data.MainWindowHeight)/2,
		(widht-data.MainWindowWidth)/2)
	if err != nil {
		return nil, fmt.Errorf("ошибочка в messageWindow: %s", err)
	}

	win.Keypad(true)
	stdscr.Timeout(100)
	return win, nil
}

func MainWindowInit(stdscr *gc.Window) (*gc.Window, error) {
	height, widht := stdscr.MaxYX()
	if height < data.MainWindowHeight+4 || widht < data.MainWindowWidth {
		gc.ResizeTerm(data.MainWindowHeight+4, data.MainWindowWidth)
		height, widht = stdscr.MaxYX()
		//return nil, fmt.Errorf("ошибка в размерах экрана. Увеличьте размер консоли c %dx%d на %dx%d", height, widht, data.MainWindowHeight, data.MainWindowWidth)
	}

	win, err := gc.NewWindow(
		data.MainWindowHeight,
		data.MainWindowWidth,
		(height-data.MainWindowHeight)/2+2,
		(widht-data.MainWindowWidth)/2,
	)

	if err != nil {
		return nil, fmt.Errorf("ошибочка в mainWindow: %s", err)
	}

	win.Keypad(true)

	return win, nil
}

func StatsWindowInit(stdscr *gc.Window) (*gc.Window, error) {
	heightScr, widhtScr := stdscr.MaxYX()

	win, err := gc.NewWindow(
		3,
		data.MainWindowWidth,
		(heightScr-data.MainWindowHeight)/2+data.MainWindowHeight+1,
		(widhtScr-data.MainWindowWidth)/2,
	)

	if err != nil {
		return nil, fmt.Errorf("ошибочка в mainWindow: %s", err)
	}

	return win, nil
}
