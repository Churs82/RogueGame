package domain

import (
	"rogue/internal/data"
	"sync"
)

type GameSession struct {
	Level   Level
	player  Character
	drawer  Drawer
	lastMap GameMap
	mu      sync.RWMutex
}

var gs *GameSession

func Init(drawer Drawer) {
	gs = NewGameSession(drawer)
	gs.GenerateLevel()
}

func End() {
}

func NewGameSession(drawer Drawer) *GameSession {
	return &GameSession{
		player: *newCharacter(),
		Level:  *newLevel(),
		drawer: drawer,
		mu:     sync.RWMutex{},
	}
}

// GetPlayer returns a copy of the player
func (gs *GameSession) GetPlayer() Character {
	return gs.player
}

// SetPlayer sets the player
func (gs *GameSession) SetPlayer(player Character) {
	gs.player = player
}

// GetLevel returns a copy of the level
func (gs *GameSession) GetLevel() Level {
	return gs.Level
}

// SetLevel sets the level
func (gs *GameSession) SetLevel(level Level) {
	gs.Level = level
}

// GetDrawer returns the drawer
func (gs *GameSession) GetDrawer() Drawer {
	return gs.drawer
}

// GetLastMap returns the last map
func (gs *GameSession) GetLastMap() GameMap {
	return gs.lastMap
}

// GetPlayer returns a copy of the player
func (gs *GameSession) GetPlayer() Character {
	return gs.player
}

// SetPlayer sets the player
func (gs *GameSession) SetPlayer(player Character) {
	gs.player = player
}

// GetLevel returns a copy of the level
func (gs *GameSession) GetLevel() Level {
	return gs.Level
}

// SetLevel sets the level
func (gs *GameSession) SetLevel(level Level) {
	gs.Level = level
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
	gs.mu.RLock()
	defer gs.mu.RUnlock()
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

	for i, enemy := range gs.Level.Enemies {
		if enemy.isVisible() {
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
	lastMap := gs.makeMap()
	gs.mu.Lock()
	gs.lastMap = lastMap
	gs.mu.Unlock()
	gs.drawer.DrawMap(lastMap)
}

func RefreshStats() {
	gs.drawer.DrawStats(gs.getStats())
}

func PlayerMove(dx, dy int) {
	if !gs.player.Sleep && gs.player.Move(dx, dy) {
		RefreshMap()
		RefreshStats()
		EnemiesMove()
	} else {
		gs.player.Sleep = false
	}
}

func EnemiesMove() {
	for _, enemy := range gs.Level.Enemies {
		NextStep(enemy)
		RefreshMap()
		RefreshStats()
	}
}

func (gs *GameSession) getStats() GameStats {
	player := GetPlayer()
	return GameStats{
		Level:   player.GetLevel(),
		Hits:    player.Health,
		HitsMax: player.MaxHealth,
		Str:     player.GetStrength(),
		Gold:    player.Gold,
		Armor:   player.Armor,
	}
}
