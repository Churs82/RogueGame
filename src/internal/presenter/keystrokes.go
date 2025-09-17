package presenter

import (
	"context"
	"unicode"
	gc "github.com/rthornton128/goncurses"
)


func keystrokes(ctx context.Context,win *gc.Window, cancel context.CancelFunc) {
	// pressedKey := unicode.ToLower(rune(win.GetChar()))
	ch := make(chan gc.Key)
	go func() {
		ch <- win.GetChar()
		close(ch)
	}()
	
	select {
		case <-ctx.Done():
			return
		case pressedKeyGC := <-ch:
			if pressedKeyGC == gc.KEY_LEFT || pressedKeyGC == gc.KEY_RIGHT || pressedKeyGC == gc.KEY_UP || pressedKeyGC == gc.KEY_DOWN {
				win.MovePrint(0,0,"Main Window ", gc.KeyString(pressedKeyGC))
			} else {
				pressedKey := unicode.ToLower(rune(pressedKeyGC))
				keystrokesLetter(win, cancel, pressedKey)
			}
	}
}

func keystrokesLetter(win *gc.Window, cancel context.CancelFunc, pressedKey rune) {
	switch pressedKey {
		case 'q', gc.KEY_LEFT:
			win.MovePrint(0,0,"Main Window CLOSING ", pressedKey)	
			End()
			defer cancel()
		//     return ActionMove{-1, 0}
		// case 'j', gc.KEY_DOWN:
		//     return ActionMove{0, 1}
		// case 'k', gc.KEY_UP:
		//     return ActionMove{0, -1}
		// case 'l', gc.KEY_RIGHT:
		//     return ActionMove{1, 0}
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
				
		default:
				win.MovePrint(0,0,"Main Window Даааа, такие дела ", gc.KeyString(gc.Key(pressedKey)))
				win.Refresh()

				// continue
		}
}