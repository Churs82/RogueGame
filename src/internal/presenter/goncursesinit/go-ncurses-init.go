package goncursesinit

import (
	"fmt"

	gc "github.com/rthornton128/goncurses"
)

func Init() *gc.Window {
	stdscr, err := gc.Init()
	if err != nil {
		fmt.Println("Ошибочка:", err)
	}

	gc.Raw(true)
	gc.Echo(false)
	gc.Cursor(0)
	stdscr.Keypad(true)
	stdscr.Clear()
	stdscr.Refresh()
	stdscr.Timeout(-1)

	return stdscr
}

func End() {
	gc.End()
	fmt.Println("Приложение закрыто!")
}
