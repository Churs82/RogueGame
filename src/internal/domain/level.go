package domain

import (
		"rogue/internal/data"
)

type Level struct {
		Rooms       []Room
		Connections []Corridor
		Enemies     []IEnemy
		Items       []Item
		Exit        Entity
		Index       uint
}

func newLevel() *Level {
		return &Level{
				Rooms:       make([]Room, 0),
				Connections: make([]Corridor, 0),
				Enemies:     make([]IEnemy, 0),
				Items:       make([]Item, 0),
		}
}

func newRoom() *Room {
		return &Room{
				TopLeft:     Coord{0, 0},
				BottomRight: Coord{0, 0},
		}
}

func (l *Level) initField() {
		generateRooms(l)
		generateCorridors(l)
}

// func (l *Level) DeleteEnemy(index int) {
// 	if index >= 0 && index < len(l.Enemies) {
// // 		l.Enemies = append(l.Enemies[:index], l.Enemies[index+1:]...)
// 	}
// }

func (l *Level) DeleteEnemies(dead IEnemy) {
		newEnemies := make([]IEnemy, 0, len(gs.Level.Enemies))
		for _, enemy := range gs.Level.Enemies {
				if enemy != dead {
						newEnemies = append(newEnemies, enemy)
				}
		}
		gs.Level.Enemies = newEnemies
		gs.LastMap[dead.GetPosition().Y][dead.GetPosition().X] = data.FreeSpace * data.ObjectTypeMask
}

func generateRooms(level *Level) {
		const (
				padding = 2
		)
		//initRand() // is deprecated . From Go 1.20 random seeded on startup

		PlayerRoom := randInt(0, data.NumRoomsX*data.NumRoomsY-1)
		exitRoom := randInt(0, data.NumRoomsX*data.NumRoomsY-2)
		if exitRoom >= PlayerRoom {
				exitRoom++
		}
		areaWidth := data.GameWidth / data.NumRoomsX
		areaHeight := data.GameHeight / data.NumRoomsY
		curRoom := 0

		for row := range data.NumRoomsY {
				for col := range data.NumRoomsX {
						topLeftX := col*areaWidth + padding
						topLeftY := row*areaHeight + padding
						bottomRightX := (col+1)*areaWidth - padding
						bottomRightY := (row+1)*areaHeight - padding

						room := newRoom()

						room.TopLeft.X = randInt(topLeftX, bottomRightX-data.RoomMinWidth)
						room.TopLeft.Y = randInt(topLeftY, bottomRightY-data.RoomMinHeight)
						room.BottomRight.X = randInt(room.TopLeft.X+data.RoomMinWidth, bottomRightX)
						room.BottomRight.Y = randInt(room.TopLeft.Y+data.RoomMinHeight, bottomRightY)

						if curRoom == PlayerRoom {
								gs.Player.Location.X = randInt(room.TopLeft.X, room.BottomRight.X)
								gs.Player.Location.Y = randInt(room.TopLeft.Y, room.BottomRight.Y)
						} else {
								if curRoom == exitRoom {
										gs.Level.Exit.Location.X = randInt(room.TopLeft.X, room.BottomRight.X)
										gs.Level.Exit.Location.Y = randInt(room.TopLeft.Y, room.BottomRight.Y)
								}
								level.Enemies = generateEnemy(*room, level.Enemies)
								level.Items = generateItems(*room, level.Items)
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

		for n := range data.NumRoomsY {
				for m := range data.NumRoomsX {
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
		corridor := newCorridor()
		startX := room1.BottomRight.X + 1
		finishX := room2.TopLeft.X - 1
		startY := randInt(room1.TopLeft.Y, room1.BottomRight.Y)
		finishY := randInt(room2.TopLeft.Y, room2.BottomRight.Y)

		//first cell of corridor
		corridor.Area = append(corridor.Area, Coord{startX, startY})

		//random place for  vertical part
		edgeX := randInt(startX+1, finishX-1)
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
		corridor := newCorridor()
		startY := room1.BottomRight.Y + 1
		finishY := room2.TopLeft.Y - 1
		startX := randInt(room1.TopLeft.X, room1.BottomRight.X)
		finishX := randInt(room2.TopLeft.X, room2.BottomRight.X)

		//first cell of corridor
		corridor.Area = append(corridor.Area, Coord{startX, startY})

		//random place for  vertical part
		edgeY := randInt(startY+1, finishY-1)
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
