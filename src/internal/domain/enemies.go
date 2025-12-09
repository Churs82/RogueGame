package domain

import (
	"fmt"
	"math/rand"
	"os"
	"rogue/internal/data"
)

type Enemy struct {
	Entity
	Name      string
	Health    uint
	Dexterity uint
	Strength  uint
	Hostility uint
	Angry     bool
}

func (e *Enemy) GetName() string {
	return e.Name
}

func (e *Enemy) Me() *Enemy {
	return e
}

func (e *Enemy) GetHealth() uint {
	return e.Health
}

func (e *Enemy) SetHealth(h float64) {
	e.Health = uint(float64(e.Health) * h)
}

func (e *Enemy) SetDexterity(d float64) {
	e.Dexterity = uint(float64(e.Dexterity) * d)
}

func (e *Enemy) GetDexterity() uint {
	return e.Dexterity
}

func (e *Enemy) isAngry() bool {
	distansX := e.GetPosition().X - GetPlayer().Location.X
	distansY := e.GetPosition().Y - GetPlayer().Location.Y
	if (CanSee(gs.LastMap, e.GetPosition(), GetPlayer().Location) && distansX*distansX+distansY*distansY <= int(e.Hostility*e.Hostility)) || e.Angry {
		e.Angry = true
	}
	return e.Angry
}

func (e *Enemy) commonMove() {
	directions := [8]Coord{{1, 0}, {1, 1}, {1, -1}, {0, 1}, {0, -1}, {-1, 0}, {-1, 1}, {-1, -1}}
	var possibilities []Coord
	for _, dir := range directions {
		target := e.Location
		target.Add(dir)
		if _, ok := commonMoveSpecificPlace(gs.LastMap, target.X, target.Y); ok && CanMoveDirectly(gs.LastMap, e.Location, target) &&
			checkRoomBorders(gs.LastMap[target.Y][target.X]) {
			possibilities = append(possibilities, target)
		}
	}
	if len(possibilities) > 0 {
		e.Location = possibilities[randInt(0, len(possibilities)-1)]
	}
}

func (e *Enemy) commonAttack() {
	GetPlayer().HitsMissed++
	if GetPlayer().Health <= e.Strength {
		//ToDo GameOver
		gs.drawer.DrawMessage("You have been killed by " + e.GetName())
		gs.drawer.WaitForSpace()

		// Check if player should be added to leaderboard and add them
		if gs.leaderboard != nil {
			gs.leaderboard.AddPlayerToLeaderboard(GetPlayer())
		}
		ShowLeaderBoard()
		gs.drawer.Close()
	} else {
		GetPlayer().Health -= e.Strength
		gs.drawer.DrawMessage(fmt.Sprintf("%s hit you for %d health points.", e.GetName(), e.Strength))
		gs.drawer.WaitForSpace()
	}
}

type IEnemy interface {
	GetType() int
	GetPosition() Coord
	GetHealth() uint
	SetHealth(h float64)
	SetDexterity(d float64)
	chasing(IEnemy)
	move()
	attack()
	GetName() string
	isAngry() bool
	Me() *Enemy
	isVisible() bool
	GetDexterity() uint
	Atacked()
}

func NextStep(e IEnemy) {
	if e.isAngry() {
		e.chasing(e)
	} else {
		e.move()
	}
}

func DebugLog(msg string) { //ToDo пока не удалять, для отладки
	f, err := os.OpenFile("debug.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return
	}
	defer f.Close()

	f.WriteString(msg + "\n")
}

func (e *Enemy) hit() bool {
	diffdex := int(e.GetDexterity() - GetPlayer().GetDexterity())

	baseChance := 75

	if diffdex > 0 {
		return randInt(0, 100)+((100-baseChance)*diffdex/100) >= 100-baseChance
	} else {
		return randInt(0, 100)+(baseChance*diffdex/100) >= 100-baseChance
	}
}

func (e *Enemy) chasing(enemy IEnemy) {
	directions := [8][2]int{{1, 1}, {1, -1}, {-1, -1}, {-1, 1}, {-1, 0}, {0, 1}, {1, 0}, {0, -1}}
	distance, err := BFSDistance(gs.LastMap, e.Location, GetPlayer().Location)
	if err {
		e.Angry = false
		enemy.move()
		return
	}

	if enemy.Me().eType == data.InvisibleGhost {
		enemy.Me().eType = data.Ghost
	}

	if distance <= 3 && e.GetType() == data.Mimic {
		e.eType = data.RealMimic
	}

	if distance < 2 {
		if e.hit() {
			enemy.attack()
		} else {
			gs.drawer.DrawMessage(fmt.Sprintf("%s attacked you but missed", e.GetName()))
			gs.drawer.WaitForSpace()
		}
		return
	}

	nextCoord := e.Location
	for _, dir := range directions {
		newCoords, ok := commonMoveSpecificPlace(gs.LastMap, e.Location.X+dir[0], e.Location.Y+dir[1])
		gm := gs.LastMap
		if !ok || gm[e.Location.Y+dir[1]][e.Location.X]/data.InteractionMask == data.Construction ||
			gm[e.Location.Y][e.Location.X+dir[0]]/data.InteractionMask == data.Construction {
			continue
		}
		dist, err := BFSDistance(gs.LastMap, Coord{e.Location.X + dir[0], e.Location.Y + dir[1]}, GetPlayer().Location)
		if !err && dist <= distance {
			distance = dist
			nextCoord = newCoords
		}
	}

	e.Location = nextCoord
}

func checkRoomBorders(coor int) bool {
	if (coor/data.InteractionMask == data.Construction) ||
		(coor/data.ObjectSubTypeMask == data.Door) {
		return false
	} else {
		return true
	}
}

// ==================  Zombie  ==================
type Zombie struct {
	Enemy
}

func ConstructZombie(location Coord) *Zombie {
	return &Zombie{
		Enemy: Enemy{
			Entity: Entity{
				eType:    data.Zombie,
				Location: location,
			},
			Name:      "Zombie",
			Health:    uint(randInt(75, 100)) + gs.Level.NumberLvl*2,
			Dexterity: uint(randInt(50, 75)) + gs.Level.NumberLvl*2,
			Strength:  uint(randInt(5, 10)) + gs.Level.NumberLvl,
			Hostility: 3,
		},
	}
}

func (z *Zombie) move() {
	z.commonMove()
}

func (z *Zombie) attack() {
	z.commonAttack()
}

func (z *Zombie) isVisible() bool {
	return true
}

func (z *Zombie) Atacked() {

}

// ==================  Vampire  ==================
type Vampire struct {
	Enemy
	Virginity bool
}

func ConstructVampire(location Coord) *Vampire {
	return &Vampire{
		Enemy: Enemy{
			Entity: Entity{
				eType:    data.Vampire,
				Location: location,
			},
			Name:      "Vampire",
			Health:    75 + gs.Level.NumberLvl*2,
			Dexterity: 75 + gs.Level.NumberLvl*2,
			Strength:  7 + gs.Level.NumberLvl,
			Hostility: 6,
		},
		Virginity: true,
	}
}

func (v *Vampire) move() {
	v.commonMove()
}

func (v *Vampire) attack() {
	GetPlayer().MaxHealth -= v.Strength
	v.commonAttack()

}
func (v *Vampire) isVisible() bool {
	return true
}

func (v *Vampire) Atacked() {
	if v.Virginity {
		v.Dexterity += 1000000
		v.Virginity = false
	} else {
		v.Dexterity = v.Dexterity % 1000000
	}
}

// ==================  Ghost  ==================
type Ghost struct {
	Enemy
	Virginity bool
}

func (g *Ghost) Atacked() {
	g.Virginity = false
}

func ConstructGhost(location Coord) *Ghost {
	return &Ghost{
		Enemy: Enemy{
			Entity: Entity{
				eType:    data.Ghost,
				Location: location,
			},
			Name:      "Ghost",
			Health:    50 + gs.Level.NumberLvl*2,
			Dexterity: 75 + gs.Level.NumberLvl*2,
			Strength:  5 + gs.Level.NumberLvl,
			Hostility: 4,
		},
		Virginity: true,
	}
}

func (g *Ghost) move() {
	var bounds [2]Coord
	bounds[0] = g.Location
	bounds[1] = g.Location

	if g.Virginity && randInt(0, 10) > 7 {
		if g.eType == data.InvisibleGhost {
			g.eType = data.Ghost
		} else {
			g.eType = data.InvisibleGhost
		}
	}

	for bounds[0].X = g.Location.X; bounds[0].X > 0 && checkRoomBorders(gs.LastMap[g.Location.Y][bounds[0].X]); bounds[0].X-- {
	}
	for bounds[1].X = g.Location.X; bounds[1].X < data.GameWidth && checkRoomBorders(gs.LastMap[g.Location.Y][bounds[1].X]); bounds[1].X++ {
	}
	for bounds[0].Y = g.Location.Y; bounds[0].Y > 0 && checkRoomBorders(gs.LastMap[bounds[0].Y][g.Location.X]); bounds[0].Y-- {
	}
	for bounds[1].Y = g.Location.Y; bounds[1].Y < data.GameHeight && checkRoomBorders(gs.LastMap[bounds[1].Y][g.Location.X]); bounds[1].Y++ {
	}

	ok := false
	for limit := 5; limit >= 0 && !ok; limit-- {
		var coor Coord
		if coor, ok = commonMoveSpecificPlace(gs.LastMap, randInt(bounds[0].X+1, bounds[1].X-1), randInt(bounds[0].Y+1, bounds[1].Y-1)); ok {
			g.Location = coor
		}
	}
}

func (g *Ghost) attack() {
	g.commonAttack()
	g.Virginity = false
}

func (g *Ghost) isVisible() bool {
	if !g.Virginity {
		g.eType = data.Ghost
	}
	return g.eType != data.InvisibleGhost
}

// ==================  Ogre  ==================
type Ogre struct {
	Enemy
	IsHit bool `json:"IsHit"`
}

func ConstructOgre(location Coord) *Ogre {
	return &Ogre{
		Enemy: Enemy{
			Entity: Entity{
				eType:    data.Ogre,
				Location: location,
			},
			Name:      "Ogre",
			Health:    100 + gs.Level.NumberLvl*2,
			Dexterity: 50 + gs.Level.NumberLvl*2,
			Strength:  9 + gs.Level.NumberLvl,
			Hostility: 5,
		},
		IsHit: false,
	}
}

func (o *Ogre) move() {
	directions := [8]Coord{{2, 0}, {2, 2}, {2, -2}, {0, 2}, {0, -2}, {-2, 0}, {-2, 2}, {-2, -2}}
	var possibilities []Coord
	for _, dir := range directions {
		newpos := o.Location
		newpos.Add(dir)
		if coor, ok := commonMoveSpecificPlace(gs.LastMap, newpos.X, newpos.Y); ok && CanMoveDirectly(gs.LastMap, o.Location, newpos) {
			possibilities = append(possibilities, coor)
		}
	}
	if len(possibilities) > 0 {
		o.Location = possibilities[randInt(0, len(possibilities)-1)]
	}
}

func (o *Ogre) attack() {

	if !o.IsHit {
		o.IsHit = true
		o.commonAttack()
	} else {
		o.IsHit = false
	}
}

func (o *Ogre) isVisible() bool {
	return true
}

func (o *Ogre) Atacked() {

}

// ==================  Snake  ==================
type Snake struct {
	Enemy
	LastDir Coord `json:"lastDir"`
}

func (s *Snake) Atacked() {

}

func ConstructSnake(location Coord) *Snake {
	return &Snake{
		Enemy: Enemy{
			Entity: Entity{
				eType:    data.Snake,
				Location: location,
			},
			Name:      "Snake",
			Health:    50 + gs.Level.NumberLvl*2,
			Dexterity: 100 + gs.Level.NumberLvl*2,
			Strength:  5 + gs.Level.NumberLvl,
			Hostility: 6,
		},
		LastDir: Coord{0, 0},
	}
}

func (s *Snake) move() {
	directions := [4]Coord{{1, 1}, {-1, 1}, {-1, -1}, {1, -1}}
	var possibilities []Coord
	for _, dir := range directions {
		if dir != s.LastDir {
			if coor, ok := commonMoveSpecificPlace(gs.LastMap, s.Location.X+dir.X, s.Location.Y+dir.Y); ok && CanMoveDirectly(gs.LastMap, s.Location, coor) {
				possibilities = append(possibilities, coor)
			}
		}
	}
	if len(possibilities) > 0 {
		s.Location = possibilities[randInt(0, len(possibilities)-1)]
	}
}

func (s *Snake) attack() {
	if !GetPlayer().Sleep {
		sleep := rand.Intn(100)
		if sleep < 33 {
			GetPlayer().Sleep = true
		}
	}
	s.commonAttack()
}

func (s *Snake) isVisible() bool {
	return true
}

// ==================  Mimic  ==================
type Mimic struct {
	Enemy
}

func (m *Mimic) Atacked() {

}

func ConstructMimic(location Coord) *Mimic {
	return &Mimic{
		Enemy: Enemy{
			Entity: Entity{
				eType:    data.Mimic,
				Location: location,
			},
			Name:      "Mimic",
			Health:    uint(randInt(75, 100)) + gs.Level.NumberLvl*2,
			Dexterity: 75 + gs.Level.NumberLvl*2,
			Strength:  5 + gs.Level.NumberLvl,
			Hostility: 4,
		},
	}
}

func (m *Mimic) isVisible() bool {
	return true
}

func (m *Mimic) move() {}

func (m *Mimic) attack() {
	m.commonAttack()
}

// ==================  Utils  ==================
func getCoord(room Room) Coord {
	x := randInt(room.TopLeft.X, room.BottomRight.X)
	y := randInt(room.TopLeft.Y, room.BottomRight.Y)
	pos := Coord{X: x, Y: y}

	return pos
}

func generateEnemy(room Room, enemyArr []IEnemy) []IEnemy {
	var numberEnemys int
	if room.getSize() <= 6 {
		numberEnemys = 0
	} else if room.getSize() <= 10 {
		numberEnemys = 1
	} else {
		numberEnemys = randInt(0, 2) + int(float64(gs.Level.NumberLvl)*
			float64(room.getSize())/200.0*gs.Level.Complexity)
	}

	for j := 0; j < numberEnemys; j++ {
		kindEnemy := randInt(data.Zombie, data.Mimic)
		location := getCoord(room)
		enemy := NewEnemy(kindEnemy, location)
		enemyArr = append(enemyArr, enemy)
	}
	return enemyArr
}

func NewEnemy(kindEnemy int, location Coord) IEnemy {
	switch kindEnemy {
	case data.Zombie:
		return ConstructZombie(location)
	case data.Vampire:
		return ConstructVampire(location)
	case data.Ghost, data.InvisibleGhost:
		return ConstructGhost(location)
	case data.Ogre:
		return ConstructOgre(location)
	case data.Snake:
		return ConstructSnake(location)
	case data.Mimic, data.RealMimic:
		return ConstructMimic(location)
	default:
		return ConstructZombie(location)
	}
}
