package keystrokes

import (
	"os"
	"rogue/internal/domain"

	gc "github.com/rthornton128/goncurses"
)

func MessageStrokes(key gc.Key, cancel func()) bool {
	switch key {
	case ' ':
		return true
	case 'q':
		cancel()
	}
	return false

}

func MoveStrokes(key gc.Key, cancel func()) bool {

	switch key {
	case gc.KEY_LEFT, 'a', '4':
		domain.PlayerMove(-1, 0)

	case gc.KEY_RIGHT, 'd', '6':
		domain.PlayerMove(1, 0)

	case gc.KEY_UP, 'w', '8':
		domain.PlayerMove(0, -1)

	case gc.KEY_DOWN, 's', '2':
		domain.PlayerMove(0, 1)

	case gc.KEY_PAGEUP, '9':
		domain.PlayerMove(1, -1)

	case gc.KEY_PAGEDOWN, '3':
		domain.PlayerMove(1, 1)

	case gc.KEY_HOME, '7':
		domain.PlayerMove(-1, -1)

	case gc.KEY_END, '1':
		domain.PlayerMove(-1, 1)

	case '.', '5':
		domain.PlayerMove(0, 0)

	case 'i', 'I':
		domain.OpenInventory()

	case 'q':
		cancel()
		gs := domain.GetGameSession()
		os.WriteFile("saveGame.json", gs.DataForSave, 0644)
		return false
	}
	return true
}
