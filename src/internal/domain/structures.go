package domain

import "rogue/internal/data"

type Coord struct {
	X int
	Y int
}


type GameSession struct {
	Level        Level
	player       Character
	mapChannel   chan GameMap
	statsChannel chan GameStats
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


type Item struct {
	Entity
	Value uint
}

type Backpack struct {
	Items []Item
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
