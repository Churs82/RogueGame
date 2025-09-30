package domain

import (
	"rogue/internal/data"
)

type Gold struct {
	Item
}

func NewGold(value uint) *Gold {
	return &Gold{Item{Entity: Entity{eType: data.Gold}, Value: uint(value)}}
}
