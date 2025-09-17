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
		maxWidht = 25
		minWidht = 5
		gridSize = 3
		margin   = 1
	)

	r := rand.New(rand.NewSource(time.Now().UnixNano()))

	for row := range gridSize {
		for col := range gridSize {
			randomSize := r.Intn(maxWidht-minWidht+1) + minWidht
			var topLeftX, topLeftY int

			if randomSize < 18 {
				topLeftX = margin*4 + col*(data.RoomWidht)
				topLeftY = margin + row*(data.RoomHeight)
			} else {
				topLeftX = margin*2 + col*(data.RoomWidht)
				topLeftY = margin*3 + row*(data.RoomHeight)
			}

			room := Room{
				TopLeft:     Coord{topLeftX, topLeftY},
				BottomRight: Coord{topLeftX + randomSize, topLeftY + randomSize/2},
			}

			level.Rooms = append(level.Rooms, room)
		}
	}
}
