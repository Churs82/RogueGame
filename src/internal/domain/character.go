package domain

import (
	"rogue/internal/data"
)

func NewCharacter () *data.Character {
	 r := data.Character{}
	 r.health = 10
	 r.max_health = 10
	 r.location = data.Coord{0,0}
	 r.dexterity = 2
	 r.strength = 2
	 r.current_weapon = 0
	 return &r
}


