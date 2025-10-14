package domain

import (
	"rogue/internal/data"
)

type Character struct {
	Entity
	Health        uint
	MaxHealth     uint
	Dexterity     uint
	Strength      uint
	CurrentWeapon Weapon
	Gold          uint
	Armor         uint
}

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
func (c *Character) GetLevel() uint {
	return gs.Level.index
}

func (c *Character) Move(dx, dy int) bool {
	if dx == 0 && dy == 0 {
		return true
	}
	newX := c.Location.X + dx
	newY := c.Location.Y + dy
	gm := gs.lastMap

	if coor, ok := commonMoveSpecificPlace(newX, newY); ok && (gm[newY][c.Location.X]/data.InteractionMask != data.Construction && gm[c.Location.Y][newX]/data.InteractionMask != data.Construction) {
		c.Location = coor
		return true
	} else {
		//TODO тут еще надо принять решение об атаке
		return false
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
