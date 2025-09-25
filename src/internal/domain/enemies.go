package domain

import "math/rand"

type EnemyBehavior interface {
	Move(currentPos Coord, playerPos Coord, level *Level) Coord
}

type Zombie struct{}

func (z *Zombie) Move(currentPos Coord, playerPos Coord, level *Level) Coord {
	return ZoombieMove(currentPos, playerPos, level)
}

type Vampire struct{}

func (v *Vampire) Move(currentPos Coord, playerPos Coord, level *Level) Coord {
	return VampireMove(currentPos, playerPos, level)
}

type Ghost struct{}

func (g *Ghost) Move(currentPos Coord, playerPos Coord, level *Level) Coord {
	return GhostMove(currentPos, playerPos, level)
}

type Ogre struct{}

func (o *Ogre) Move(currentPos Coord, playerPos Coord, level *Level) Coord {
	return OgreMove(currentPos, playerPos, level)
}

type SerpentMage struct{}

func (s *SerpentMage) Move(currentPos Coord, playerPos Coord, level *Level) Coord {
	return SerpentMove(currentPos, playerPos, level)
}

func ZoombieMove(currentPos Coord, playerPos Coord, level *Level) Coord {
	// ToDo
	return Coord{}
}

func VampireMove(currentPos Coord, playerPos Coord, level *Level) Coord {
	// ToDo
	return Coord{}
}

func GhostMove(currentPos Coord, playerPos Coord, level *Level) Coord {
	// ToDo
	return Coord{}
}

func OgreMove(currentPos Coord, playerPos Coord, level *Level) Coord {
	// ToDo
	return Coord{}
}

func SerpentMove(currentPos Coord, playerPos Coord, level *Level) Coord {
	// ToDo
	return Coord{}
}

func getHealth(behaviar EnemyBehavior) uint {
	switch behaviar.(type) {
	case *Zombie, *Vampire:
		return 75
	case *Ghost, *SerpentMage:
		return 50
	case *Ogre:
		return 100
	default:
		return 0
	}
}

func getDexterity(behaviar EnemyBehavior) uint {
	switch behaviar.(type) {
	case *Zombie, *Ogre:
		return 50
	case *Vampire, *Ghost:
		return 75
	case *SerpentMage:
		return 100
	default:
		return 0
	}
}

func getStrength(behaviar EnemyBehavior) uint {
	switch behaviar.(type) {
	case *Zombie, *Vampire:
		return 75
	case *Ghost, *SerpentMage:
		return 50
	case *Ogre:
		return 100
	default:
		return 0
	}
}

func getHostility(behaviar EnemyBehavior) uint {
	switch behaviar.(type) {
	case *Zombie, *Ogre:
		return 75
	case *Vampire, *SerpentMage:
		return 100
	case *Ghost:
		return 50
	default:
		return 0
	}
}

func getCoord(room Room) Coord {
	// ToDo добавить проверки на занятость клетки
	x := rand.Intn(room.BottomRight.X-room.TopLeft.X+1) + room.TopLeft.X
	y := rand.Intn(room.BottomRight.Y-room.TopLeft.Y+1) + room.TopLeft.Y
	pos := Coord{X: x, Y: y}

	return pos
}

func generateEnemy(level *Level) {
	for i, room := range level.Rooms {
		var numberEnemys int
		if level.getSizeRoom(i) <= 6 {
			continue
		} else if level.getSizeRoom(i) <= 10 {
			numberEnemys = 1
		} else {
			numberEnemys = rand.Intn(3) //ToDo + numberLevel * level.getSizeRoom(i) / 200
		}
		var behaviar EnemyBehavior

		for j := 0; j < numberEnemys; j++ {
			kindEnemy := rand.Intn(5)

			switch kindEnemy {
			case 0:
				behaviar = &Zombie{}
			case 1:
				behaviar = &Vampire{}
			case 2:
				behaviar = &Ghost{}
			case 3:
				behaviar = &Ogre{}
			case 4:
				behaviar = &SerpentMage{}
			}

			enemy := Enemy{
				Type:      kindEnemy,
				Health:    getHealth(behaviar),
				Dexterity: getDexterity(behaviar),
				Strength:  getStrength(behaviar),
				Hostility: getHostility(behaviar),
				Location:  getCoord(room),
				Behavior:  behaviar,
			}

			level.Enemies = append(level.Enemies, enemy)
		}
	}
}
