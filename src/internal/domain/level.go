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
		padding = 2
	)

	r := rand.New(rand.NewSource(time.Now().UnixNano()))

	for row := range data.NumRoomsY {
		for col := range data.NumRoomsX {

			areaWidth := data.GameWidth / data.NumRoomsX
			areaHeight := data.GameHeight / data.NumRoomsY
			topLeftX := col*areaWidth + padding
			topLeftY := row*areaHeight + padding
			bottomRightX := (col+1)*areaWidth - padding
			bottomRightY := (row+1)*areaHeight - padding

			room := newRoom()
			//randomNumber := rand.Intn(max-min) + min
			room.TopLeft.X = r.Intn(bottomRightX-data.RoomMinWidth-topLeftX) + topLeftX
			room.TopLeft.Y = r.Intn(bottomRightY-data.RoomMinHeight-topLeftY) + topLeftY

			room.BottomRight.X = r.Intn(bottomRightX-(room.TopLeft.X+data.RoomMinWidth)) + room.TopLeft.X + data.RoomMinWidth
			room.BottomRight.Y = r.Intn(bottomRightY-(room.TopLeft.Y+data.RoomMinHeight)) + room.TopLeft.Y + data.RoomMinHeight

			level.Rooms = append(level.Rooms, *room)
		}
	}
}

func newCorridor() *Corridor {
	return &Corridor{
		Area: make([]Coord, 0),
	}
}

func generateCorridors(level *Level) {
	random := rand.New(rand.NewSource(time.Now().UnixNano()))
	//generate horizontal corridors
	for n := 0; n < data.NumRoomsY; n++ {
		for m := 0; m+1 < data.NumRoomsX; m++ {
			corridor := newCorridor()
			room1 := level.Rooms[n*data.NumRoomsX+m]
			room2 := level.Rooms[n*data.NumRoomsX+m+1]
			startX := room1.BottomRight.X + 1
			finishX := room2.TopLeft.X - 1
			//randomNumber := rand.Intn(max-min) + min - random Y coordinate for the doors
			startY := random.Intn(room1.BottomRight.Y-room1.TopLeft.Y) + room1.TopLeft.Y
			finishY := random.Intn(room2.BottomRight.Y-room2.TopLeft.Y) + room2.TopLeft.Y

			corridor.Area = append(corridor.Area, Coord{startX, startY})

			corridor.Area = append(corridor.Area, Coord{finishX, finishY})

			level.Connections = append(level.Connections, *corridor)
		}
	}
}
