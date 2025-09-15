package domain

import (
	"rogue/internal/data"
)

func newGameSession() *data.GameSession {
	return &data.GameSession{
		Level: *NewLevel(),
		Player: *newCharacter(),
	}
}

func Init() {
	data.GS = newGameSession()
}