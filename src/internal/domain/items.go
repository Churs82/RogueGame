package domain

import (
	"rogue/internal/data"
)

type Gold struct {
	Item
}

func NewGold(value uint) *Gold {
	return &Gold{Item{myType: data.Gold, Value: uint(value)}}
}