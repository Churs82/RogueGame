package domain

import (
	"math/rand"
	"rogue/internal/data"
)

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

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
	case cellValue/data.ObjectTypeMask == data.Item:
		return Coord{x, y}, true
	case cellValue/data.ObjectTypeMask == data.Enemy:
		return Coord{}, false
	case cellValue/data.ObjectTypeMask == data.Construction:
		return Coord{}, false
	default:
		return Coord{}, false
	}
}

func BFSDistance(gm GameMap, start, goal Coord) (distance uint, err bool) {
	rows := len(gm)
	cols := len(gm[0])
	err = false
	if goal.Y < 0 || goal.Y >= rows || goal.X < 0 || goal.X >= cols || start.Y < 0 || start.Y >= rows || start.X < 0 || start.X >= cols { // нет пути за пределы экрана и наоборот
		return 0, true
	}

	directions := [8][2]int{{-1, 0}, {-1, -1}, {0, 1}, {1, 0}, {1, 1}, {0, -1}, {1, -1}, {-1, 1}} //8 направлений, 4 из них диагонали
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
				if newY >= 0 && newY < rows && newX >= 0 && newX < cols {
					if goal == (Coord{newX, newY}) && (gm[newY][current.X]/data.InteractionMask != data.Construction && gm[current.Y][newX]/data.InteractionMask != data.Construction) {
						return
					}

					if (gm[newY][newX]/data.ObjectTypeMask == data.FreeSpace || gm[newY][newX]/data.ObjectTypeMask == data.Item) && !visited[newY][newX] && (gm[newY][current.X]/data.InteractionMask != data.Construction && gm[current.Y][newX]/data.InteractionMask != data.Construction) {
						visited[newY][newX] = true
						queue = append(queue, Coord{newX, newY})

					}
				}
			}
		}
		distance++
	}
	err = true
	return // Путь не найден
}

func getNeighbors(pos Coord) []Coord {
	neighbors := []Coord{
		{pos.X - 1, pos.Y},
		{pos.X + 1, pos.Y},
		{pos.X, pos.Y - 1},
		{pos.X, pos.Y + 1},
	}

	return neighbors
}

func canMoveToForPathfinding(pos Coord, target Coord) bool {
	x, y := pos.X, pos.Y
	if x < 0 || x >= data.GameWidth || y < 0 || y >= data.GameHeight {
		return false
	}

	cellValue := gs.lastMap[y][x]

	if pos == target {
		cellType := cellValue / data.ObjectTypeMask
		return cellType == data.FreeSpace
	}

	cellType := cellValue / data.ObjectTypeMask
	if cellType == data.Enemy || cellType == data.Hero {
		return false
	}

	subType := cellValue / data.ObjectTypeMask
	return subType == data.FreeSpace
}
