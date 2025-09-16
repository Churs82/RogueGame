package domain

import (
	"context"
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

func (gs *GameSession) GetPlayer() *Character {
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
				gamemap[a.X][a.Y] = 1
			}
		}

	for _, r := range gs.Level.Rooms {
			for i := r.TopLeft.X; i <= r.BottomRight.X; i++ {
				for j := r.TopLeft.Y; j <= r.BottomRight.Y; j++ {
					gamemap[i][j] = 2
				}
			}
		}
	return gamemap

}
