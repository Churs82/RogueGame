package data

import (
	"rogue/internal/domain"
)



type GameSessionRepository interface {
	GenerateLevel()
	GetPlayer() *domain.Character
	GetRoom(index int) *domain.Room
}

var GS GameSessionRepository 

func Init() {
	GS = domain.NewGameSession()
}