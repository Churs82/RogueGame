package domain

import (
	"rogue/internal/data"
)

type Item struct {
	Entity
	Type        int
	SubType     int
	Name        string
	Description string

	HealthBonus    uint //+HP временно (еда)
	MaxHealthBonus uint // увеличивает MaxHealth
	DexterityBonus uint // +ловкость
	StrengthBonus  uint // +силу (оружие, зелья, свитки)
	Value          uint // стоимтость золота и сокровища
	TimeAction     uint
}

func (i *Item) GetName() string {
	return i.Name
}

func (i *Item) GetType() int {
	return i.SubType
}

// проверка на вместимость в рюкзак
func (i *Item) canPickUp() (arr *[]Item, ok bool) {
	if arr, ok = i.getStore(); ok && arr != nil {
		ok = len(*arr) < 9
	}
	return arr, ok
}

// находит тип предмета
func (i *Item) getStore() (*[]Item, bool) {
	switch i.SubType {
	case data.Gold:
		return nil, true
	case data.Food:
		return &GetPlayer().Backpack.Foods, true
	case data.HealthPotion, data.DexterityPotion, data.StrengthPotion:
		return &GetPlayer().Backpack.Potions, true
	case data.HealthScript, data.DexterityScript, data.StrengthScript:
		return &GetPlayer().Backpack.Scripts, true
	case data.Weapon:
		return &GetPlayer().Backpack.Weapons, true
	default:
		return nil, false
	}
}

func (i *Item) deleteFromItems() {
	gs.Level.Items = DeleteFromSliceByIndex(gs.Level.Items, gs.LastMap[i.Location.Y][i.Location.X]%data.ObjectSubTypeMask)
	gs.LastMap = gs.makeMap()
}

func (i *Item) PickUp(c *Character) {
	if groupItems, ok := i.canPickUp(); ok {
		*groupItems = append(*groupItems, *i)
		i.deleteFromItems()
	}
}

func (i *Item) Drop() bool {
	coorPlayer := GetPlayer().GetPosition()
	y := coorPlayer.Y - 1
	x := coorPlayer.X - 1

	availability := []Coord{}
	for id_y := y; id_y <= y+2; id_y++ {
		for id_x := x; id_x <= x+2; id_x++ {
			if gs.LastMap[id_y][id_x]/data.ObjectTypeMask == data.FreeSpace || gs.LastMap[id_y][id_x]/data.ObjectTypeMask == data.Enemy || gs.LastMap[id_y][id_x]/data.ObjectTypeMask == data.Item {
				availability = append(availability, Coord{X: id_x, Y: id_y})
			}
		}
	}
	if len(availability) > 0 {
		i.Location = availability[randInt(0, len(availability)-1)]
		gs.Level.Items = append(gs.Level.Items, *i)
		gs.LastMap = gs.makeMap()
		return true
	}
	return false
}

func (i *Item) DropFromBP(index int) (ok bool) {
	if ok = i.Drop(); ok {
		if groupItem, ok := i.getStore(); ok && groupItem != nil {
			*groupItem = DeleteFromSliceByIndex(*groupItem, index)
		}

	}
	return
}

func (i *Item) Use() {
	switch i.GetType() {
	case data.HealthPotion, data.StrengthPotion, data.DexterityPotion:
		gs.Player.Buff(i.HealthBonus, i.MaxHealthBonus, i.DexterityBonus, i.StrengthBonus)
		gs.Player.Buffs = append(gs.Player.Buffs, *i)
		gs.Player.ElixirsDrunk++
	case data.HealthScript, data.DexterityScript, data.StrengthScript:
		gs.Player.Buff(i.HealthBonus, i.MaxHealthBonus, i.DexterityBonus, i.StrengthBonus)
		gs.Player.SpellsRead++
	case data.Food:
		gs.Player.Buff(i.HealthBonus, i.MaxHealthBonus, i.DexterityBonus, i.StrengthBonus)
		gs.Player.FoodEaten++
	case data.Weapon:
		if gs.Player.CurrentWeapon.Value == 0 || gs.Player.CurrentWeapon.Drop() {
			gs.Player.CurrentWeapon = *i
		}
	default:
		gs.Player.Buff(i.HealthBonus, i.MaxHealthBonus, i.DexterityBonus, i.StrengthBonus)
	}
}

func (i *Item) UseFromBP(index int) {
	i.Use()
	if groupItem, ok := i.getStore(); ok && groupItem != nil {
		*groupItem = DeleteFromSliceByIndex(*groupItem, index)
	}

	RefreshStats()
}

func ElixirTimeExpired() {
	if len(gs.Player.Buffs) == 0 {
		return
	}
	for i := len(gs.Player.Buffs) - 1; i >= 0; i-- {
		if gs.Player.Buffs[i].TimeAction <= 0 {
			gs.Player.Debuff(
				gs.Player.Buffs[i].HealthBonus,
				gs.Player.Buffs[i].MaxHealthBonus,
				gs.Player.Buffs[i].DexterityBonus,
				gs.Player.Buffs[i].StrengthBonus,
			)
			gs.Player.Buffs = append(gs.Player.Buffs[:i], gs.Player.Buffs[i+1:]...)
		} else {
			gs.Player.Buffs[i].TimeAction--
		}
	}
}

type Gold struct {
	Item
}

// NewGold создаёт предмет золото
func NewGold(amount uint, location Coord) *Item {
	return &Item{
		Entity:  Entity{eType: data.Gold, Location: location},
		Name:    "gold",
		Type:    data.Item,
		SubType: data.Gold,
		Value:   amount,
	}
}

// NewFood создаёт предмет еда
func NewFood(health uint, location Coord) *Item {
	return &Item{
		Entity:      Entity{eType: data.Food, Location: location},
		Name:        "food",
		Description: data.FoodText[randInt(0, len(data.FoodText)-1)],
		Type:        data.Item,
		SubType:     data.Food,
		HealthBonus: health,
	}
}

// NewHealthPotion создаёт зелье здоровья
func NewHealthPotion(maxHealthBonus uint, location Coord) *Item {
	return &Item{
		Entity:         Entity{eType: data.HealthPotion, Location: location},
		Name:           "Health Potion",
		Description:    data.HealthPotionText[randInt(0, len(data.HealthPotionText)-1)],
		Type:           data.Item,
		SubType:        data.HealthPotion,
		MaxHealthBonus: maxHealthBonus,
		TimeAction:     uint(randInt(50, 150)),
	}
}

// NewStrengthPotion создаёт зелье силы
func NewStrengthPotion(strengthBonus uint, location Coord) *Item {
	return &Item{
		Entity:        Entity{eType: data.StrengthPotion, Location: location},
		Name:          "Strength Potion",
		Description:   data.StrengthPotionText[randInt(0, len(data.StrengthPotionText)-1)],
		Type:          data.Item,
		SubType:       data.StrengthPotion,
		StrengthBonus: strengthBonus,
		TimeAction:    uint(randInt(50, 150)),
	}
}

// NewDexterityPotion создает зелье ловкости
func NewDexterityPotion(dexterityBonus uint, location Coord) *Item {
	return &Item{
		Entity:         Entity{eType: data.DexterityPotion, Location: location},
		Name:           "Dexterity Potion",
		Description:    data.DexterityPotionText[randInt(0, len(data.DexterityPotionText)-1)],
		Type:           data.Item,
		SubType:        data.DexterityPotion,
		DexterityBonus: dexterityBonus,
		TimeAction:     uint(randInt(50, 150)),
	}
}

// NewHealthScript создаёт свиток здоровья
func NewHealthScript(maxHealthBonus uint, location Coord) *Item {
	return &Item{
		Entity:         Entity{eType: data.HealthScript, Location: location},
		Name:           "Health Script",
		Description:    data.HealthScriptText[randInt(0, len(data.HealthScriptText)-1)],
		Type:           data.Item,
		SubType:        data.HealthScript,
		MaxHealthBonus: maxHealthBonus,
	}
}

// NewStrengthScript создаёт свиток силы
func NewStrengthScript(strengthBonus uint, location Coord) *Item {
	return &Item{
		Entity:        Entity{eType: data.StrengthScript, Location: location},
		Name:          "Strength Script",
		Description:   data.StrengthScriptText[randInt(0, len(data.StrengthScriptText)-1)],
		Type:          data.Item,
		SubType:       data.StrengthScript,
		StrengthBonus: strengthBonus,
	}
}

// NewDexterityScript создаёт свиток ловкости
func NewDexterityScript(dexterityBonus uint, location Coord) *Item { //
	return &Item{
		Entity:         Entity{eType: data.DexterityScript, Location: location},
		Name:           "Dexterity Script",
		Description:    data.DexterityScriptText[randInt(0, len(data.DexterityScriptText)-1)],
		Type:           data.Item,
		SubType:        data.DexterityScript,
		DexterityBonus: dexterityBonus,
	}
}

// NewWeapon создаёт оружие
func NewWeapon(value uint, location Coord) *Item {
	return &Item{
		Entity:      Entity{eType: data.Weapon, Location: location},
		Name:        "Weapon",
		Description: data.WeaponText[randInt(0, len(data.WeaponText)-1)],
		Type:        data.Item,
		SubType:     data.Weapon,
		Value:       value,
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

func generateItems(room Room, itemArr []Item) []Item {
	var numberEnemys int

	numberEnemys = randInt(0, 1)
	if numberEnemys == 1 {
		numberEnemys = randInt(1, 3)
	}

	for j := 0; j < numberEnemys; j++ {
		kindItem := randInt(data.Food, data.Weapon)
		location := getCoord(room)
		item := NewItem(kindItem, location)
		itemArr = append(itemArr, *item)
	}

	return itemArr
}

func NewItem(kindItem int, location Coord) *Item {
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
		return NewWeapon(uint(randInt(1, 10)), location)
	default:
		return NewGold(uint(randInt(1, 10)), location)
	}
}

func findItem(x, y int) *Item {
	return &gs.Level.Items[gs.LastMap[y][x]%data.ObjectSubTypeMask]
}
