package presenter

import (
	"context"
	"rogue/internal/domain"

	gc "github.com/rthornton128/goncurses"
)

func keystrokes(ctx context.Context, win *gc.Window, cancel context.CancelFunc) {
	c := make(chan gc.Key)
	defer close(c)
	go func() {
		c <- win.GetChar()
	}()
	
	player := domain.GetPlayer()
	select {
	case key := <-c:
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

	case <-ctx.Done():
		return
	}
	
	domain.RefreshMap()
}
