package domain

import (
	"fmt"
	"rogue/internal/data"
	"strconv"
)

type Coord struct {
	X int
	Y int
}

func (c *Coord) Add(a Coord) {
	c.X += a.X
	c.Y += a.Y
}

func (c Coord) MarshalText() (text []byte, err error) {
	text = []byte(strconv.Itoa(c.X) + "," + strconv.Itoa(c.Y))
	return text, nil
}

func (c *Coord) UnmarshalText(text []byte) error {
	_, err := fmt.Sscanf(string(text), "%d,%d", &c.X, &c.Y)
	return err
}

type Entity struct {
	Location Coord
	eType    int
	Name     string
}

func (e *Entity) GetType() int {
	return e.eType
}

func (e *Entity) GetPosition() Coord {
	return e.Location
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

// type Item struct {
// 	Entity
// 	Value uint
// }

type Backpack struct {
	Foods   []Item
	Potions []Item
	Scripts []Item
	Weapons []Item
}

type GameMap [data.GameHeight][data.GameWidth]int

type GameStats struct {
	Level   uint
	Hits    uint
	HitsMax uint
	Str     uint
	Gold    uint
	Armor   uint
	Dex     uint
	WpnStr  uint
}
