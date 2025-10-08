package presenter

import (
	"context"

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
			PlayerMove(-1, 0, win)

		case gc.KEY_RIGHT, 'l':
			PlayerMove(1, 0, win)

		case gc.KEY_UP, 'k':
			PlayerMove(0, -1, win)

		case gc.KEY_DOWN, 'j':
			PlayerMove(0, 1, win)

		case gc.KEY_PAGEUP:
			PlayerMove(-1, 1, win)

		case gc.KEY_PAGEDOWN:
			PlayerMove(1, 1, win)

		case gc.KEY_HOME:
			PlayerMove(-1, -1, win)

		case gc.KEY_END:
			PlayerMove(1, -1, win)

		case ' ', '.':
			PlayerMove(0, 0, win)

		case 'q':
			cancel()
		}
	case <-ctx.Done():

		return
	}
}
