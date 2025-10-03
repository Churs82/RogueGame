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
		(height-data.MainWindowHeight)/2,
		(widht-data.MainWindowWidth)/2,
	)

	if err != nil {

		return nil, fmt.Errorf("Ошибочка в mainWindow: %s", err)
	}

	win.Box(gc.ACS_VLINE, gc.ACS_HLINE)
	win.Box(gc.ACS_VLINE, gc.ACS_HLINE)
	win.Keypad(true)
	//win.Timeout(0)

	return win, nil
}
