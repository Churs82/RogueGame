package domain

import (
	"rogue/internal/data"
)

var gs *GameSession

func Init(drawer Drawer) {
	gs = NewGameSession(drawer)
	gs.GenerateLevel()
}

func End() {
	gs.drawer.Close()
}

func NewGameSession(drawer Drawer) *GameSession {
	return &GameSession{
		player: *newCharacter(),
		Level:  *newLevel(),
		drawer: drawer,
	}
}

type Drawer interface {
	DrawMap(GameMap)
	DrawStats(GameStats)
	DrawMessage(string)
	Close()
}

func GetPlayer() *Character {
	return &gs.player
}

func (gs *GameSession) GetLevel() *Level {
	return &gs.Level
}

func (gs *GameSession) GetRoom(index int) *Room {
	return &gs.Level.Rooms[index]
}

func (gs *GameSession) GenerateLevel() {
	gs.Level.initField()
}

func (gs *GameSession) makeMap() GameMap {
	var gamemap GameMap

	for n, r := range gs.Level.Rooms {

		for i := r.TopLeft.X; i <= r.BottomRight.X; i++ {
			for j := r.TopLeft.Y; j <= r.BottomRight.Y; j++ {
				if i >= data.GameWidth || j >= data.GameHeight {
					//fmt.Errorf("неправильные координаты комнаты номер %d : %d %d", n, i, j)
					return gamemap
				} else {
					gamemap[j][i] = data.EmptyRoom*data.ObjectSubTypeMask + n
					if i == r.TopLeft.X && i > 0 {
						gamemap[j][i-1] = data.Vline*data.ObjectSubTypeMask + n
						if j == r.TopLeft.Y && j > 0 {
							gamemap[j-1][i-1] = data.UlCorner*data.ObjectSubTypeMask + n
						}
					}
					if i == r.BottomRight.X && i < data.GameWidth-1 {
						gamemap[j][i+1] = data.Vline*data.ObjectSubTypeMask + n
						if j == r.BottomRight.Y && j < data.GameHeight-1 {
							gamemap[j+1][i+1] = data.BrCorner*data.ObjectSubTypeMask + n
						}
					}
					if j == r.TopLeft.Y && j > 0 {
						gamemap[j-1][i] = data.Hline*data.ObjectSubTypeMask + n

						if i == r.BottomRight.X && i < data.GameWidth-1 {
							gamemap[j-1][i+1] = data.UrCorner*data.ObjectSubTypeMask + n
						}
					}
					if j == r.BottomRight.Y && j < data.GameHeight-1 {
						gamemap[j+1][i] = data.Hline*data.ObjectSubTypeMask + n
						if i == r.TopLeft.X && i > 0 {
							gamemap[j+1][i-1] = data.BlCorner*data.ObjectSubTypeMask + n
						}
					}
				}
			}
		}
	}

	for n, c := range gs.Level.Connections {
		for _, a := range c.Area {
			if a.X >= data.GameWidth || a.Y >= data.GameHeight {
				//fmt.Errorf("неправильные координаты коридора %d %d", a.X, a.Y)
				return gamemap
			} else if gamemap[a.Y][a.X]/data.ObjectSubTypeMask != 0 {
				gamemap[a.Y][a.X] = data.Door*data.ObjectSubTypeMask + n
			} else {
				gamemap[a.Y][a.X] = data.Corridor*data.ObjectSubTypeMask + n
			}
		}
	}

	for i, n := range gs.Level.Enemies {
		if enemy, ok := n.(IEnemy); ok {
			pos := enemy.GetPosition()
			gamemap[pos.Y][pos.X] = enemy.GetType()*data.ObjectSubTypeMask + i
		}
	}

	for i, n := range gs.Level.Items {
		gamemap[n.Location.Y][n.Location.X] = n.GetType()*data.ObjectSubTypeMask + i
	}

	gamemap[gs.player.Location.Y][gs.player.Location.X] = data.Player * data.ObjectSubTypeMask

	return gamemap

}

func GetGameSession() *GameSession {
	return gs
}

func RefreshMap() {
	gs.drawer.DrawMap(gs.makeMap())
}

func RefreshStats() {
	gs.drawer.DrawStats(gs.getStats())
}

func PlayerMove(dx, dy int) {
	gs.player.Move(dx, dy)
	RefreshMap()
	//gs.drawer.DrawMessage("You Moved!!!")
	RefreshStats()
	EnemiesMove()
}

func EnemiesMove() {
	for _, n := range gs.Level.Enemies {
		if enemy, ok := n.(IEnemy); ok {
			enemy.NextStep()
		}
		RefreshMap()
		RefreshStats()
	}
	//gs.drawer.DrawMessage("Enemies have Moved!!!")

}

func (gs *GameSession) getStats() GameStats {
	return GameStats{
		Level:   gs.Level.index,
		Hits:    gs.player.Health,
		HitsMax: gs.player.MaxHealth,
		Str:     gs.player.GetStrength(),
		Gold:    gs.player.Gold,
		Armor:   gs.player.Armor,
	}
}
