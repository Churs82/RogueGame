package domain

import "rogue/internal/data"

type Coord struct {
	X int
	Y int
}

type GameSession struct {
	Level  Level
	player Character
	drawer Drawer
}

type Entity struct {
	Location Coord
	eType    int
}

func (e *Entity) GetType() int {
	return e.eType
}

func (e *Entity) GetPosition() Coord {
	return e.Location
}

type Character struct {
	Entity
	Health        uint
	MaxHealth     uint
	Dexterity     uint
	Strength      uint
	CurrentWeapon Weapon
	Gold          uint
	Armor         uint

	TempDexterityBonus uint
	TempStrengthBonus  uint
	TempMaxHealthBonus uint

	Backpack Backpack
}

type Level struct {
	Rooms       []Room
	Connections []Corridor
	Enemies     []interface{}
	Items       []Item
	index       uint
}

func (r *Room) getSize() int {
	x := r.BottomRight.X - r.TopLeft.X + 1
	y := r.BottomRight.Y - r.TopLeft.Y + 1

	return x * y
}

type Room struct {
	TopLeft     Coord
	BottomRight Coord
}

type Corridor struct {
	Area []Coord
}

// type Enemy struct {
// 	Entity
// 	Health    uint
// 	Dexterity uint
// 	Strength  uint
// 	Hostility uint
// 	Behavior  EnemyBehavior
// }

type Enemy struct {
	Entity
	Health    uint
	Dexterity uint
	Strength  uint
	Hostility uint
	behavior  TEnemyMove
}

type Backpack struct {
	Gold uint

	// Для каждого типа предмета (кроме Gold и Exit) храним стек до 9 шт.
	Food           []Item 
	HealthPotions  []Item 
	StrengthPotions []Item
	DexterityPotions []Item

	HealthScrolls  []Item 
	StrengthScrolls []Item
	DexterityScrolls []Item

	Weapons []Item // макс. 9 оружий (можно носить несколько, но активно — одно)

}

type GameMap [data.GameHeight][data.GameWidth]int

type GameStats struct {
	Level   uint
	Hits    uint
	HitsMax uint
	Str     uint
	StrMax  uint
	Gold    uint
	Armor   uint
	Exp     uint
	ExpMax  uint
	Message string
}
