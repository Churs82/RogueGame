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
	gc.InitPair(1, gc.C_WHITE, gc.C_YELLOW)
}