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

	// Останавливаемся на стене или краю поля
	for i, pos := range line {
		if pos.X < 0 || pos.X >= data.GameWidth || pos.Y < 0 || pos.Y >= data.GameHeight {
			return line[:i]
		}
		if gameMap[pos.Y][pos.X]/data.ObjectTypeMask == data.Construction {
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

func (g *GameSession) applyFogOfWar() {
	playerRoomIndex := g.getRoomIndex(GetPlayer().Location)
	g.initFoggedMap()

	for y := 0; y < data.GameHeight; y++ {
		for x := 0; x < data.GameWidth; x++ {
			if g.ExploredMap[Coord{X: x, Y: y}] {
				// изучено, но не видно - коридоры
				if g.LastMap[y][x]/data.ObjectSubTypeMask == data.Corridor || g.LastMap[y][x]/data.ObjectSubTypeMask == data.Door || g.LastMap[y][x]/data.ObjectTypeMask == data.Construction {
					g.FoggedMap[y][x] = g.LastMap[y][x]
				}
			} else if g.isInExploredRoom(Coord{X: x, Y: y}) || g.isAdjacentToExploredRoom(Coord{X: x, Y: y}) {
				// В изученной комнате, но не в текущей → только стены
				// Клетка рядом с изученной комнатой (стена, дверь) → тоже стены
				g.FoggedMap[y][x] = g.getWall(x, y)
			}
		}
	}

	// Если игрок в комнате
	if playerRoomIndex != -1 {
		// Отмечаем комнату как изученную
		g.ExploredRooms[playerRoomIndex] = true
		// Помечаем все клетки комнаты как изученные
		g.markRoom(playerRoomIndex)
		// Показываем комнату полностью
		g.drawRoom(playerRoomIndex)
	} else {
		// Игрок в коридоре, применяем Ray Casting
		visibleMap := calculateVisibility(GetPlayer().Location, g.LastMap)
		for y := 0; y < data.GameHeight; y++ {
			for x := 0; x < data.GameWidth; x++ {
				if visibleMap[y][x] {
					// видно
					g.ExploredMap[Coord{X: x, Y: y}] = true
					g.FoggedMap[y][x] = g.LastMap[y][x]
				}

			}
		}
	}
}

func (g *GameSession) getWall(x, y int) int {
	cellValue := g.LastMap[y][x]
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

func (g *GameSession) markRoom(index int) {
	room := GetLevel().Rooms[index]
	for i := room.TopLeft.X - 1; i <= room.BottomRight.X+1; i++ {
		for j := room.TopLeft.Y - 1; j <= room.BottomRight.Y+1; j++ {
			if j < data.GameHeight && i < data.GameWidth && j >= 0 && i >= 0 {
				g.ExploredMap[Coord{X: i, Y: j}] = true
			}
		}
	}
}

func (g *GameSession) drawRoom(roomIndex int) {
	r := GetLevel().Rooms[roomIndex]
	for i := r.TopLeft.X - 1; i <= r.BottomRight.X+1; i++ {
		for j := r.TopLeft.Y - 1; j <= r.BottomRight.Y+1; j++ {
			if i < data.GameWidth && j < data.GameHeight && i >= 0 && j >= 0 {
				g.FoggedMap[j][i] = g.LastMap[j][i]
			}
		}
	}
}
