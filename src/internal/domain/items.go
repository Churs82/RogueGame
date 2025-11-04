package domain

import (
	"rogue/internal/data"
)

func (i *Item) GetName() string {
	return i.Name
}

type Gold struct {
	Item
}

func NewGold(value uint) *Gold {
	return &Gold{Item{Entity: Entity{eType: data.Gold}, Value: uint(value)}}
}

type Weapon struct {
	Item
}
