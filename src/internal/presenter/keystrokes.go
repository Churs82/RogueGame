package presenter

import (
	"context"
	"rogue/internal/domain"

	gc "github.com/rthornton128/goncurses"
)

func keystrokes(ctx context.Context, win *gc.Window, cancel context.CancelFunc) {
	key := win.GetChar()
	player := domain.GetPlayer()
	switch key {
	case gc.KEY_LEFT, 'h':
		player.Move(-1, 0)

	case gc.KEY_RIGHT, 'l':
		player.Move(1, 0)

	case gc.KEY_UP, 'k':
		player.Move(0, -1)

	case gc.KEY_DOWN, 'j':
		player.Move(0, 1)

	case 'q':
		cancel()
	}
	domain.RefreshMap()
}
