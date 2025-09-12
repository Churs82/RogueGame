package domain

type coord struct {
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
	location       coord
	dexterity      uint
	strength       uint
	current_weapon uint
}

type Level struct {
	rooms       []Room
	connections []Corridor
}

type Room struct {
	top_left     coord
	bottom_right coord
}

type Corridor struct {
	area []coord
}

type Enemy struct {
	etype     string
	health    uint
	dexterity uint
	strength  uint
	hostility uint
	location  coord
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
