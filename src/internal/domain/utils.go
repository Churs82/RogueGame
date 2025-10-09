package domain

import (
	"math/rand"
	"rogue/internal/data"
)


func randInt(min, max int) int {
	return rand.Intn(max-min+1) + min
}

func randCoord(tl Coord, br Coord) Coord {
	return Coord{X: randInt(tl.X, br.X), Y: randInt(tl.Y, br.Y)}
}

func commonMoveSpecificPlace(x, y int) (Coord, bool) {
	if x < 0 || x >= data.GameWidth || y < 0 || y >= data.GameHeight {
		return Coord{}, false
	}

	currentMap := gs.makeMap()
	cellValue := currentMap[y][x]
	cellType := cellValue / data.ObjectSubTypeMask

	switch cellType {
	case data.EmptyRoom, data.Corridor, data.Door:
		return Coord{x, y}, true
	default:
		return Coord{}, false
	}
}
