package domain

import (
	"rogue/internal/data"
)

type Item struct {
	Entity
	Type    int
	SubType int

	HealthBonus    uint //+HP временно (еда)
	MaxHealthBonus uint // увеличивает MaxHealth
	DexterityBonus uint // +ловкость
	StrengthBonus  uint // +силу (оружие, зелья, свитки)
	Value          uint // стоимтость золота и сокровища
}

func NewGold(amount uint) *Item { // создаёт предмет золото
	return &Item{
		Entity:  Entity{eType: data.Gold},
		Type:    data.Item,
		SubType: data.Gold,
		Value:   amount,
	}
}

func NewFood(health uint) *Item { //создаёт предмет еда
	return &Item{
		Entity:      Entity{eType: data.Food},
		Type:        data.Item,
		SubType:     data.Food,
		HealthBonus: health,
	}
}

func NewHealthPotion(maxHealthBonus uint) *Item { //создаёт зелье здоровья
	return &Item{
		Entity:         Entity{eType: data.HealthPotion},
		Type:           data.Item,
		SubType:        data.HealthPotion,
		MaxHealthBonus: maxHealthBonus,
	}
}

func NewStrengthPotion(strengthBonus uint) *Item { // создаёт зелье силы
	return &Item{
		Entity:        Entity{eType: data.StrengthPotion},
		Type:          data.Item,
		SubType:       data.StrengthPotion,
		StrengthBonus: strengthBonus,
	}
}

func NewDexterityPotion(dexterityBonus uint) *Item { // создает зелье ловкости
	return &Item{
		Entity:         Entity{eType: data.DexterityPotion},
		Type:           data.Item,
		SubType:        data.DexterityPotion,
		DexterityBonus: dexterityBonus,
	}
}

func NewHealthScript(maxHealthBonus uint) *Item { //создаёт свиток здоровья
	return &Item{
		Entity:         Entity{eType: data.HealthScript},
		Type:           data.Item,
		SubType:        data.HealthScript,
		MaxHealthBonus: maxHealthBonus,
	}
}

func NewStrengthScript(strengthBonus uint) *Item { // создаёт свиток силы
	return &Item{
		Entity:        Entity{eType: data.StrengthScript},
		Type:          data.Item,
		SubType:       data.StrengthScript,
		StrengthBonus: strengthBonus,
	}
}

func NewDexterityScript(dexterityBonus uint) *Item { // создаёт свиток ловкости
	return &Item{
		Entity:         Entity{eType: data.DexterityScript},
		Type:           data.Item,
		SubType:        data.DexterityScript,
		DexterityBonus: dexterityBonus,
	}
}

func NewWeapon(strengthBonus uint, value uint) *Item { // создаёт оружие
	return &Item{
		Entity:        Entity{eType: data.Weapon},
		Type:          data.Item,
		SubType:       data.Weapon,
		StrengthBonus: strengthBonus,
		Value:         value,
	}
}

func NewExit() *Item { //создаёт выход с уровня
	return &Item{
		Entity:  Entity{eType: data.Exit},
		Type:    data.Item,
		SubType: data.Exit,
	}
}

type Weapon struct {
	Item
}
