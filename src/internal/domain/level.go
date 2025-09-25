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
	generateCorridors(level)
	generateEnemy(level)
	return level
}

func generateRooms(level *Level) {
	const (
		padding = 2
	)

	r := rand.New(rand.NewSource(time.Now().UnixNano()))

	playerRoom := r.Intn(data.NumRoomsX*data.NumRoomsY - 1)
	curRoom := 0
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

			if curRoom == playerRoom {
				//gs.Player.Location.X = r.Intn(room.BottomRight.X-room.TopLeft.X) + room.TopLeft.X
				//gs.Player.Location.Y = r.Intn(room.BottomRight.Y-room.TopLeft.Y) + room.TopLeft.Y
			}
			level.Rooms = append(level.Rooms, *room)
			curRoom++
		}
	}
}

func newCorridor() *Corridor {
	return &Corridor{
		Area: make([]Coord, 0),
	}
}

func generateCorridors(level *Level) {

	for n := 0; n < data.NumRoomsY; n++ {
		for m := 0; m < data.NumRoomsX; m++ {
			//generate horizontal corridors
			if m+1 < data.NumRoomsX {
				corridor := makeHCorridor(level.Rooms[n*data.NumRoomsX+m], level.Rooms[n*data.NumRoomsX+m+1])
				level.Connections = append(level.Connections, *corridor)
			}

			//generate vertical corridors
			if n+1 < data.NumRoomsY {
				corridor := makeVCorridor(level.Rooms[n*data.NumRoomsX+m], level.Rooms[(n+1)*data.NumRoomsX+m])
				level.Connections = append(level.Connections, *corridor)
			}
		}
	}
}

func makeHCorridor(room1 Room, room2 Room) *Corridor {
	random := rand.New(rand.NewSource(time.Now().UnixNano()))
	corridor := newCorridor()
	startX := room1.BottomRight.X + 1
	finishX := room2.TopLeft.X - 1
	//randomNumber := rand.Intn(max-min) + min - random Y coordinate for the doors
	startY := random.Intn(room1.BottomRight.Y-room1.TopLeft.Y) + room1.TopLeft.Y
	finishY := random.Intn(room2.BottomRight.Y-room2.TopLeft.Y) + room2.TopLeft.Y

	//first cell of corridor
	corridor.Area = append(corridor.Area, Coord{startX, startY})

	//random place for  vertical part
	edgeX := rand.Intn(finishX-1-startX-1) + startX + 1
	y := startY
	for x := startX + 1; x < finishX; x++ {
		if x == edgeX {
			for ; y < finishY; y++ {
				corridor.Area = append(corridor.Area, Coord{x, y})
			}
			for ; y > finishY; y-- {
				corridor.Area = append(corridor.Area, Coord{x, y})
			}
			y = finishY
		}
		corridor.Area = append(corridor.Area, Coord{x, y})
	}
	//last cell of corridor
	corridor.Area = append(corridor.Area, Coord{finishX, finishY})
	return corridor
}

func makeVCorridor(room1 Room, room2 Room) *Corridor {
	random := rand.New(rand.NewSource(time.Now().UnixNano()))
	corridor := newCorridor()
	startY := room1.BottomRight.Y + 1
	finishY := room2.TopLeft.Y - 1
	//randomNumber := rand.Intn(max-min) + min - random X coordinate for the doors
	startX := random.Intn(room1.BottomRight.X-room1.TopLeft.X) + room1.TopLeft.X
	finishX := random.Intn(room2.BottomRight.X-room2.TopLeft.X) + room2.TopLeft.X

	//first cell of corridor
	corridor.Area = append(corridor.Area, Coord{startX, startY})

	//random place for  vertical part
	edgeY := rand.Intn(finishY-1-startY-1) + startY + 1
	x := startX
	for y := startY + 1; y < finishY; y++ {
		if y == edgeY {
			for ; x < finishX; x++ {
				corridor.Area = append(corridor.Area, Coord{x, y})
			}
			for ; x > finishX; x-- {
				corridor.Area = append(corridor.Area, Coord{x, y})
			}
			x = finishX
		}
		corridor.Area = append(corridor.Area, Coord{x, y})
	}
	//last cell of corridor
	corridor.Area = append(corridor.Area, Coord{finishX, finishY})
	return corridor
}
