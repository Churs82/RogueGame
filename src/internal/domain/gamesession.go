package domain

import (
	"fmt"
	"rogue/internal/data"
	"sync"
)

type GameSession struct {
	Level         Level
	Player        Character
	drawer        Drawer
	LastMap       GameMap
	mu            sync.RWMutex
	saver         Saver
	leaderboard   LeaderboardManager
	ExploredRooms map[int]bool
	ExploredMap   [][]bool
	FoggedMap     GameMap
	DataForSave   []byte
}

var gs *GameSession

func gameBalance() {
	if gs.Player.Health < 35 {
		for _, e := range gs.Level.Enemies {
			e.SetHealth(data.LowDifficulty)
			e.SetDexterity(data.LowDifficulty)
		}
		gs.Level.Complexity = data.LowDifficulty
		for _, r := range gs.Level.Rooms {
			if x := randInt(0, 1); x == 1 {
				item := NewItem(data.HealthPotion, getCoord(r))
				gs.Level.Items = append(gs.Level.Items, *item)
			}
		}
	} else if gs.Player.Health > 80 {
		for _, e := range gs.Level.Enemies {
			e.SetHealth(data.HighDifficulty)
			e.SetDexterity(data.HighDifficulty)
		}
	}
}

type Saver interface {
	SaveGame() []byte
	LoadGame(gs *GameSession) error
}

type LeaderboardManager interface {
	AddPlayerToLeaderboard(player *Character)
}

func Init(drawer Drawer, save Saver, leaderboard LeaderboardManager) {
	gs = NewGameSession(drawer, save, leaderboard)
	gs.GenerateLevel()
	gs.Level.NumberLvl = 1
}

func InitFromJSON(drawer Drawer, save Saver, leaderboard LeaderboardManager) {
	gs = NewGameSession(drawer, save, leaderboard)
	if err := gs.saver.LoadGame(gs); err != nil {
		gs.GenerateLevel()
	}
}

func GenerateNextLvl() {
	lvl := gs.Level.NumberLvl + 1
	gs.Level = *newLevel()
	gs.Level.NumberLvl = lvl

	// Check if player reached level 22 and add to leaderboard
	if gs.Level.NumberLvl >= 22 {
		// Add player to leaderboard when they reach level 22
		CheckGameOverAndAddToLeaderboard()

		// Show message and end the game
		gs.drawer.DrawMessage(fmt.Sprintf("Congratulations %s! You reached level 22 with %d gold!", GetPlayer().Name, gs.Player.Gold))
		gs.drawer.WaitForSpace()
		gs.drawer.Close()
		return
	}

	gs.GenerateLevel()
	gs.initExploredMap()
	gs.initFoggedMap()
	gs.ExploredRooms = make(map[int]bool)
	gameBalance()
	RefreshMap()
	gs.drawer.DrawMessage(fmt.Sprintf("%s, Welcome to the level %d !", GetPlayer().Name, gs.Level.NumberLvl))
	RefreshStats()
}

func End() {
}

func NewGameSession(drawer Drawer, save Saver, leaderboard LeaderboardManager) *GameSession {
	gs := &GameSession{
		Player:        *newCharacter(),
		Level:         *newLevel(),
		drawer:        drawer,
		mu:            sync.RWMutex{},
		saver:         save,
		leaderboard:   leaderboard,
		ExploredRooms: make(map[int]bool),
	}

	gs.initExploredMap()
	gs.initFoggedMap()

	return gs
}

type Drawer interface {
	DrawMap(GameMap)
	DrawStats(GameStats)
	DrawMessage(string)
	WaitForSpace()
	Close()
	NavigateInventory(store *Backpack)
}

func GetPlayer() *Character {
	return &gs.Player
}

func (g *GameSession) initFoggedMap() {
	for y := 0; y < data.GameHeight; y++ {
		for x := 0; x < data.GameWidth; x++ {
			g.FoggedMap[y][x] = data.Fog * data.ObjectSubTypeMask
		}
	}
}

func (g *GameSession) initExploredMap() {
	g.ExploredMap = make([][]bool, data.GameHeight)
	for i := range g.ExploredMap {
		g.ExploredMap[i] = make([]bool, data.GameWidth)
	}
}

func GetLevel() *Level {
	return &gs.Level
}

func GetRoom(index int) *Room {
	return &gs.Level.Rooms[index]
}

func (g *GameSession) GenerateLevel() {
	g.Level.initField()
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

	for i, n := range gs.Level.Items {
		gamemap[n.Location.Y][n.Location.X] = n.GetType()*data.ObjectSubTypeMask + i
	}

	for i, enemy := range gs.Level.Enemies {
		if enemy.isVisible() {
			pos := enemy.GetPosition()
			gamemap[pos.Y][pos.X] = enemy.GetType()*data.ObjectSubTypeMask + i
		}
	}

	gamemap[gs.Player.Location.Y][gs.Player.Location.X] = data.Player * data.ObjectSubTypeMask
	gamemap[gs.Level.Exit.Location.Y][gs.Level.Exit.Location.X] = data.Exit * data.ObjectSubTypeMask

	return gamemap
}

func GetGameSession() *GameSession {
	return gs
}

// Без тумана войны
// func RefreshMap() {
// 	lastMap := gs.makeMap()
// 	gs.mu.Lock()
// 	gs.LastMap = lastMap
// 	gs.mu.Unlock()
// 	gs.drawer.DrawMap(lastMap)
// }

func RefreshMap() {
	lastMap := gs.makeMap()
	gs.mu.Lock()
	gs.LastMap = lastMap
	gs.applyFogOfWar()
	gs.mu.Unlock()
	gs.drawer.DrawMap(gs.FoggedMap)
}

func RefreshStats() {
	gs.drawer.DrawStats(gs.getStats())
}

func PlayerMove(dx, dy int) {
	if !gs.Player.Sleep {
		if gs.Player.Move(dx, dy) {
			RefreshMap()
			RefreshStats()
			EnemiesMove()
		}
	} else {
		gs.Player.Sleep = false
		EnemiesMove()
	}
	gs.DataForSave = gs.saver.SaveGame()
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
		Dex:     player.Dexterity,
		WpnStr:  player.CurrentWeapon.Value,
	}
}

// CheckGameOverAndAddToLeaderboard checks if the player died or reached level 22 and adds them to the leaderboard
func CheckGameOverAndAddToLeaderboard() {
	player := GetPlayer()

	// Check if player should be added to leaderboard (died or reached level 22)
	if player.GetHealth() <= 0 || player.GetLevel() >= 22 {
		if gs.leaderboard != nil {
			gs.leaderboard.AddPlayerToLeaderboard(player)
		}
	}
}
