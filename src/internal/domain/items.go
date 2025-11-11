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
func (i *Item) catPickUpItem(arr []Item) bool {
	return len(arr) < 9
}

// находит тип предмета и проверяет, может ли он взять предмет
func (i *Item) findTypeItem(c *Character) (*[]Item, bool) {
	switch i.SubType {
	case 130:
		return nil, true
	case 131:
		return &c.Backpack.Foods, i.catPickUpItem(c.Backpack.Foods)
	case 132, 133, 134:
		return &c.Backpack.Potions, i.catPickUpItem(c.Backpack.Potions)
	case 135, 136, 137:
		return &c.Backpack.Scripts, i.catPickUpItem(c.Backpack.Scripts)
	case 138:
		return &c.Backpack.Weapons, i.catPickUpItem(c.Backpack.Weapons)
	default:
		return nil, false
	}
}

func (i *Item) deleteItem() {
	newItems := make([]Item, 0, len(gs.Level.Items))
	for _, item := range gs.Level.Items {
		if item != *i {
			newItems = append(newItems, item)
		}
	}
	gs.Level.Items = newItems
}

func (i *Item) PickUpItem(c *Character) {
	groupItems, okGroupItems := i.findTypeItem(c)
	if !okGroupItems {
		return
	}

	*groupItems = append(*groupItems, *i)

	i.deleteItem()
}

// func DropItem(groupItem *[]Item, i *Item) bool {
// 	coorPlayer := gs.Player.Entity.GetPosition()
// 	y := coorPlayer.Y - 1
// 	x := coorPlayer.X - 1

// 	for id_y := y; id_y <= y+2; id_y++ {
// 		for id_x := x; id_x <= x+2; id_x++ {
// 			if gs.LastMap[id_y][id_x]/data.ObjectTypeMask == data.FreeSpace {
// 				newItems := make([]Item, 0, len(*groupItem))

// 				for _, item := range *groupItem {
// 					if item != *i {
// 						newItems = append(newItems, item)
// 					}
// 				}

// 				*groupItem = newItems

// 				i.Entity.Location.X = id_x
// 				i.Entity.Location.Y = id_y

// 				gs.Level.Items = append(gs.Level.Items, *i)
// 				gs.LastMap[id_y][id_x] = (*i).SubType * data.ObjectTypeMask

// 				return true
// 			}
// 		}
// 	}

// 	return false
// }
func DropItem(groupItem *[]Item, i *Item) bool {
	if id_y, id_x, ok := findAroundFreeCell(); ok {
		newItems := make([]Item, 0, len(*groupItem))

		for _, item := range *groupItem {
			if item != *i {
				newItems = append(newItems, item)
			}
		}

		*groupItem = newItems

		dropSpecificItem(id_y, id_x, i)

		return true
	}

	return false
}

func dropSpecificItem(id_y, id_x int, i *Item) {
	i.Entity.Location.X = id_x
	i.Entity.Location.Y = id_y

	gs.Level.Items = append(gs.Level.Items, *i)
	gs.LastMap[id_y][id_x] = (*i).SubType * data.ObjectTypeMask
}

func findAroundFreeCell() (int, int, bool){
	coorPlayer := gs.Player.Entity.GetPosition()
	y := coorPlayer.Y - 1
	x := coorPlayer.X - 1

	for id_y := y; id_y <= y+2; id_y++ {
		for id_x := x; id_x <= x+2; id_x++ {
			if gs.LastMap[id_y][id_x]/data.ObjectTypeMask == data.FreeSpace {
				return id_y, id_x, true
			}
		}
	}

	return 0, 0, false
}


func (i *Item) UseItem(groupItem *[]Item) {
	gs.Player.Buff(i.HealthBonus, i.MaxHealthBonus, i.DexterityBonus, i.StrengthBonus)
	newItems := make([]Item, 0, len(*groupItem))

	if i.SubType == data.Weapon {
		if gs.Player.CurrentWeapon != nil {
			newItems = append(newItems, *gs.Player.CurrentWeapon)
		}

		gs.Player.CurrentWeapon = i
	}

	if i.SubType >= data.HealthPotion && i.SubType <= data.DexterityPotion {
		gs.Player.Buffs = append(gs.Player.Buffs, *i)
	}

	for _, item := range *groupItem {
		if item != *i {
			newItems = append(newItems, item)
		}
	}

	*groupItem = newItems
}

func ElixirTimeExpired() {
	if len(gs.Player.Buffs) == 0 {
		return
	}
	for i := len(gs.Player.Buffs) - 1; i >= 0; i-- {
		gs.Player.Buffs[i].TimeAction--

		if gs.Player.Buffs[i].TimeAction <= 0 {
			gs.Player.Debuff(
				gs.Player.Buffs[i].HealthBonus,
				gs.Player.Buffs[i].MaxHealthBonus,
				gs.Player.Buffs[i].DexterityBonus,
				gs.Player.Buffs[i].StrengthBonus,
			)
			gs.Player.Buffs = append(gs.Player.Buffs[:i], gs.Player.Buffs[i + 1:]...)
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
		TimeAction:  uint(randInt(50, 150)),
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
		TimeAction:  uint(randInt(50, 150)),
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
		TimeAction:  uint(randInt(50, 150)),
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
func NewWeapon(strengthBonus uint, value uint, location Coord) *Item {
	return &Item{
		Entity:        Entity{eType: data.Weapon, Location: location},
		Name:          "Weapon",
		Description:   data.WeaponText[randInt(0, len(data.WeaponText)-1)],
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
		kindItem := randInt(data.Food, data.Weapon)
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
	return &gs.Level.Items[gs.LastMap[y][x]%data.ObjectSubTypeMask]
}
