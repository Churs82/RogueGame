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
	if goal.Y < 0 || goal.Y >= rows || goal.X < 0 || goal.X >= cols || start.Y < 0 || start.Y >= rows ||
		start.X < 0 || start.X >= cols { // нет пути за пределы экрана и наоборот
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
					if goal == (Coord{newX, newY}) && CanMoveDirectly(gm, current, Coord{newX, newY}) {
						return
					}

					if CanMoveDirectly(gm, current, Coord{newX, newY}) && !visited[newY][newX] {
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

func checkDirectly(gm GameMap, pos1 Coord, pos2 Coord, needToMove bool) bool {
	if pos1 == pos2 { //вижу сам себя
		return true
	}
	var dX int = 0
	var dY int = 0
	if abs(pos1.X-pos2.X) == abs(pos1.Y-pos2.Y) { //вижу по диагонали, а чтобы пройти надо, чтобы оба угловых пути свободны
		if needToMove && pos1.X-pos2.X != 0 { // если разность Х ноль, то и вторая ноль из условия выше. А если обе разницы 0, то это одна точка
			dX = abs(pos1.X-pos2.X) / (pos2.X - pos1.X)
			dY = abs(pos1.Y-pos2.Y) / (pos2.Y - pos1.Y)
			//сближаемся по любой стороне(они равны) и проверяем 2 точки рекурсией, а другие 2 просто на свободность. На следующем ходе они все равно бы сошлись
			newPos1 := Coord{pos1.X + dX, pos1.Y}
			newPos2 := Coord{pos2.X - dX, pos2.Y}
			if gm[newPos1.Y][newPos1.X]/data.InteractionMask != data.Construction && gm[newPos2.Y][newPos2.X]/data.InteractionMask != data.Construction {
				//если это соседние клетки по диагонали, и угловые клетки свободны, то рекурсия не нужна, можно всплывать
				if abs(pos1.X-pos2.X) == 1 { //достаточно проверить одну разность, вторая ей равна
					return true
				}

				if gm[pos1.Y+dY][pos1.X]/data.InteractionMask != data.Construction && gm[pos2.Y-dY][pos2.X]/data.InteractionMask != data.Construction {
					return checkDirectly(gm, newPos1, newPos2, needToMove)
				}
			}
			return false
		} else {
			return true
		}
	}

	if abs(pos1.X-pos2.X)+abs(pos1.Y-pos2.Y) < 2 { //вижу рядом
		return true
	}

	if abs(pos1.X-pos2.X) > abs(pos1.Y-pos2.Y) { //у прямоугольника диагональ ближе к длинной стороне
		dX = abs(pos1.X-pos2.X) / (pos2.X - pos1.X) // нуля тут нет, т.к. он в абсолютном значении не может быть больше чего-либо
	} else {
		dY = abs(pos1.Y-pos2.Y) / (pos2.Y - pos1.Y)
	}

	if newPos1, ok := commonMoveSpecificPlace(pos1.X+dX, pos1.Y+dY); ok { //сближаемся по длинной стороне и проверяем рекурсией
		if newPos2, ok := commonMoveSpecificPlace(pos2.X-dX, pos2.Y-dY); ok {
			return checkDirectly(gm, newPos1, newPos2, needToMove)
		}
	}

	return false
}

func CanSee(gm GameMap, pos1 Coord, pos2 Coord) bool { //видно ли
	return checkDirectly(gm, pos1, pos2, false)
}

func CanMoveDirectly(gm GameMap, pos1 Coord, pos2 Coord) bool {
	return checkDirectly(gm, pos1, pos2, true)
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
