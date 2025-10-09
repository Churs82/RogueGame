package presenter

import (
	"rogue/internal/domain"
)

func PlayerMove(x, y int) {
	domain.PlayerMove(x, y)
}
