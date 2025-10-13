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

func BFSDistanceWithDiagonal(start, goal Coord) (path []Coord, distance uint, err bool) {
	rows := len(gs.lastMap)
	cols := len(gs.lastMap[0])
	err = false

	if start == goal {
		return []Coord{}, 0, false
	}

	cellValue := gs.lastMap[goal.Y][goal.X]
	if cellValue/data.ObjectTypeMask == data.Hero || cellValue/data.ObjectTypeMask == data.Enemy {
		neighbors := getNeighbors(goal)
		var closestNeighbor Coord
		foundNeighbor := false

		for _, n := range neighbors {
			if canMoveTo(n) {
				closestNeighbor = n
				foundNeighbor = true
				break
			}
		}

		if !foundNeighbor {
			err = true
			return []Coord{}, 0, err
		}

		goal = closestNeighbor
	}

	visited := make([][]bool, rows)
	parent := make([][]Coord, rows)
	for i := range visited {
		visited[i] = make([]bool, cols)
		parent[i] = make([]Coord, cols)
		for j := range parent[i] {
			parent[i][j] = Coord{-1, -1}
		}
	}

	type QueueItem struct {
		pos  Coord
		dist uint
	}

	queue := []QueueItem{{pos: start, dist: 0}}
	visited[start.Y][start.X] = true

	found := false
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		if current.pos == goal {
			distance = current.dist
			found = true
			break
		}

		currentIsCorridor := isCorridorCell(current.pos)
		directions := getDirectionsForLocation(currentIsCorridor)

		for _, dir := range directions {
			newX, newY := current.pos.X+dir[0], current.pos.Y+dir[1]
			nextPos := Coord{X: newX, Y: newY}

			if newY >= 0 && newY < rows && newX >= 0 && newX < cols &&
				!visited[newY][newX] &&
				canMoveToForPathfinding(nextPos, goal) {
				visited[newY][newX] = true
				parent[newY][newX] = current.pos
				queue = append(queue, QueueItem{pos: nextPos, dist: current.dist + 1})

				if nextPos == goal {
					distance = current.dist + 1
					found = true
					break
				}
			}
		}
		if found {
			break
		}
	}

	if !found {
		err = true
		return []Coord{}, 0, err
	}

	path = reconstructPath(parent, start, goal)
	return path, distance, false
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

func isCorridorCell(pos Coord) bool {
	x, y := pos.X, pos.Y
	if x < 0 || x >= data.GameWidth || y < 0 || y >= data.GameHeight {
		return false
	}

	cellValue := gs.lastMap[y][x]
	return cellValue/data.ObjectTypeMask == data.Corridor
}

func getDirectionsForLocation(isCorridor bool) [][2]int {
	if isCorridor {
		return [][2]int{
			{-1, 0}, {1, 0},
			{0, -1}, {0, 1},
		}
	} else {
		return [][2]int{
			{-1, 0}, {1, 0}, {0, -1}, {0, 1},
			{-1, -1}, {-1, 1}, {1, -1}, {1, 1},
		}
	}
}

func canMoveTo(pos Coord) bool {
	x, y := pos.X, pos.Y
	if x < 0 || x >= data.GameWidth || y < 0 || y >= data.GameHeight {
		return false
	}

	cellValue := gs.lastMap[y][x]

	switch {
	case cellValue/data.ObjectTypeMask == data.FreeSpace:
		return true
	case cellValue/data.ObjectTypeMask == data.Enemy:
		return false
	case cellValue/data.ObjectTypeMask == data.Construction:
		return false
	default:
		return false
	}
}

func reconstructPath(parent [][]Coord, start, goal Coord) []Coord {
	path := []Coord{}
	current := goal

	for current != start {
		path = append(path, current)
		current = parent[current.Y][current.X]
	}

	path = append(path, start)

	for i, j := 0, len(path)-1; i < j; i, j = i+1, j-1 {
		path[i], path[j] = path[j], path[i]
	}

	if len(path) > 0 {
		path = path[1:]
	}

	return path
}

func canMoveToForPathfinding(pos Coord, target Coord) bool {
	x, y := pos.X, pos.Y
	if x < 0 || x >= data.GameWidth || y < 0 || y >= data.GameHeight {
		return false
	}

	cellValue := gs.lastMap[y][x]

	if pos == target {
		switch {
		case cellValue/data.ObjectTypeMask == data.FreeSpace:
			return true
		case cellValue/data.ObjectTypeMask == data.Corridor:
			return true
		default:
			return false
		}
	}

	cellType := cellValue / data.ObjectTypeMask
	if cellType == data.Enemy || cellType == data.Hero {
		return false
	}

	switch {
	case cellType == data.FreeSpace:
		return true
	case cellType == data.Corridor:
		return true
	case cellType == data.Construction:
		return false
	default:
		return false
	}
}
