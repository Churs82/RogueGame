package presenter

import (
	"context"
	"unicode"
	"rogue/internal/domain"
	gc "github.com/rthornton128/goncurses"
)

func keystrokes(ctx context.Context, win *gc.Window, cancel context.CancelFunc) bool {
	for {
		select {
		case <-ctx.Done():
			return true // контекст отменён — выходим
		default:
			key := win.GetChar()

			// Если нет ввода (Timeout(0))
			if int(key) == -1 {
				return false
			}

			player := domain.GetPlayer()

			switch key {
			case gc.KEY_LEFT:
				player.Move(-1, 0)
				return false
			case gc.KEY_RIGHT:
				player.Move(1, 0)
				return false
			case gc.KEY_UP:
				player.Move(0, -1)
				return false
			case gc.KEY_DOWN:
				player.Move(0, 1)
				return false
			case 'h':
				player.Move(-1, 0)
				return false
			case 'j':
				player.Move(0, 1)
				return false
			case 'k':
				player.Move(0, -1)
				return false
			case 'l':
				player.Move(1, 0)
				return false
			case 'q':
				cancel()
				return true
			default:
				if key >= 0 && key <= 127 {
					r := unicode.ToLower(rune(key))
					keystrokesLetter(win, cancel, r)
				}
			}
			return false
		}
	}
}

func keystrokesLetter(win *gc.Window, cancel context.CancelFunc, pressedKey rune) {
	switch pressedKey {
	
	// case 'y':
	//     return ActionMove{-1, -1}
	// case 'u':
	//     return ActionMove{1, -1}
	// case 'b':
	//     return ActionMove{-1, 1}
	// case 'n':
	//     return ActionMove{1, 1}

	// case '>':
	//     return ActionDescend
	// case '<':
	//     return ActionAscend
	// case ',':
	//     return ActionPickup
	// case 'i':
	//     return ActionInventory
	// case 'd':
	//     return ActionDrop
	// case 'e':
	//     return ActionUse
	// case 'w':
	//     return ActionWield
	// case 'r':
	//     return ActionRead
	// case 'q':
	//     return ActionQuaff

	// case '?':
	//     g.showHelp()
	//     continue
	// case 'S':
	//     g.saveGame()
	//     continue
	// case 'Q':
	//     if g.confirmQuit() {
	//         return ActionQuit
	//     }
	//     continue
	case 'q':
		cancel()
	default:
		win.Refresh()

		// continue
	}
}
