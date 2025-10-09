package presenter

import (
	"context"

	gc "github.com/rthornton128/goncurses"
)

func messageStrokes(key gc.Key, cancel context.CancelFunc) {
	switch key {
	case ' ':
		return
	case 'q':
		cancel()
	}

}

func moveStrokes(key gc.Key, cancel context.CancelFunc) {

	switch key {
	case gc.KEY_LEFT, 'h':
		PlayerMove(-1, 0)

	case gc.KEY_RIGHT, 'l':
		PlayerMove(1, 0)

	case gc.KEY_UP, 'k':
		PlayerMove(0, -1)

	case gc.KEY_DOWN, 'j':
		PlayerMove(0, 1)

	case gc.KEY_PAGEUP:
		PlayerMove(1, -1)

	case gc.KEY_PAGEDOWN:
		PlayerMove(1, 1)

	case gc.KEY_HOME:
		PlayerMove(-1, -1)

	case gc.KEY_END:
		PlayerMove(-1, 1)

	case ' ', '.':
		PlayerMove(0, 0)

	case 'q':
		cancel()
	}
}
