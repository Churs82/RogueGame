package domain

import (
	"fmt"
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
	Sleep         bool
	Backpack      Backpack
}

func findEnemy(x, y int) IEnemy {
	return gs.Level.Enemies[gs.LastMap[y][x]%data.ObjectSubTypeMask]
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
		Backpack: Backpack{
			Foods:   make([]Item, 0, 9),
			Potions: make([]Item, 0, 9),
			Scripts: make([]Item, 0, 9),
			Weapons: make([]Item, 0, 9),
		},
	}
}

func (c *Character) GetLevel() uint {
	return gs.Level.Index
}

func (c *Character) Move(dx, dy int) bool {
	if dx == 0 && dy == 0 {
		return true
	}

	newX := c.Location.X + dx
	newY := c.Location.Y + dy
	gm := gs.LastMap

	if newX < 0 || newX >= data.GameWidth || newY < 0 || newY >= data.GameHeight {
		return false
	}

	cellValue := gs.LastMap[newY][newX]

	if cellValue/data.ObjectTypeMask == data.Enemy {
		enemy := findEnemy(newX, newY)
		if enemy != nil {
			c.attack(enemy.Me())
			if enemy.GetHealth() == 0 {
				// gs.GetLevel().DeleteEnemy(gs.LastMap[newY][newX] % data.ObjectSubTypeMask)
				gs.GetLevel().DeleteEnemies(enemy)
			}
		}
		return true
	} else if cellValue/data.ObjectSubTypeMask == data.Exit {
		GenerateNextLvl()
		return false
	} else if coor, ok := commonMoveSpecificPlace(gm, newX, newY); ok && CanMoveDirectly(gm, c.Location, coor) {
		if cellValue/data.ObjectTypeMask == data.Item {
			item := findItem(newX, newY)

			if item != nil {
				item.PickUpItem(c)

				// c.Backpack.Foods = append(c.Backpack.Foods, *item)
				// c.Backpack.Potions = append(c.Backpack.Potions, *item)
				fmt.Println(c.Backpack.Potions)
			}

			c.Location = coor
		}

		c.Location = coor
		return true
	} else {
		//TODO тут еще надо принять решение об атаке
		return false
	}
}

func (c *Character) attack(e *Enemy) {
	// if e.Me().eType == data.Vampire && e.Me().virginity {
	// 	e.Me().virginity = false
	// 	return
	// }

	damage := gs.Player.Strength // TODO: + gs.player.CurrentWeapon.Value оружия пока нет
	if e.Health <= damage {
		e.Health = 0
	} else {
		e.Health -= damage
	}
	gs.drawer.DrawMessage(fmt.Sprintf("You hit %s and damaged him to %d hp, remains %d", e.Name, damage, e.GetHealth()))
	gs.drawer.WaitForSpace()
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
