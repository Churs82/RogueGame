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
	InitColor()

	return stdscr
}

func End() {
	gc.End()
	fmt.Println("Приложение закрыто!")
}



func InitColor() {
	gc.StartColor()
	gc.UseDefaultColors()

	gc.InitColor(100, 0, 1000, 1000)

	gc.InitPair(1, gc.C_WHITE, gc.C_YELLOW)
	gc.InitPair(2, gc.C_RED, -1)
	gc.InitPair(3, gc.C_GREEN, -1)
	gc.InitPair(4, gc.C_CYAN, -1)
}