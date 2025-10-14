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

// NewGold создаёт предмет золото
func NewGold(amount uint) *Item {
	return &Item{
		Entity:  Entity{eType: data.Gold},
		Type:    data.Item,
		SubType: data.Gold,
		Value:   amount,
	}
}

// NewFood создаёт предмет еда
func NewFood(health uint) *Item {
	return &Item{
		Entity:      Entity{eType: data.Food},
		Type:        data.Item,
		SubType:     data.Food,
		HealthBonus: health,
	}
}

// NewHealthPotion создаёт зелье здоровья
func NewHealthPotion(maxHealthBonus uint) *Item {
	return &Item{
		Entity:         Entity{eType: data.HealthPotion},
		Type:           data.Item,
		SubType:        data.HealthPotion,
		MaxHealthBonus: maxHealthBonus,
	}
}

// NewStrengthPotion создаёт зелье силы
func NewStrengthPotion(strengthBonus uint) *Item {
	return &Item{
		Entity:        Entity{eType: data.StrengthPotion},
		Type:          data.Item,
		SubType:       data.StrengthPotion,
		StrengthBonus: strengthBonus,
	}
}

// NewDexterityPotion создает зелье ловкости
func NewDexterityPotion(dexterityBonus uint) *Item {
	return &Item{
		Entity:         Entity{eType: data.DexterityPotion},
		Type:           data.Item,
		SubType:        data.DexterityPotion,
		DexterityBonus: dexterityBonus,
	}
}

// NewHealthScript создаёт свиток здоровья
func NewHealthScript(maxHealthBonus uint) *Item {
	return &Item{
		Entity:         Entity{eType: data.HealthScript},
		Type:           data.Item,
		SubType:        data.HealthScript,
		MaxHealthBonus: maxHealthBonus,
	}
}

// NewStrengthScript создаёт свиток силы
func NewStrengthScript(strengthBonus uint) *Item {
	return &Item{
		Entity:        Entity{eType: data.StrengthScript},
		Type:          data.Item,
		SubType:       data.StrengthScript,
		StrengthBonus: strengthBonus,
	}
}

// NewDexterityScript создаёт свиток ловкости
func NewDexterityScript(dexterityBonus uint) *Item { //
	return &Item{
		Entity:         Entity{eType: data.DexterityScript},
		Type:           data.Item,
		SubType:        data.DexterityScript,
		DexterityBonus: dexterityBonus,
	}
}

// NewWeapon создаёт оружие
func NewWeapon(strengthBonus uint, value uint) *Item {
	return &Item{
		Entity:        Entity{eType: data.Weapon},
		Type:          data.Item,
		SubType:       data.Weapon,
		StrengthBonus: strengthBonus,
		Value:         value,
	}
}

// NewExit создаёт выход с уровня
func NewExit() *Item {
	return &Item{
		Entity:  Entity{eType: data.Exit},
		Type:    data.Item,
		SubType: data.Exit,
	}
}

type Weapon struct {
	Item
}
