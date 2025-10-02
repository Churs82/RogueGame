package domain

import (
	"rogue/internal/data"
)

func newCharacter() *Character {
	return &Character{
		Health:        data.StartHealth,
		MaxHealth:     data.StartHealth,
		Entity:        Entity{eType: data.Player, Location: Coord{0, 0}},
		Dexterity:     data.StartDexterity,
		Strength:      data.StartStrength,
		CurrentWeapon: 0,
	}
}

func (c *Character) Move(dx, dy int) {
	newX := c.Location.X + dx
	newY := c.Location.Y + dy

	// 1. Проверка границ экрана
	if newX < 0 || newX >= data.GameWidth || newY < 0 || newY >= data.GameHeight {
		return
	}

	// 2. Получаем текущую карту
	currentMap := <-GetMapChannel()
	cellValue := currentMap[newY][newX]
	cellType := cellValue / data.ObjectSubTypeMask

	// 3. Разрешено ли ходить?
	switch cellType {
	case data.EmptyRoom, data.Corridor, data.Door:
		c.Location.X = newX
		c.Location.Y = newY
	default:
		return // нельзя идти — стена или угол
	}
}
