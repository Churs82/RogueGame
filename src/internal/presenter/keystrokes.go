package presenter

import (
	"context"

	gc "github.com/rthornton128/goncurses"
)

func messageStrokes(ctx context.Context, win *gc.Window) {
	c := make(chan gc.Key)
	defer close(c)
	for {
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
			case ' ', 'q':
				return
			}
		case <-ctx.Done():
			return
		}
	}

}

func moveStrokes(ctx context.Context, drawer *Drawer, cancel context.CancelFunc) {
	c := make(chan gc.Key)
	defer close(c)
	go func() {
		select {
		case <-ctx.Done():
			return
		case c <- drawer.winMessage.GetChar():
		}

	}()

	select {
	case key := <-c:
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
		
		case 'i', 'I':
			openInventory(drawer.winMap)

		case 'q':
			cancel()
		}
	case <-ctx.Done():

		return
	}
}
