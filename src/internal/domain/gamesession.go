package domain

import (
	"context"
	"fmt"
	"rogue/internal/data"
	"sync"
)

var gs *GameSession

func Init(ctx context.Context, wg *sync.WaitGroup) {
	gs = NewGameSession()
	gs.GenerateLevel()
	wg.Add(1)
	go gs.generateMap(ctx, wg)
}

func NewGameSession() *GameSession {
	return &GameSession{
		player:     *newCharacter(),
		Level:      *newLevel(),
		mapChannel: make(chan GameMap),
	}
}

func GetMapChannel() chan GameMap {
	return gs.mapChannel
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

func (gs *GameSession) generateMap(ctx context.Context, wg *sync.WaitGroup) {
	defer wg.Done()
	for {
		newMap := gs.makeMap()
		gs.currentMap = newMap // ← сохраняем копию

		select {
		case gs.mapChannel <- newMap:
		case <-ctx.Done():
			close(gs.mapChannel)
			return
		}
	}
}

func (gs *GameSession) makeMap() GameMap {
	var gamemap GameMap

	for n, r := range gs.Level.Rooms {

		for i := r.TopLeft.X; i <= r.BottomRight.X; i++ {
			for j := r.TopLeft.Y; j <= r.BottomRight.Y; j++ {
				if i >= data.GameWidth || j >= data.GameHeight {
					fmt.Errorf("неправильные координаты комнаты номер %d : %d %d", n, i, j)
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
				fmt.Errorf("неправильные координаты коридора %d %d", a.X, a.Y)
			} else if gamemap[a.Y][a.X] != 0 {
				gamemap[a.Y][a.X] = data.Door * data.ObjectSubTypeMask
			} else {
				gamemap[a.Y][a.X] = data.Corridor*data.ObjectSubTypeMask + n
			}
		}
	}

	for i, n := range gs.Level.Enemies {
		gamemap[n.Location.Y][n.Location.X] = n.GetType()*data.ObjectSubTypeMask + i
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
