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
	CurrentWeapon *Item
	Gold          uint
	Sleep         bool
	Backpack      Backpack
	Buffs         []Item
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
		CurrentWeapon: nil,
		Sleep:         false,
		Backpack: Backpack{
			Foods:   make([]Item, 0, 9),
			Potions: make([]Item, 0, 9),
			Scripts: make([]Item, 0, 9),
			Weapons: make([]Item, 0, 9),
		},
		Buffs: make([]Item, 0, 10),
	}
}

func (c *Character) GetLevel() uint {
	return gs.Level.Index
}

func (c *Character) Move(dx, dy int) bool {
	if dx == 0 && dy == 0 {
		return true
	}
	fmt.Println(len(gs.Player.Buffs))
	ElixirTimeExpired()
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
				// fmt.Println(gs.Player.Buffs)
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
	damage := gs.Player.Strength // TODO: + gs.player.CurrentWeapon.Value оружия пока нет
	if e.Health <= damage {
		e.Health = 0
		c.Gold += e.Health + e.Strength + e.Dexterity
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
	var StrengthBonus uint
	if(c.CurrentWeapon != nil) {
		StrengthBonus = c.CurrentWeapon.StrengthBonus
	}
	return c.Strength + StrengthBonus
}

func (c *Character) Buff(Health, MaxHealth, Dexterity, Strength uint) {
	c.Health += Health
	c.MaxHealth += MaxHealth
	c.Dexterity += Dexterity
	c.Strength += Strength

	if MaxHealth != 0 && Health == 0 {
		c.Health += MaxHealth
	}
	if c.Health > c.MaxHealth {
		c.Health = c.MaxHealth
	}
}

func (c *Character) Debuff(Health, MaxHealth, Dexterity, Strength uint) {
	if c.Health <= Health {
		c.Health = 1
	} else {
		c.Health -= Health
	}

	if c.MaxHealth <= MaxHealth {
		c.MaxHealth = 1
		c.Health = 1
	} else {
		c.MaxHealth -= MaxHealth
		if c.MaxHealth < c.Health {
			c.Health = c.MaxHealth
		}
	}

	if c.Dexterity <= Dexterity {
		c.Dexterity = 1
	} else {
		c.Dexterity -= Dexterity
	}

	if c.Strength <= Strength {
		c.Strength = 1
	} else {
		c.Strength -= Strength
	}
}
