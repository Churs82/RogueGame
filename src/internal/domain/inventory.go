package domain

// "rogue/internal/data"

type IItem interface {
	GetName() string
}

func OpenInventory() {
	gs.drawer.DrawMessage("Player's backpack. Press Space to return.")
	var store []IItem
	for _, item := range gs.player.Backpack.Items {
		store = append(store, &item)
	}
	gs.drawer.NavigateInventory(store)
	RefreshMap()
}
