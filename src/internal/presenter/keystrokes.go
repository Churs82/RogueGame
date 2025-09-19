package presenter

import (
	"context"
	"unicode"

	gc "github.com/rthornton128/goncurses"
)

func keystrokes(ctx context.Context, win *gc.Window, cancel context.CancelFunc) {
	ch := make(chan gc.Key, 1)
	go func() {
		ch <- win.GetChar()
		close(ch)
	}()

	select {
	case <-ctx.Done():
		return
	case key := <-ch:
		switch key {
		case gc.KEY_LEFT, 'h':
			//win.MovePrint(0, 0, "Main Window LEFT ARROW")
		case gc.KEY_RIGHT, 'l':
			//win.MovePrint(0, 0, "Main Window RIGHT ARROW")
		case gc.KEY_UP, 'k':
			//win.MovePrint(0, 0, "Main Window UP ARROW")
		case gc.KEY_DOWN, 'j':
			//win.MovePrint(0, 0, "Main Window DOWN ARROW")
		default:
			// Если это не специальная клавиша — обрабатываем как символ
			if key >= 0 && key <= 127 { // Это ASCII
				r := unicode.ToLower(rune(key))
				keystrokesLetter(win, cancel, r)
			}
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
