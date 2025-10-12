package domain

import (
	"rogue/internal/data"
)

type Enemy struct {
	Entity
	Name      string
	Health    uint
	Dexterity uint
	Strength  uint
	Hostility uint
	behavior  TEnemyMove
}

func (e *Enemy) GetName() string {
	return e.Name
}

type TEnemyMove func(*Enemy)

type IEnemy interface {
	GetType() int
	GetPosition() Coord
	NextStep()
	chasing()
	GetName() string
}

func (e *Enemy) NextStep() {
	// Условие, при котором будет выбрано движение для врага, преследовать или рандомно перемещаться
	// rand := randInt(0, 1)
	distance, err := BFSDistance(gs.lastMap, e.GetPosition(), gs.player.Location)
	if !err && distance <= e.Hostility {
		//gs.drawer.DrawMessage(fmt.Sprintf("%s saw you! Distance: %d", e.GetName(), distance))
		e.chasing()
	} else {
		e.behavior(e)
	}
}

func (e *Enemy) chasing() {
	newX := e.Location.X
	newY := e.Location.Y
	_, ok := commonMoveSpecificPlace(gs.player.GetLocation().X, gs.player.GetLocation().Y)
	if e.Location.X < gs.player.GetLocation().X && e.Location.Y < gs.player.GetLocation().Y && ok {
		newX++
		newY++
	} else if e.Location.X > gs.player.GetLocation().X && e.Location.Y > gs.player.GetLocation().Y && ok {
		newX--
		newY--
	} else if _, ok := commonMoveSpecificPlace(newX+1, newY); ok && e.Location.X < gs.player.GetLocation().X {
		newX++
	} else if _, ok := commonMoveSpecificPlace(newX, newY+1); ok && e.Location.Y < gs.player.GetLocation().Y {
		newY++
	} else if _, ok := commonMoveSpecificPlace(newX-1, newY); ok && e.Location.X > gs.player.GetLocation().X {
		newX--
	} else if _, ok := commonMoveSpecificPlace(newX, newY-1); ok && e.Location.Y > gs.player.GetLocation().Y {
		newY--
	}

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
			Name:      "Zombie",
			Health:    75,
			Dexterity: 50,
			Strength:  75,
			Hostility: 5,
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
			Name:      "Vampire",
			Health:    75,
			Dexterity: 75,
			Strength:  75,
			Hostility: 5,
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
			Name:      "Ghost",
			Health:    50,
			Dexterity: 75,
			Strength:  50,
			Hostility: 5,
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
			Name:      "Ogre",
			Health:    100,
			Dexterity: 50,
			Strength:  100,
			Hostility: 5,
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
			Name:      "Snake",
			Health:    50,
			Dexterity: 100,
			Strength:  50,
			Hostility: 5,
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
	case data.Zombie:
		return ContructZombie(location)
	case data.Vampire:
		return ContructVampire(location)
	case data.Ghost:
		return ContructGhost(location)
	case data.Ogre:
		return ContructOgre(location)
	case data.Snake:
		return ContructSnake(location)
	default:
		return ContructZombie(location)
	}
}
