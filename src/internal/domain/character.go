package domain

import "rogue/internal/data"

func newCharacter() *Character {
	return &Character{
		Health:        data.StartHealth,
		MaxHealth:     data.StartHealth,
		Entity:        Entity{eType: data.Player, Location: Coord{0, 0}},
		Dexterity:     data.StartDexterity,
		Strength:      data.StartStrength,
		CurrentWeapon: 0,
	}
}

func (c *Character) Move(dx, dy int) {
	c.Location.X += dx
	c.Location.Y += dy
}
