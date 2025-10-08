package presenter

import (
	"rogue/internal/domain"

	"github.com/rthornton128/goncurses"
)

func PlayerMove(x, y int, win *goncurses.Window) {
	mchan := make(chan string)
	go domain.PlayerMove(x, y, mchan)
	showMessages(mchan, win)
}
