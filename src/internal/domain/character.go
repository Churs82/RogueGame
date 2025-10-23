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
	Sleep         bool
}

func findEnemy(x, y int) *Enemy {
	for _, enemy := range gs.Level.Enemies {
		if enemy.GetPosition().X == x && enemy.GetPosition().Y == y {
			if e, ok := enemy.(*Enemy); ok {
				return e
			}
		}
	}
	return nil
}

func newCharacter() *Character {
	return &Character{
		Health:        data.StartHealth,
		MaxHealth:     data.StartHealth,
		Entity:        Entity{eType: data.Player, Location: Coord{0, 0}},
		Dexterity:     data.StartDexterity,
		Strength:      data.StartStrength,
		CurrentWeapon: Weapon{},
		Sleep:         false,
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

	cellValue := gs.lastMap[newY][newX]

	if cellValue/data.ObjectTypeMask == data.Enemy {
		enemy := findEnemy(newX, newY)
		if enemy != nil {
			c.attack(enemy)
		}
		return true
	} else if coor, ok := commonMoveSpecificPlace(newX, newY); ok && CanMoveDirectly(gm, c.Location, coor) {
		c.Location = coor
		return true
	} else {
		return false
	}
}

func (c *Character) attack(e *Enemy) {
	if e.Health <= gs.player.Strength+gs.player.CurrentWeapon.Value {
		e.Health = 0
	} else {
		e.Health -= gs.player.Strength + gs.player.CurrentWeapon.Value
	}

	if e.Health == 0 {
		c.deleteEnemy(e)
	}
}

func (c *Character) deleteEnemy(dead *Enemy) {
	newEnemies := make([]iEnemy, 0, len(gs.Level.Enemies))
	for _, enemy := range gs.Level.Enemies {
		if e, ok := enemy.(*Enemy); ok {
			if e != dead {
				newEnemies = append(newEnemies, enemy)
			}
		}
	}
	gs.Level.Enemies = newEnemies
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
