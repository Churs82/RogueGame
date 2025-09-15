package domain

import (
	"rogue/internal/data"
)

func NewLevel() *data.Level {
	return &data.Level{
	Rooms: make([]data.Room, 0),
	Connections: make([]data.Corridor, 0),
	Enemies:make([]data.Enemy, 0),
	Items:make([]data.Item, 0),
	}
}

func newRoom() *data.Room {
	return &data.Room{
	TopLeft: data.Coord{0, 0},
	BottomRight: data.Coord{0, 0},
}
}