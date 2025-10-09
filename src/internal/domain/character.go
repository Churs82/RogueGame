package domain

import (
	"rogue/internal/data"
)

func newCharacter() *Character {
	return &Character{
		Health:        data.StartHealth,
		MaxHealth:     data.StartHealth,
		Entity:        Entity{eType: data.Player, Location: Coord{0, 0}},
		Dexterity:     data.StartDexterity,
		Strength:      data.StartStrength,
		CurrentWeapon: Weapon{},
	}
}

func (c *Character) Move(dx, dy int) {
	newX := c.Location.X + dx
	newY := c.Location.Y + dy

	if coor, ok := commonMoveSpecificPlace(newX, newY); ok {
		c.Location = coor
	}
}

func (c *Character) GetLocation() Coord {
	return c.Location
}

func (c *Character) GetHealth() uint {
	return c.Health
}

func (c *Character) GetMaxHealth() uint {
	return c.MaxHealth
}

func (c *Character) GetDexterity() uint {
	return c.Dexterity
}

func (c *Character) GetStrength() uint {
	return c.Strength + c.CurrentWeapon.Value
}
