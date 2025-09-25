package domain

import "rogue/internal/data"

type Coord struct {
	X int
	Y int
}

type GameSession struct {
	Level      Level
	player     Character
	mapChannel chan GameMap
}

type Character struct {
	Health        uint
	MaxHealth     uint
	Location      Coord
	Dexterity     uint
	Strength      uint
	CurrentWeapon uint
}

type Level struct {
	Rooms       []Room
	Connections []Corridor

	Enemies []Enemy
	Items   []Item
}

type Room struct {
	TopLeft     Coord
	BottomRight Coord
}

type Corridor struct {
	Area []Coord
}

type Enemy struct {
	myType    int
	Health    uint
	Dexterity uint
	Strength  uint
	Hostility uint
	Location  Coord
}

func (e *Enemy) GetType() int {
	return e.myType
}

type Item struct {
	myType   int
	Value    uint
	Location Coord
}

func (i *Item) GetType() int {
	return i.myType
}

type Backpack struct {
	Items []Item
}

type GameMap [data.GameHeight][data.GameWidth]int
