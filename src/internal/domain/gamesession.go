package domain

func NewGameSession() *GameSession {
	return &GameSession{
		Level: *newLevel(),
		Player: *newCharacter(),
	}
	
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