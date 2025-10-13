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

	gc.CBreak(true)
	gc.Echo(false)
	gc.Cursor(0)
	stdscr.Keypad(true)
	stdscr.Timeout(100)
	return stdscr
}

func End() {
	gc.End()
	fmt.Println("Приложение закрыто!")
}
