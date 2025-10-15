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

// TryPickUpItem пытается подобрать предмет и положить в рюкзак.
func TryPickUpItem(player *Character, item *Item) bool {
	switch item.SubType {
	case data.Gold:
		player.Backpack.Gold += item.Value
		return true // сокровища всегда подбираются

	case data.Exit:
		return false // выход не подбирается

	case data.Food:
		if len(player.Backpack.Food) < data.MaxItemsPerType {
			player.Backpack.Food = append(player.Backpack.Food, *item)
			return true
		}

	case data.HealthPotion:
		if len(player.Backpack.HealthPotions) < data.MaxItemsPerType {
			player.Backpack.HealthPotions = append(player.Backpack.HealthPotions, *item)
			return true
		}

	case data.StrengthPotion:
		if len(player.Backpack.StrengthPotions) < data.MaxItemsPerType {
			player.Backpack.StrengthPotions = append(player.Backpack.StrengthPotions, *item)
			return true
		}

	case data.DexterityPotion:
		if len(player.Backpack.DexterityPotions) < data.MaxItemsPerType {
			player.Backpack.DexterityPotions = append(player.Backpack.DexterityPotions, *item)
			return true
		}

	case data.HealthScript:
		if len(player.Backpack.HealthScrolls) < data.MaxItemsPerType {
			player.Backpack.HealthScrolls = append(player.Backpack.HealthScrolls, *item)
			return true
		}

	case data.StrengthScript:
		if len(player.Backpack.StrengthScrolls) < data.MaxItemsPerType {
			player.Backpack.StrengthScrolls = append(player.Backpack.StrengthScrolls, *item)
			return true
		}

	case data.DexterityScript:
		if len(player.Backpack.DexterityScrolls) < data.MaxItemsPerType {
			player.Backpack.DexterityScrolls = append(player.Backpack.DexterityScrolls, *item)
			return true
		}

	case data.Weapon:
		if len(player.Backpack.Weapons) < data.MaxItemsPerType {
			player.Backpack.Weapons = append(player.Backpack.Weapons, *item)
			return true
		}
	}

	return false // рюкзак полон или предмет не поддерживается
}
