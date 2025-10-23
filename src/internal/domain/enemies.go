package domain

import (
	"math/rand"
	"os"
	"rogue/internal/data"
)

type Enemy struct {
	Entity
	Name         string
	Health       uint
	Dexterity    uint
	Strength     uint
	Hostility    uint
	isAngry      bool
	behavior     TEnemyMove
	invisibility bool
	virginity    bool
}

func (e *Enemy) GetName() string {
	return e.Name
}

type TEnemyMove func(*Enemy)

type IEnemy interface {
	GetType() int
	GetPosition() Coord
	NextStep(enemy IEnemy)
	chasing(enemy IEnemy)
	GetName() string
}

func (e *Enemy) NextStep(enemy IEnemy) {
	distansX := e.Location.X - gs.player.Location.X
	distansY := e.Location.Y - gs.player.Location.Y

	if (CanSee(gs.lastMap, e.GetPosition(), gs.player.Location) && distansX*distansX+distansY*distansY <= int(e.Hostility*e.Hostility)) || e.isAngry {
		e.isAngry = true
		e.invisibility = false
		e.chasing(enemy)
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

func debugLog(msg string) { //ToDo пока не удалять, для отладки
	f, err := os.OpenFile("debug.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return
	}
	defer f.Close()

	f.WriteString(msg + "\n")
}

func prepareForHit(e *Enemy) {

}

func reduceHP(hp uint, e *Enemy) uint {
	if hp < e.Strength {
		hp = 0
	} else {
		hp -= e.Strength
	}

	return hp
}

func (e *Enemy) attack(enemy IEnemy) {
	chanceHit := rand.Intn(100)

	if uint(chanceHit) > gs.player.Dexterity {
		return
	}

	if e.Name == "Vampire" {
		gs.player.MaxHealth = reduceHP(gs.player.MaxHealth, e)
		gs.player.Health = reduceHP(gs.player.Health, e)
	} else if e.Name == "Ogre" {
		if ogre, ok := enemy.(*Ogre); ok {
			if !ogre.isHit {
				ogre.isHit = true
				gs.player.Health = reduceHP(gs.player.Health, e)
			} else {
				ogre.isHit = false
			}
		}
	} else if e.Name == "Snake" {
		if !gs.player.Sleep {
			sleep := rand.Intn(100)
			if sleep < 33 {
				gs.player.Sleep = true
			}
		}
		gs.player.Health = reduceHP(gs.player.Health, e)
	} else {
		gs.player.Health = reduceHP(gs.player.Health, e)
	}

	if gs.player.Health == 0 {
		//ToDo GameOver
	}

	// debugLog(strconv.FormatUint(uint64(gs.player.GetHealth()), 10))
}

func (e *Enemy) chasing(enemy IEnemy) {
	directions := [8][2]int{{1, 1}, {1, -1}, {-1, -1}, {-1, 1}, {-1, 0}, {0, 1}, {1, 0}, {0, -1}}
	distance, err := BFSDistance(gs.lastMap, e.Location, gs.player.Location)
	if err {
		e.isAngry = false
		e.behavior(e)

		return
	}

	if distance == 0 {
		e.attack(enemy)

		return
	}

	if ogre, ok := enemy.(*Ogre); ok && ogre.isHit {
		ogre.isHit = false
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

func checkRoomBorders(coor int) bool {
	if (coor/data.ObjectTypeMask == data.Construction) ||
		(coor/data.ObjectSubTypeMask == data.Door) ||
		(coor/data.ObjectTypeMask == data.Enemy) {
		return false
	} else {
		return true
	}
}

func stepZigZag(e *Enemy) {
	newX := e.Location.X + randInt(-1, 1)
	newY := e.Location.Y + randInt(-1, 1)

	if coor, ok := commonMoveSpecificPlace(newX, newY); ok {
		e.Location = coor
	}
}

func stepGhost(e *Enemy) {
	if !e.invisibility {
		visibility := randInt(0, 1)
		if visibility == 1 {
			e.invisibility = true
		}
	} else {
		e.invisibility = false
	}

	up, down, left, right := 0, 0, 0, 0

	for i := 1; e.Location.X+i < data.GameWidth; i++ {
		coor := gs.lastMap[e.Location.Y][e.Location.X+i]
		if !checkRoomBorders(coor) {
			break
		}
		up++
	}
	current := e.Location.X
	for i := -1; current-i >= 0; i-- {
		coor := gs.lastMap[e.Location.Y][e.Location.X+i]
		if !checkRoomBorders(coor) {
			break
		}
		down--
	}
	for i := 1; e.Location.Y+i < data.GameHeight; i++ {
		coor := gs.lastMap[e.Location.Y+i][e.Location.X]
		if !checkRoomBorders(coor) {
			break
		}
		right++
	}
	current = e.Location.Y
	for i := -1; current-i >= 0; i-- {
		coor := gs.lastMap[e.Location.Y+i][e.Location.X]
		if !checkRoomBorders(coor) {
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
	var newX, newY int

	for {
		step := []int{-1, 1}
		newX = e.Location.X + step[rand.Intn(2)]
		newY = e.Location.Y + step[rand.Intn(2)]

		if e.priviousCoor.X == newX && e.priviousCoor.Y == newX {
			continue
		} else {
			if coor, ok := commonMoveSpecificPlace(newX, newY); ok {
				e.priviousCoor = e.Location
				e.Location = coor
			}
			break
		}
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
			Strength:  8,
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
			Strength:  8,
			Hostility: 6,
			behavior:  stepZigZag,
			virginity: true,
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
			Name:         "Ghost",
			Health:       50,
			Dexterity:    75,
			Strength:     6,
			Hostility:    4,
			behavior:     stepGhost,
			invisibility: false,
		},
	}
}

// ==================  Ogre  ==================
type Ogre struct {
	Enemy
	isHit bool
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
			Strength:  10,
			Hostility: 5,
			behavior:  stepOgre,
		},
		isHit: false,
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
			Strength:  6,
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
