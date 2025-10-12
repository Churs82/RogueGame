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

	cellValue := gs.lastMap[y][x]

	switch {
	case cellValue/data.ObjectTypeMask == data.FreeSpace:
		return Coord{x, y}, true
	case cellValue/data.ObjectTypeMask == data.Enemy:
		return Coord{}, false
	case cellValue/data.ObjectTypeMask == data.Construction:
		return Coord{}, false
	case cellValue/data.ObjectTypeMask == data.Corridor:
		return Coord{}, false
	default:
		return Coord{}, false
	}
}

func BFSDistance(gm GameMap, start, goal Coord) (distance uint, err bool) {
	rows := len(gm)
	cols := len(gm[0])
	err = false

	directions := [8][2]int{{-1, 0}, {-1, -1}, {0, 1}, {1, 0}, {1, 1}, {0, -1}, {1, -1}, {-1, 1}}
	visited := make([][]bool, rows)
	for i := range visited {
		visited[i] = make([]bool, cols)
	}

	queue := []Coord{start}
	visited[start.Y][start.X] = true
	distance = 0

	for len(queue) > 0 {
		levelSize := len(queue)

		for i := 0; i < levelSize; i++ {
			current := queue[0]
			queue = queue[1:]

			for _, dir := range directions {
				newX, newY := current.X+dir[0], current.Y+dir[1]
				if goal == (Coord{newX, newY}) {
					return
				}
				if newY >= 0 && newY < rows && newX >= 0 && newX < cols &&
					gm[newY][newX]/data.ObjectTypeMask == data.FreeSpace && !visited[newY][newX] {
					visited[newY][newX] = true
					queue = append(queue, Coord{newX, newY})

				}
			}

		}
		distance++
	}
	err = true
	return // Путь не найден
}
