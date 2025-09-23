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
	ch := make(chan GameMap)
	return &GameSession{
		Level:      *initField(),
		Player:     *newCharacter(),
		mapChannel: ch,
	}

}

func GetMapChannel() chan GameMap {
	return gs.mapChannel
}

func GetPlayer() *Character {
	return &gs.Player
}

func (gs *GameSession) GetLevel() *Level {
	return &gs.Level
}

func (gs *GameSession) GetRoom(index int) *Room {
	return &gs.Level.Rooms[index]
}

func (gs *GameSession) GenerateLevel() {
	gs.Level = *initField()
}

func (gs *GameSession) generateMap(ctx context.Context, wg *sync.WaitGroup) {
	defer wg.Done()
	for {
		select {
		case gs.mapChannel <- gs.makeMap():
		case <-ctx.Done():
			close(gs.mapChannel)
			return
		}
	}

}

func (gs *GameSession) makeMap() GameMap {
	var gamemap GameMap
	for _, c := range gs.Level.Connections {
		for _, a := range c.Area {
			if a.X >= data.GameWidth || a.Y >= data.GameHeight {
				fmt.Errorf("неправильные координаты коридора %d %d", a.X, a.Y)
			} else {
				gamemap[a.Y][a.X] = data.Corridor
			}
		}
	}

	for n, r := range gs.Level.Rooms {
		for i := r.TopLeft.X; i <= r.BottomRight.X; i++ {
			for j := r.TopLeft.Y; j <= r.BottomRight.Y; j++ {
				if i >= data.GameWidth || j >= data.GameHeight {
					fmt.Errorf("неправильные координаты комнаты номер %d : %d %d", n, i, j)
				} else {
					gamemap[j][i] = data.EmptyRoom
				}
			}
		}
	}
	for i, n := range gs.Level.Enemies {
		gamemap[n.Location.Y][n.Location.X] = n.GetType()*data.ObjectSubTypeMask + i
	}

	for i, n := range gs.Level.Items {
		gamemap[n.Location.Y][n.Location.X] = n.GetType()*data.ObjectSubTypeMask + i
	}

	gamemap[gs.Player.Location.Y][gs.Player.Location.X] = data.Player

	return gamemap

}
