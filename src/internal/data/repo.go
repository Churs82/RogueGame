package data

import (
	"rogue/internal/domain")

var GS *domain.GameSession 

func Init() {
	GS = domain.NewGameSession()
}