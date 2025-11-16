package domain

import (
	"math"
	"rogue/internal/data"
)

func Bresenham(start, end Coord) []Coord {
	dx := abs(end.X - start.X)
	dy := abs(end.Y - start.Y)
	sx := sign(end.X - start.X)
	sy := sign(end.Y - start.Y)

	err := dx - dy
	x, y := start.X, start.Y
	var line []Coord

	for {
		line = append(line, Coord{X: x, Y: y})

		if x == end.X && y == end.Y {
			break
		}

		e2 := 2 * err
		if e2 > -dy {
			err -= dy
			x += sx
		}
		if e2 < dx {
			err += dx
			y += sy
		}
	}
	return line
}

func sign(x int) int {
	if x < 0 {
		return -1
	}
	return 1
}

func castRay(start Coord, angle float64, maxDist int, gameMap GameMap) []Coord {
	rad := angle * math.Pi / 180
	dx := int(math.Cos(rad) * float64(maxDist))
	dy := int(math.Sin(rad) * float64(maxDist))
	end := Coord{X: start.X + dx, Y: start.Y + dy}

	// Ограничиваем дистанцию
	dist := int(math.Sqrt(float64(dx*dx + dy*dy)))
	if dist > maxDist {
		factor := float64(maxDist) / float64(dist)
		end.X = start.X + int(float64(dx)*factor)
		end.Y = start.Y + int(float64(dy)*factor)
	}

	line := Bresenham(start, end)

	// Останавливаемся на стене
	for i, pos := range line {
		if pos.X < 0 || pos.X >= data.GameWidth || pos.Y < 0 || pos.Y >= data.GameHeight {
			return line[:i]
		}

		cellValue := gameMap[pos.Y][pos.X]
		cellType := cellValue / data.ObjectTypeMask

		switch cellType {
		case data.Construction:
			return line[:i+1]
		case data.UlCorner, data.UrCorner, data.BlCorner, data.BrCorner, data.Vline, data.Hline:
			return line[:i+1]
		}
	}

	return line
}

func calculateVisibility(playerPos Coord, gameMap GameMap) [][]bool {
	visible := make([][]bool, data.GameHeight)
	for i := range visible {
		visible[i] = make([]bool, data.GameWidth)
	}

	const maxDistOfView = 10

	// Лучи под разными углами
	for angle := 0; angle < 360; angle += 5 {
		ray := castRay(playerPos, float64(angle), maxDistOfView, gameMap)
		for _, pos := range ray {
			if pos.X >= 0 && pos.X < data.GameWidth && pos.Y >= 0 && pos.Y < data.GameHeight {
				visible[pos.Y][pos.X] = true
			}
		}
	}
	return visible
}

func (gs *GameSession) applyFogOfWar() GameMap {
	playerRoomIndex := gs.getRoomIndex(gs.Player.Location)
	// Если игрок в комнате
	if playerRoomIndex != -1 {
		// Отмечаем комнату как изученную
		gs.ExploredRooms[playerRoomIndex] = true
		// Помечаем все клетки комнаты как изученные
		gs.markRoom(playerRoomIndex)
		// Показываем комнату полностью
		gs.drawRoom(&gs.FoggedMap, gs.Level.Rooms[playerRoomIndex])
	} else {
		// Игрок в коридоре, применяем Ray Casting
		visible := calculateVisibility(gs.Player.Location, gs.LastMap)

		for y := 0; y < data.GameHeight; y++ {
			for x := 0; x < data.GameWidth; x++ {
				if gs.isInExploredRoom(Coord{X: x, Y: y}) {
					// В изученной комнате, но не в текущей → только стены
					gs.FoggedMap[y][x] = gs.getWall(gs.LastMap, x, y)
				} else if visible[y][x] {
					gs.ExploredMap[y][x] = true
					gs.FoggedMap[y][x] = gs.LastMap[y][x]
				} else if gs.isAdjacentToExploredRoom(Coord{X: x, Y: y}) {
					// Клетка рядом с изученной комнатой (стена, дверь) → тоже стены
					gs.FoggedMap[y][x] = gs.getWall(gs.LastMap, x, y)
				} else if !gs.ExploredMap[y][x] {
					// Не видно и не изучено → туман
					gs.FoggedMap[y][x] = data.Fog * data.ObjectSubTypeMask
				}
			}
		}
	}
	return gs.FoggedMap
}

func (gs *GameSession) getWall(LastMap GameMap, x, y int) int {
	cellValue := LastMap[y][x]
	cellType := cellValue / data.ObjectSubTypeMask

	switch cellType {
	case data.UlCorner, data.UrCorner, data.BlCorner, data.BrCorner, data.Vline, data.Hline, data.Door:
		return cellValue
	default:
		return data.Fog * data.ObjectSubTypeMask
	}
}

func (gs *GameSession) isAdjacentToExploredRoom(pos Coord) bool {
	// Проверяем, есть ли рядом изученная комната
	for dy := -1; dy <= 1; dy++ {
		for dx := -1; dx <= 1; dx++ {
			if dx == 0 && dy == 0 {
				continue
			}
			neighbor := Coord{X: pos.X + dx, Y: pos.Y + dy}
			if gs.isInExploredRoom(neighbor) {
				return true
			}
		}
	}
	return false
}

func (gs *GameSession) isInExploredRoom(pos Coord) bool {
	roomIndex := gs.getRoomIndex(pos)
	if roomIndex != -1 {
		return gs.ExploredRooms[roomIndex]
	}
	return false
}

func (gs *GameSession) getRoomIndex(pos Coord) int {
	for i, r := range gs.Level.Rooms {
		if pos.X >= r.TopLeft.X && pos.X <= r.BottomRight.X &&
			pos.Y >= r.TopLeft.Y && pos.Y <= r.BottomRight.Y {
			return i
		}
	}
	return -1
}

func (gs *GameSession) markRoom(index int) {
	room := gs.Level.Rooms[index]
	for i := room.TopLeft.X; i <= room.BottomRight.X; i++ {
		for j := room.TopLeft.Y; j <= room.BottomRight.Y; j++ {
			gs.ExploredMap[j][i] = true
		}
	}
}

func (gs *GameSession) drawRoom(gameMap *GameMap, r Room) {
	for i := r.TopLeft.X - 1; i <= r.BottomRight.X+1; i++ {
		for j := r.TopLeft.Y - 1; j <= r.BottomRight.Y+1; j++ {
			if i >= data.GameWidth || j >= data.GameHeight {
				continue
			}
			(*gameMap)[j][i] = gs.LastMap[j][i]
		}
	}
}
