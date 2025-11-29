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
	case gc.KEY_LEFT, 'a', 'A', '4':
		domain.PlayerMove(-1, 0)

	case gc.KEY_RIGHT, 'd', 'D', '6':
		domain.PlayerMove(1, 0)

	case gc.KEY_UP, 'w', 'W', '8':
		domain.PlayerMove(0, -1)

	case gc.KEY_DOWN, 's', 'S', '2':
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

	case 'l', 'L':
		domain.ShowLeaderBoard()

	case 'q':
		cancel()
		gs := domain.GetGameSession()
		os.WriteFile("saveGame.json", gs.DataForSave, 0644)
		return false
	}
	return true
}
