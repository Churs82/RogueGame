package domain

import (
	"math/rand"
)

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

		for j := 0; j < numberEnemys; j++ {
			kindEnemy := rand.Intn(5) + 120

			location := getCoord(room)
			enemy := newEnemy(kindEnemy, location)

			level.Enemies = append(level.Enemies, *enemy)
		}
	}
}

var enemyTemplates = map[int]Enemy{
	120: {
		Health:    75,
		Dexterity: 50,
		Strength:  75,
		Hostility: 75,
		Behavior:  &Zombie{},
	},
	121: {
		Health:    75,
		Dexterity: 75,
		Strength:  75,
		Hostility: 100,
		Behavior:  &Vampire{},
	},
	122: {
		Health:    50,
		Dexterity: 75,
		Strength:  50,
		Hostility: 50,
		Behavior:  &Ghost{},
	},
	123: {
		Health:    100,
		Dexterity: 50,
		Strength:  100,
		Hostility: 75,
		Behavior:  &Ogre{},
	},
	124: {
		Health:    50,
		Dexterity: 100,
		Strength:  50,
		Hostility: 100,
		Behavior:  &SerpentMage{},
	},
}

func newEnemy(enemyType int, location Coord) *Enemy {
	stats := enemyTemplates[enemyType]
	return &Enemy{
		Type:      enemyType,
		Health:    stats.Health,
		Dexterity: stats.Dexterity,
		Strength:  stats.Strength,
		Hostility: stats.Hostility,
		Location:  location,
		Behavior:  stats.Behavior,
	}
}
