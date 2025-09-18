package domain

func newCharacter () *Character {
	 return &Character{
	 Health: 10,
	 MaxHealth: 10,
	 Location: Coord{0,0},
	 Dexterity: 2,
	 Strength: 2,
	 CurrentWeapon: 0,
	 }
}

func (c *Character) Move(dx, dy int) {
	c.Location.X += dx
	c.Location.Y += dy
}
