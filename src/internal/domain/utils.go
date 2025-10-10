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

	switch {
	case cellValue/data.ObjectTypeMask == data.FreSpace:
		return Coord{x, y}, true
	case cellValue/data.ObjectTypeMask == data.Enemy:
		return Coord{}, false
	case cellValue/data.ObjectTypeMask == data.Construction:
		return Coord{}, false
	default:
		return Coord{}, false
	}
}
