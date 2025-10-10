package domain

import (
	"fmt"
	"rogue/internal/data"
)

type TEnemyMove func(*Enemy)

type IEnemy interface {
	GetType() int
	GetPosition() Coord
	NextStep()
	chasing()
}

func (e *Enemy) NextStep() {
	// Условие, при котором будет выбрано движение для врага, преследовать или рандомно перемещаться
	// rand := randInt(0, 1)
	if true {
		e.behavior(e)
		distance := BFSDistance(gs.makeMap(), e.Location, gs.player.Location)
		if distance > -1 {
			gs.drawer.DrawMessage(fmt.Sprintf("Distance: %d", distance))
		}
	} else {
		e.chasing()
	}
}

func (e *Enemy) chasing() {
	newX := e.Location.X + randInt(-1, 1)
	newY := e.Location.Y + randInt(-1, 1)

	if coor, ok := commonMoveSpecificPlace(newX, newY); ok {
		e.Location = coor
	}
}

func stepZigZag(e *Enemy) {
	newX := e.Location.X + randInt(-1, 1)
	newY := e.Location.Y + randInt(-1, 1)

	if coor, ok := commonMoveSpecificPlace(newX, newY); ok {
		e.Location = coor
	}
}

func stepPukiPuki(e *Enemy) {
	e.Location.Y--
}

// ==================  Zombie  ==================
type Zombie struct {
	Enemy
}

func ContructZombie(location Coord) *Zombie {
	return &Zombie{
		Enemy: Enemy{
			Entity: Entity{
				eType:    120,
				Location: location,
			},
			Health:    75,
			Dexterity: 50,
			Strength:  75,
			Hostility: 75,
			behavior:  stepZigZag,
		},
	}
}

// ==================  Vampire  ==================
type Vampire struct {
	Enemy
}

func ContructVampire(location Coord) *Vampire {
	return &Vampire{
		Enemy: Enemy{
			Entity: Entity{
				eType:    121,
				Location: location,
			},
			Health:    75,
			Dexterity: 75,
			Strength:  75,
			Hostility: 100,
			behavior:  stepZigZag,
		},
	}
}

// ==================  Ghost  ==================
type Ghost struct {
	Enemy
}

func ContructGhost(location Coord) *Ghost {
	return &Ghost{
		Enemy: Enemy{
			Entity: Entity{
				eType:    122,
				Location: location,
			},
			Health:    50,
			Dexterity: 75,
			Strength:  50,
			Hostility: 50,
			behavior:  stepZigZag,
		},
	}
}

// ==================  Ogre  ==================
type Ogre struct {
	Enemy
}

func ContructOgre(location Coord) *Ogre {
	return &Ogre{
		Enemy: Enemy{
			Entity: Entity{
				eType:    123,
				Location: location,
			},
			Health:    100,
			Dexterity: 50,
			Strength:  100,
			Hostility: 75,
			behavior:  stepZigZag,
		},
	}
}

// ==================  Snake  ==================
type Snake struct {
	Enemy
}

func ContructSnake(location Coord) *Snake {
	return &Snake{
		Enemy: Enemy{
			Entity: Entity{
				eType:    124,
				Location: location,
			},
			Health:    50,
			Dexterity: 100,
			Strength:  50,
			Hostility: 100,
			behavior:  stepZigZag,
		},
	}
}

func getCoord(room Room) Coord {

	// ToDo добавить проверки на занятость клетки
	x := randInt(room.TopLeft.X, room.BottomRight.X)
	y := randInt(room.TopLeft.Y, room.BottomRight.Y)
	pos := Coord{X: x, Y: y}

	return pos
}

func generateEnemy(room Room, enemyArr []interface{}) []interface{} {
	var numberEnemys int
	if room.getSize() <= 6 {
		numberEnemys = 0
	} else if room.getSize() <= 10 {
		numberEnemys = 1
	} else {
		numberEnemys = randInt(1, 3) //ToDo + numberLevel * level.getSizeRoom(i) / 200
	}

	for j := 0; j < numberEnemys; j++ {
		kindEnemy := randInt(data.Zombie, data.Snake)
		location := getCoord(room)
		enemy := newEnemy(kindEnemy, location)
		enemyArr = append(enemyArr, enemy)
	}
	return enemyArr
}

func newEnemy(kindEnemy int, location Coord) IEnemy {
	switch kindEnemy {
	case 120:
		return ContructZombie(location)
	case 121:
		return ContructVampire(location)
	case 122:
		return ContructGhost(location)
	case 123:
		return ContructOgre(location)
	case 124:
		return ContructSnake(location)
	default:
		return ContructZombie(location)
	}
}
