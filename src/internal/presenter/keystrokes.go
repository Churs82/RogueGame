package presenter

import (
	"context"

	gc "github.com/rthornton128/goncurses"
)

func messageStrokes(key gc.Key, cancel context.CancelFunc) bool {
	switch key {
	case ' ':
		return true
	case 'q':
		cancel()
	}
	return false

}

func moveStrokes(key gc.Key, cancel context.CancelFunc, drawer *Drawer) bool {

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

	case '.':
		PlayerMove(0, 0)

	case 'i', 'I':
		openInventory(drawer.winMap)

	case 'q':
		cancel()
		return false
	}
	return true
}
