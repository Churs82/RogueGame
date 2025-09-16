package domain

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
		roomWidth  = 5
		roomHeight = 3
		spacing    = 3
		gridSize   = 3
		margin     = 5
	)

	for row := range gridSize {
		for col := range gridSize {
			topLeftX := margin + col*(roomWidth+spacing)
			topLeftY := margin + row*(roomHeight+spacing)

			room := Room{
				TopLeft:     Coord{topLeftX, topLeftY},
				BottomRight: Coord{topLeftX + roomWidth - 1, topLeftY + roomHeight - 1},
			}

			level.Rooms = append(level.Rooms, room)
		}
	}
}
