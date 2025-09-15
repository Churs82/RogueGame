package data

type Coord struct {
	x int
	y int
}

type Game_session struct {
	player Character
	level  Level
}

type Character struct {
	health         uint
	max_health     uint
	location       Coord
	dexterity      uint
	strength       uint
	current_weapon uint
}

type Level struct {
	rooms       []Room
	connections []Corridor
}

type Room struct {
	top_left     Coord
	bottom_right Coord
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
	etype      string
	subtype    string
	health     uint
	max_health uint
	dexterity  uint
	strength   uint
	value      uint
}

type Backpack struct {
	items []Item
}
