package domain

var gs *GameSession

func Init() {
	gs = NewGameSession()
	gs.GenerateLevel()
	go gs.generateMap()
}

func NewGameSession() *GameSession {
	ch := make(chan<- GameMap)
	return &GameSession{
		Level:      *newLevel(),
		Player:     *newCharacter(),
		mapChannel: ch,
	}

}

func GetMapChannel() chan<- GameMap {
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
	//Generator logic here
}

func (gs *GameSession) generateMap() {
	for {
		var gamemap GameMap
		for _, c := range gs.Level.Connections {
			for _, a := range c.Area {
				gamemap[a.X][a.Y] = 1
			}
		}

		for _, r := range gs.Level.Rooms {
			for i := r.TopLeft.X; i <= r.BottomRight.X; i++ {
				for j := r.TopLeft.Y; j <= r.BottomRight.Y; j++ {
					gamemap[i][j] = 1
				}
			}
		}
		gs.mapChannel <- gamemap
	}
}
