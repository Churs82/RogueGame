package domain

import (
	"math/rand"
	"rogue/internal/data"
)

type Enemy struct {
	Entity
	Name      string
	Health    uint
	Dexterity uint
	Strength  uint
	Hostility uint
	isAngry   bool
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
	distansX := e.Location.X - gs.player.Location.X
	distansY := e.Location.Y - gs.player.Location.Y

	if (CanSee(gs.lastMap, e.GetPosition(), gs.player.Location) && distansX*distansX+distansY*distansY <= int(e.Hostility*e.Hostility)) || e.isAngry {
		e.isAngry = true
		e.chasing()
	} else {
		e.behavior(e)
	}
}

// Проверяет, находятся ли две точки рядом (4 направления)
func areAdjacent(a, b Coord) bool {
	dx := abs(a.X - b.X)
	dy := abs(a.Y - b.Y)
	return (dx+dy == 1)
}

func (e *Enemy) chasing() {
	directions := [8][2]int{{1, 1}, {1, -1}, {-1, -1}, {-1, 1}, {-1, 0}, {0, 1}, {1, 0}, {0, -1}}
	distance, err := BFSDistance(gs.lastMap, e.Location, gs.player.Location)
	if err {
		e.isAngry = false
		e.behavior(e)
		return
	}

	if distance == 0 {
		//Attack(e, gs.player) //TODO Если дистанция 0, то можно бить
		return
	}

	nextCoord := e.Location
	for _, dir := range directions {
		newCoords, ok := commonMoveSpecificPlace(e.Location.X+dir[0], e.Location.Y+dir[1])
		gm := gs.lastMap
		if !ok || gm[e.Location.Y+dir[1]][e.Location.X]/data.InteractionMask == data.Construction ||
			gm[e.Location.Y][e.Location.X+dir[0]]/data.InteractionMask == data.Construction {
			continue
		}
		dist, err := BFSDistance(gs.lastMap, Coord{e.Location.X + dir[0], e.Location.Y + dir[1]}, gs.player.Location)
		if !err && dist <= distance {
			distance = dist
			nextCoord = newCoords
		}
	}

	e.Location = nextCoord
}

func stepZigZag(e *Enemy) {
	newX := e.Location.X + randInt(-1, 1)
	newY := e.Location.Y + randInt(-1, 1)

	if coor, ok := commonMoveSpecificPlace(newX, newY); ok {
		e.Location = coor
	}
}

func stepGhost(e *Enemy) {
	currentX := e.Location.X
	currentY := e.Location.Y
	up, down, left, right := 0, 0, 0, 0

	for i := 1; currentX+i <= data.GameWidth; i++ {
		if (gs.lastMap[currentY][currentX+i]/data.ObjectTypeMask == data.Construction ||
			gs.lastMap[currentY][currentX+i]/data.ObjectSubTypeMask == data.Door) ||
			(gs.lastMap[currentY][currentX+i]/data.ObjectTypeMask == data.Enemy) {
			break
		}
		up++
	}
	for i := -1; gs.lastMap[currentY][currentX+i]/data.ObjectTypeMask != data.Construction; i-- {
		if (gs.lastMap[currentY][currentX+i]/data.ObjectSubTypeMask == data.Door) ||
			(gs.lastMap[currentY][currentX+i]/data.ObjectTypeMask == data.Enemy) {
			break
		}
		down--
	}
	for i := 1; gs.lastMap[currentY+i][currentX]/data.ObjectTypeMask != data.Construction; i++ {
		if (gs.lastMap[currentY+i][currentX]/data.ObjectSubTypeMask == data.Door) ||
			(gs.lastMap[currentY+i][currentX]/data.ObjectTypeMask == data.Enemy) {
			break
		}
		right++
	}
	for i := -1; gs.lastMap[currentY+i][currentX]/data.ObjectTypeMask != data.Construction; i-- {
		if (gs.lastMap[currentY+i][currentX]/data.ObjectSubTypeMask == data.Door) ||
			(gs.lastMap[currentY+i][currentX]/data.ObjectTypeMask == data.Enemy) {
			break
		}
		left--
	}

	newX := e.Location.X + randInt(down, up)
	newY := e.Location.Y + randInt(left, right)

	if coor, ok := commonMoveSpecificPlace(newX, newY); ok {
		e.Location = coor
	}
}

func stepSnake(e *Enemy) {
	step := []int{-1, 1}
	newX := e.Location.X + step[rand.Intn(2)]
	newY := e.Location.Y + step[rand.Intn(2)]

	if coor, ok := commonMoveSpecificPlace(newX, newY); ok {
		e.Location = coor
	}
}

func stepOgre(e *Enemy) {
	step := []int{-1, 1}
	randDirection := rand.Intn(3)
	newX := e.Location.X
	newY := e.Location.Y
	randX := step[rand.Intn(2)]
	randY := step[rand.Intn(2)]

	if randDirection == 0 {
		newX += randX
		newY += randY
		if _, ok := commonMoveSpecificPlace(newX, newY); ok {
			newX += randX
			newY += randY
		}
	} else if randDirection == 1 {
		newX += randX
		if _, ok := commonMoveSpecificPlace(newX, newY); ok {
			newX += randX
		}
	} else if randDirection == 2 {
		newY += randY
		if _, ok := commonMoveSpecificPlace(newX, newY); ok {
			newY += randY
		}
	}

	if coor, ok := commonMoveSpecificPlace(newX, newY); ok {
		e.Location = coor
	}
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
			Hostility: 6,
			behavior:  stepZigZag,
		},
	}
}

// ==================  Ghost  ==================
type Ghost struct {
	Enemy
	visibility int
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
			Hostility: 4,
			behavior:  stepGhost,
		},
		visibility: 1,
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
			behavior:  stepOgre,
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
			Hostility: 6,
			behavior:  stepSnake,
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

func generateEnemy(room Room, enemyArr []iEnemy) []iEnemy {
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
