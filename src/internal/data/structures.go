package data

type Coord struct {
	x int
	y int
}

type GameSession struct {
	player Character
	level  Level
}

type Character struct {
	health        uint
	maxHealth     uint
	location      Coord
	dexterity     uint
	strength      uint
	currentWeapon uint
}

type Level struct {
	rooms       []Room
	connections []Corridor
}

type Room struct {
	topLeft     Coord
	bottomRight Coord
}

type Corridor struct {
	area []Coord
}

type Enemy struct {
	etype     string
	health    uint
	dexterity uint
	strength  uint
	hostility uint
	location  Coord
}

type Item struct {
	etype     string
	subtype   string
	health    uint
	maxHealth uint
	dexterity uint
	strength  uint
	value     uint
}

type Backpack struct {
	items []Item
}
