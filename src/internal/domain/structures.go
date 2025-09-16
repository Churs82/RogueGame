package domain

import "rogue/internal/data"

type Coord struct {
	X int
	Y int
}

type GameSession struct {
	Level      Level
	Player     Character
	mapChannel chan<- GameMap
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
	Etype     string
	Health    uint
	Dexterity uint
	Strength  uint
	Hostility uint
	Location  Coord
}

type Item struct {
	Etype     string
	Subtype   string
	Health    uint
	MaxHealth uint
	Dexterity uint
	Strength  uint
	Value     uint
}

type Backpack struct {
	Items []Item
}

type GameMap [data.GameHight][data.GameWidth]int
