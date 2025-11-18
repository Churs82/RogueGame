package domain

type IItem interface {
	GetName() string
}

func OpenInventory() {
	gs.drawer.DrawMessage("Player's backpack. Press Space to return.")

	gs.drawer.NavigateInventory(&gs.Player.Backpack)
	RefreshMap()
	gs.drawer.DrawMessage(" ")
}
