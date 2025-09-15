package domain

import (
	"rogue/internal/data"
)

func newCharacter () *data.Character {
	 return &data.Character{
	 Health: 10,
	 MaxHealth: 10,
	 Location: data.Coord{0,0},
	 Dexterity: 2,
	 Strength: 2,
	 CurrentWeapon: 0,
	 }
}

