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

func (i *Item) GetName() string {
	return i.Name
}

func (i *Item) GetType() int {
	return i.SubType
}

func (i *Item) CatPickUpItem() bool {
	return false
}


type Gold struct {
	Item
}

// NewGold создаёт предмет золото
func NewGold(amount uint, location Coord) *Item {
	return &Item{
		Entity:  Entity{eType: data.Gold, Location: location,},
		Type:    data.Item,
		SubType: data.Gold,
		Value:   amount,
	}
}

// NewFood создаёт предмет еда
func NewFood(health uint, location Coord) *Item {
	return &Item{
		Entity:      Entity{eType: data.Food, Location: location,},
		Type:        data.Item,
		SubType:     data.Food,
		HealthBonus: health,
	}
}

// NewHealthPotion создаёт зелье здоровья
func NewHealthPotion(maxHealthBonus uint, location Coord) *Item {
	return &Item{
		Entity:         Entity{eType: data.HealthPotion, Location: location,},
		Type:           data.Item,
		SubType:        data.HealthPotion,
		MaxHealthBonus: maxHealthBonus,
	}
}

// NewStrengthPotion создаёт зелье силы
func NewStrengthPotion(strengthBonus uint, location Coord) *Item {
	return &Item{
		Entity:        Entity{eType: data.StrengthPotion, Location: location,},
		Type:          data.Item,
		SubType:       data.StrengthPotion,
		StrengthBonus: strengthBonus,
	}
}

// NewDexterityPotion создает зелье ловкости
func NewDexterityPotion(dexterityBonus uint, location Coord) *Item {
	return &Item{
		Entity:         Entity{eType: data.DexterityPotion, Location: location,},
		Type:           data.Item,
		SubType:        data.DexterityPotion,
		DexterityBonus: dexterityBonus,
	}
}

// NewHealthScript создаёт свиток здоровья
func NewHealthScript(maxHealthBonus uint, location Coord) *Item {
	return &Item{
		Entity:         Entity{eType: data.HealthScript, Location: location,},
		Type:           data.Item,
		SubType:        data.HealthScript,
		MaxHealthBonus: maxHealthBonus,
	}
}

// NewStrengthScript создаёт свиток силы
func NewStrengthScript(strengthBonus uint, location Coord) *Item {
	return &Item{
		Entity:        Entity{eType: data.StrengthScript, Location: location,},
		Type:          data.Item,
		SubType:       data.StrengthScript,
		StrengthBonus: strengthBonus,
	}
}

// NewDexterityScript создаёт свиток ловкости
func NewDexterityScript(dexterityBonus uint, location Coord) *Item { //
	return &Item{
		Entity:         Entity{eType: data.DexterityScript, Location: location,},
		Type:           data.Item,
		SubType:        data.DexterityScript,
		DexterityBonus: dexterityBonus,
	}
}

// NewWeapon создаёт оружие
func NewWeapon(strengthBonus uint, value uint, location Coord) *Item {
	return &Item{
		Entity:        Entity{eType: data.Weapon, Location: location,},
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

func generateItems(room Room, itemArr []Item) []Item {
	var numberEnemys int

	numberEnemys = randInt(0, 1)
	if numberEnemys == 1 {
		numberEnemys = randInt(1, 3)
	}


	for j := 0; j < numberEnemys; j++ {
		kindItem := randInt(data.Gold, data.Weapon)
		location := getCoord(room)
		item := newItem(kindItem, location)
		itemArr = append(itemArr, *item)
	}

	return itemArr
}

func newItem(kindItem int, location Coord) *Item {
	switch kindItem {
	case data.Gold:
		return NewGold(uint(randInt(1, 10)), location)
	case data.Food:
		return NewFood(uint(randInt(1, 10)), location)
	case data.HealthPotion:
		return NewHealthPotion(uint(randInt(1, 10)), location)
	case data.StrengthPotion:
		return NewStrengthPotion(uint(randInt(1, 10)), location)
	case data.DexterityPotion:
		return NewDexterityPotion(uint(randInt(1, 10)), location)
	case data.HealthScript:
		return NewHealthScript(uint(randInt(1, 10)), location)
	case data.StrengthScript:
		return NewStrengthScript(uint(randInt(1, 10)), location)
	case data.DexterityScript:
		return NewDexterityScript(uint(randInt(1, 10)), location)
	case data.Weapon:
		return NewWeapon(uint(randInt(1, 10)), uint(randInt(1, 10)), location)
	default:
		return NewGold(uint(randInt(1, 10)), location)
	}
}



func findItem(x, y int) *Item {
	return &gs.Level.Items[gs.lastMap[y][x]%data.ObjectSubTypeMask]
}
