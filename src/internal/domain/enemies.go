package domain

import (
	"rogue/internal/data"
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
	x := randInt(room.TopLeft.X, room.BottomRight.X)
	y := randInt(room.TopLeft.Y, room.BottomRight.Y)
	pos := Coord{X: x, Y: y}

	return pos
}

func generateEnemy(room Room, enemyArr []Enemy) []Enemy {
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
		enemyArr = append(enemyArr, *enemy)
	}
	return enemyArr
}

var enemyTemplates = map[int]Enemy{
	data.Zombie: {
		Health:    75,
		Dexterity: 50,
		Strength:  75,
		Hostility: 75,
		Behavior:  &Zombie{},
	},
	data.Vampire: {
		Health:    75,
		Dexterity: 75,
		Strength:  75,
		Hostility: 100,
		Behavior:  &Vampire{},
	},
	data.Ghost: {
		Health:    50,
		Dexterity: 75,
		Strength:  50,
		Hostility: 50,
		Behavior:  &Ghost{},
	},
	data.Ogre: {
		Health:    100,
		Dexterity: 50,
		Strength:  100,
		Hostility: 75,
		Behavior:  &Ogre{},
	},
	data.Snake: {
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
		Entity:    Entity{eType: enemyType, Location: location},
		Health:    stats.Health,
		Dexterity: stats.Dexterity,
		Strength:  stats.Strength,
		Hostility: stats.Hostility,
		Behavior:  stats.Behavior,
	}
}
