package domain

import (
	"fmt"
	"rogue/internal/data"
)

type Character struct {
	Entity
	Health          uint
	MaxHealth       uint
	Dexterity       uint
	Strength        uint
	CurrentWeapon   Item
	Gold            uint
	Sleep           bool
	Backpack        Backpack
	Buffs           []Item
	VisitedCells    uint
	FoodEaten       uint
	ElixirsDrunk    uint
	SpellsRead      uint
	HitsGiven       uint
	HitsMissed      uint
	EnemiesDefeated uint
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
		CurrentWeapon: Item{},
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
	return gs.Level.NumberLvl
}

func (c *Character) GetVisitedCells() uint {
	return c.VisitedCells + uint(len(gs.Level.VisitedCells))
}

func (c *Character) Move(dx, dy int) bool {
	newX := c.Location.X + dx
	newY := c.Location.Y + dy
	gm := gs.LastMap

	if newX < 0 || newX >= data.GameWidth || newY < 0 || newY >= data.GameHeight {
		return false
	}

	ElixirTimeExpired()

	if dx == 0 && dy == 0 {
		return true
	}

	cellValue := gs.LastMap[newY][newX]

	if cellValue/data.ObjectTypeMask == data.Enemy {
		enemy := findEnemy(newX, newY)
		if enemy != nil {
			c.attack(enemy)
			if enemy.GetHealth() == 0 {
				c.EnemiesDefeated++ //add defeated count to stats
				GetLevel().DeleteEnemies(enemy)
			}
		}
		return true
	} else if cellValue/data.ObjectSubTypeMask == data.Exit {
		c.VisitedCells += uint(len(gs.Level.VisitedCells))
		GenerateNextLvl()
		GetLevel().VisitedCells[c.Location] = true
		return false
	} else if coor, ok := commonMoveSpecificPlace(gm, newX, newY); ok && CanMoveDirectly(gm, c.Location, coor) {
		if cellValue/data.ObjectTypeMask == data.Item {
			item := findItem(newX, newY)
			if item != nil {
				item.PickUp(c)
			}
		}
		c.Location = coor
		GetLevel().VisitedCells[c.Location] = true
		return true
	} else {
		return false
	}
}

func (c *Character) hit(e IEnemy) bool {
	diffdex := int(c.GetDexterity() - e.GetDexterity())

	baseChance := 75

	if diffdex > 0 {
		return randInt(0, 100)+((100-baseChance)*diffdex/100) >= 100-baseChance
	} else {
		return randInt(0, 100)+(baseChance*diffdex/100) >= 100-baseChance
	}
}

func (c *Character) attack(e IEnemy) {
	damage := gs.Player.Strength + gs.Player.CurrentWeapon.Value
	enemy := e.Me()
	e.Atacked()
	if c.hit(e) {
		if enemy.Health <= damage {
			enemy.Health = 0
			c.Gold += enemy.Health + enemy.Strength + enemy.Dexterity
			gs.drawer.DrawMessage(fmt.Sprintf("You killed %s", e.GetName()))
		} else {
			enemy.Health -= damage
			gs.drawer.DrawMessage(fmt.Sprintf("You hit %s and damaged him to %d hp, remains %d", e.GetName(), damage, e.GetHealth()))
		}
		c.HitsGiven++
	} else {
		gs.drawer.DrawMessage(fmt.Sprintf("You tryed to hit %s but missed", e.GetName()))
	}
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
	return c.Strength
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
