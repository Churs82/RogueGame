package domain

func newLevel() *Level {
	return &Level{
	Rooms: make([]Room, 0),
	Connections: make([]Corridor, 0),
	Enemies:make([]Enemy, 0),
	Items:make([]Item, 0),
	}
}

func newRoom() *Room {
	return &Room{
	TopLeft: Coord{0, 0},
	BottomRight: Coord{0, 0},
}
}