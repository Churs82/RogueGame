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
	
	r := rand.New(rand.NewSource(time.Now().UnixNano()))

	for row := range data.NumRoomsY {
		for col := range data.NumRoomsX {
			const (padding = 2)

			areaWidth:=data.GameWidth/data.NumRoomsX
			areaHeight:=data.GameHeight/data.NumRoomsY				
			topLeftX := col*areaWidth+padding
			topLeftY := row*areaHeight+padding
			bottomRightX := (col+1)*areaWidth-padding
			bottomRightY := (row+1)*areaHeight-padding

			room := newRoom()
			//randomNumber := rand.Intn(max-min+1) + min
			room.TopLeft.X = r.Intn(bottomRightX-data.RoomMinWidth-topLeftX+1)+topLeftX
			room.TopLeft.Y = r.Intn(bottomRightY-data.RoomMinHeight-topLeftY+1)+topLeftY

			room.BottomRight.X = r.Intn(bottomRightX-room.TopLeft.X+data.RoomMinWidth+1)+room.TopLeft.X+data.RoomMinWidth
			room.BottomRight.Y = r.Intn(bottomRightY-room.TopLeft.Y+data.RoomMinHeight+1)+room.TopLeft.Y+data.RoomMinHeight

			level.Rooms = append(level.Rooms, *room)
		}
	}
}
