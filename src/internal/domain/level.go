package domain

import (
	"math/rand"
	"rogue/internal/data"
	"time"
)

func newLevel() *Level {
	return &Level{
		Rooms:       make([]Room, 0),
		Connections: make([]Corridor, 0),
		Enemies:     make([]Enemy, 0),
		Items:       make([]Item, 0),
	}
}

func newRoom() *Room {
	return &Room{
		TopLeft:     Coord{0, 0},
		BottomRight: Coord{0, 0},
	}
}

func initField() *Level {
	level := newLevel()
	generateRooms(level)
	return level
}

func generateRooms(level *Level) {
	const (
		roomWidth  = 6
		roomHeight = 3
		//spacing    = 20
		gridSize = 3
		margin   = 2
	)

	r := rand.New(rand.NewSource(time.Now().UnixNano()))

	for row := range gridSize {
		for col := range gridSize {
			randomNumber := r.Intn(5)
			topLeftX := margin + col*(data.RoomWidht)
			topLeftY := margin + row*(data.RoomHeight)

			room := Room{
				TopLeft:     Coord{topLeftY, topLeftX},
				BottomRight: Coord{topLeftY + roomHeight + randomNumber, topLeftX + roomWidth + randomNumber*2},
			}

			level.Rooms = append(level.Rooms, room)
		}
	}
}
