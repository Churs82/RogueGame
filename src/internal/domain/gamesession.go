package domain


func NewGameSession() *GameSession {
	return &GameSession{
		Level: *newLevel(),
		Player: *newCharacter(),
	}
}

