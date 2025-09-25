package domain

import "rogue/internal/data"

type Coord struct {
	X int
	Y int
}

type GameSession struct {
	Level      Level
	Player     Character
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
	Enemies     []Enemy
	Items       []Item
}

func (l *Level) getSizeRoom(ind int) int {
	x := l.Rooms[ind].BottomRight.X - l.Rooms[ind].TopLeft.X + 1
	y := l.Rooms[ind].BottomRight.Y - l.Rooms[ind].TopLeft.Y + 1

	return x * y
}

type Room struct {
	TopLeft     Coord
	BottomRight Coord
}

type Corridor struct {
	Area []Coord
}

type Enemy struct {
	Type      int
	Health    uint
	Dexterity uint
	Strength  uint
	Hostility uint
	Location  Coord
	Behavior  EnemyBehavior
}

func (e *Enemy) GetType() int {
	return e.Type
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
