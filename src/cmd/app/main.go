package main

import (
	"fmt"
	goncursesinit "rogue/internal/presentation/goncursesinit"
	gc "github.com/rthornton128/goncurses"
	"rogue/internal/domain"
	"rogue/internal/data"
)

func main() {
	stdscr := goncursesinit.Init()
	defer goncursesinit.End()
	y,x := 0,0
	height, widht := stdscr.MaxYX()
	if height > goncursesinit.MainWindowHeight {
		y = (height - goncursesinit.MainWindowHeight) / 2
	}
	if widht > goncursesinit.MainWindowWidth {
		x = (widht - goncursesinit.MainWindowWidth) / 2
	}

	win, err := gc.NewWindow(
		goncursesinit.MainWindowHeight,
		goncursesinit.MainWindowWidth,
		y,
		x,
	)
	if err != nil {
		fmt.Println("Ошибочка в main:", err)

	}

	win.Box(gc.ACS_VLINE, gc.ACS_HLINE)

	win.Print(height, widht)

	domain.Init()
	player:=data.GS.Player
	win.Print(player.Strength, player.Dexterity, player.Health, player.Location.X, player.Location.Y)
	win.Refresh()

	stdscr.Print(height, widht)
	stdscr.GetChar()
	
}
