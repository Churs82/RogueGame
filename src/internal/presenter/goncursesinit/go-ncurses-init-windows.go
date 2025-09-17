package goncursesinit

import (
	"fmt"
	"rogue/internal/data"

	gc "github.com/rthornton128/goncurses"
)

func MainWindowInit(stdscr *gc.Window) (*gc.Window, error) {
	height, widht := stdscr.MaxYX()
	if height < data.MainWindowHeight || widht < data.MainWindowWidth {
		return nil, fmt.Errorf("ошибка в размерах экрана. Увеличьте размер консоли c %dx%d на %dx%d", height, widht, data.MainWindowHeight, data.MainWindowWidth)
	}


	win, err := gc.NewWindow(
		data.MainWindowHeight,
		data.MainWindowWidth,
		(height - data.MainWindowHeight) / 2,
		(widht - data.MainWindowWidth) / 2,
	)

	if err != nil {
		fmt.Println("Ошибочка в mainWindow:", err)
		return nil, err
	}

	win.Box(gc.ACS_VLINE, gc.ACS_HLINE)

	return win, nil
}
