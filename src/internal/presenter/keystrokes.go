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
		select {
		case <-ctx.Done():
			return
		case c <- win.GetChar():
		}

	}()

	select {
	case key := <-c:
		switch key {
		case gc.KEY_LEFT, 'h':
			domain.PlayerMove(-1, 0)

		case gc.KEY_RIGHT, 'l':
			domain.PlayerMove(1, 0)

		case gc.KEY_UP, 'k':
			domain.PlayerMove(0, -1)

		case gc.KEY_DOWN, 'j':
			domain.PlayerMove(0, 1)

		case ' ', '.':
			domain.PlayerMove(0, 0)

		case 'q':
			cancel()
		}
	case <-ctx.Done():
		return
	}
}
