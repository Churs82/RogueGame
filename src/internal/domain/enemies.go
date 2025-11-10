package domain

import (
	"encoding/json"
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

func (e *Enemy) GetDexterity() uint {
	return e.Dexterity
}

func (e *Enemy) isAngry() bool {
	distansX := e.GetPosition().X - gs.Player.Location.X
	distansY := e.GetPosition().Y - gs.Player.Location.Y
	if (CanSee(gs.LastMap, e.GetPosition(), gs.Player.Location) && distansX*distansX+distansY*distansY <= int(e.Hostility*e.Hostility)) || e.Angry {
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
	if gs.Player.Health <= e.Strength {
		//ToDo GameOver
		gs.drawer.DrawMessage("You are dead")
		gs.drawer.WaitForSpace()
		gs.drawer.Close()
	} else {
		gs.Player.Health -= e.Strength
		gs.drawer.DrawMessage(fmt.Sprintf("%s hit you for %d health points.", e.GetName(), e.Strength))
		gs.drawer.WaitForSpace()
	}
	// debugLog(strconv.FormatUint(uint64(gs.Player.GetHealth()), 10))
}

type IEnemy interface {
	GetType() int
	GetPosition() Coord
	GetHealth() uint
	chasing(IEnemy)
	move()
	attack()
	GetName() string
	isAngry() bool
	Me() *Enemy
	isVisible() bool
	MarshalJSON() ([]byte, error)
}

func NextStep(e IEnemy) {

	if e.isAngry() {
		e.chasing(e)
	} else {
		e.move()
	}
}

// Проверяет, находятся ли две точки рядом (4 направления) Это нужно?
// func areAdjacent(a, b Coord) bool {
// 	dx := abs(a.X - b.X)
// 	dy := abs(a.Y - b.Y)
// 	return (dx+dy == 1)
// }

func DebugLog(msg string) { //ToDo пока не удалять, для отладки
	f, err := os.OpenFile("debug.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return
	}
	defer f.Close()

	f.WriteString(msg + "\n")
}

func (e *Enemy) hit() bool {
	diffdex := int(e.GetDexterity() - gs.Player.GetDexterity())

	baseChance := 75

	if diffdex > 0 {
		return randInt(0, 100)+((100-baseChance)*diffdex/100) >= 100-baseChance
	} else {
		return randInt(0, 100)+(baseChance*diffdex/100) >= 100-baseChance
	}

}

func (e *Enemy) chasing(enemy IEnemy) {
	directions := [8][2]int{{1, 1}, {1, -1}, {-1, -1}, {-1, 1}, {-1, 0}, {0, 1}, {1, 0}, {0, -1}}
	distance, err := BFSDistance(gs.LastMap, e.Location, gs.Player.Location)
	if err {
		e.Angry = false
		enemy.move()
		return
	}

	if enemy.Me().eType == data.InvisibleGhost {
		enemy.Me().eType = data.Ghost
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
		dist, err := BFSDistance(gs.LastMap, Coord{e.Location.X + dir[0], e.Location.Y + dir[1]}, gs.Player.Location)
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
			Health:    75,
			Dexterity: 50,
			Strength:  8,
			Hostility: 5,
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

func (z *Zombie) MarshalJSON() ([]byte, error) {
	return json.Marshal(&struct {
		Type string `json:"type"`
		*Enemy
	}{
		Type:  "Zombie",
		Enemy: &z.Enemy,
	})
}

func (z *Zombie) UnmarshalJSON(data []byte) error {
	aux := &struct {
		Type string `json:"type"`
		*Enemy
	}{
		Enemy: &z.Enemy,
	}
	if err := json.Unmarshal(data, aux); err != nil {
		return err
	}
	return nil
}

// ==================  Vampire  ==================
type Vampire struct {
	Enemy
	virginity bool
}

func ConstructVampire(location Coord) *Vampire {
	return &Vampire{
		Enemy: Enemy{
			Entity: Entity{
				eType:    data.Vampire,
				Location: location,
			},
			Name:      "Vampire",
			Health:    75,
			Dexterity: 75,
			Strength:  8,
			Hostility: 6,
		},
		virginity: true,
	}
}

func (v *Vampire) move() {
	v.commonMove()
}

func (v *Vampire) attack() {
	gs.Player.MaxHealth -= v.Strength
	v.commonAttack()

}
func (v *Vampire) isVisible() bool {
	return true
}

func (v *Vampire) MarshalJSON() ([]byte, error) {
	return json.Marshal(&struct {
		Type string `json:"type"`
		*Enemy
		Virginity bool `json:"virginity"`
	}{
		Type:      "Vampire",
		Enemy:     &v.Enemy,
		Virginity: v.virginity,
	})
}

func (v *Vampire) UnmarshalJSON(data []byte) error {
	aux := &struct {
		Type string `json:"type"`
		*Enemy
		Virginity bool `json:"virginity"`
	}{
		Enemy: &v.Enemy,
	}
	if err := json.Unmarshal(data, aux); err != nil {
		return err
	}
	v.virginity = aux.Virginity
	return nil
}

// ==================  Ghost  ==================
type Ghost struct {
	Enemy
	virginity bool
}

func ConstructGhost(location Coord) *Ghost {
	return &Ghost{
		Enemy: Enemy{
			Entity: Entity{
				eType:    data.Ghost,
				Location: location,
			},
			Name:      "Ghost",
			Health:    50,
			Dexterity: 75,
			Strength:  6,
			Hostility: 4,
		},
		virginity: true,
	}
}

func (g *Ghost) move() {
	var bounds [2]Coord
	bounds[0] = g.Location
	bounds[1] = g.Location

	if g.virginity && randInt(0, 10) > 7 {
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
	g.virginity = false
}

func (g *Ghost) isVisible() bool {
	if !g.virginity {
		g.eType = data.Ghost
	}
	return g.eType != data.InvisibleGhost
}

func (g *Ghost) MarshalJSON() ([]byte, error) {
	return json.Marshal(&struct {
		Type string `json:"type"`
		*Enemy
		Virginity bool `json:"virginity"`
	}{
		Type:      "Ghost",
		Enemy:     &g.Enemy,
		Virginity: g.virginity,
	})
}

func (g *Ghost) UnmarshalJSON(data []byte) error {
	aux := &struct {
		Type string `json:"type"`
		*Enemy
		Virginity bool `json:"virginity"`
	}{
		Enemy: &g.Enemy,
	}
	if err := json.Unmarshal(data, aux); err != nil {
		return err
	}
	g.virginity = aux.Virginity
	return nil
}

// ==================  Ogre  ==================
type Ogre struct {
	Enemy
	isHit bool
}

func ConstructOgre(location Coord) *Ogre {
	return &Ogre{
		Enemy: Enemy{
			Entity: Entity{
				eType:    data.Ogre,
				Location: location,
			},
			Name:      "Ogre",
			Health:    100,
			Dexterity: 50,
			Strength:  10,
			Hostility: 5,
		},
		isHit: false,
	}
}

func (e *Ogre) move() {
	directions := [8]Coord{{2, 0}, {2, 2}, {2, -2}, {0, 2}, {0, -2}, {-2, 0}, {-2, 2}, {-2, -2}}
	var possibilities []Coord
	for _, dir := range directions {
		newpos := e.Location
		newpos.Add(dir)
		if coor, ok := commonMoveSpecificPlace(gs.LastMap, newpos.X, newpos.Y); ok && CanMoveDirectly(gs.LastMap, e.Location, newpos) {
			possibilities = append(possibilities, coor)
		}
	}
	if len(possibilities) > 0 {
		e.Location = possibilities[randInt(0, len(possibilities)-1)]
	}
}

func (o *Ogre) attack() {

	if !o.isHit {
		o.isHit = true
		o.commonAttack()
	} else {
		o.isHit = false
	}
}

func (o *Ogre) isVisible() bool {
	return true
}

func (o *Ogre) MarshalJSON() ([]byte, error) {
	return json.Marshal(&struct {
		Type string `json:"type"`
		*Enemy
		IsHit bool `json:"isHit"`
	}{
		Type:  "Ogre",
		Enemy: &o.Enemy,
		IsHit: o.isHit,
	})
}

func (o *Ogre) UnmarshalJSON(data []byte) error {
	aux := &struct {
		Type string `json:"type"`
		*Enemy
		IsHit bool `json:"isHit"`
	}{
		Enemy: &o.Enemy,
	}
	if err := json.Unmarshal(data, aux); err != nil {
		return err
	}
	o.isHit = aux.IsHit
	return nil
}

// ==================  Snake  ==================
type Snake struct {
	Enemy
	lastDir Coord
}

func ConstructSnake(location Coord) *Snake {
	return &Snake{
		Enemy: Enemy{
			Entity: Entity{
				eType:    data.Snake,
				Location: location,
			},
			Name:      "Snake",
			Health:    50,
			Dexterity: 100,
			Strength:  6,
			Hostility: 6,
		},
		lastDir: Coord{0, 0},
	}
}

func (s *Snake) move() {
	directions := [4]Coord{{1, 1}, {-1, 1}, {-1, -1}, {1, -1}}
	var possibilities []Coord
	for _, dir := range directions {
		if dir != s.lastDir {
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
	if !gs.Player.Sleep {
		sleep := rand.Intn(100)
		if sleep < 33 {
			gs.Player.Sleep = true
		}
	}
	s.commonAttack()
}

func (s *Snake) isVisible() bool {
	return true
}

func (s *Snake) MarshalJSON() ([]byte, error) {
	return json.Marshal(&struct {
		Type string `json:"type"`
		*Enemy
		LastDir Coord `json:"lastDir"`
	}{
		Type:    "Snake",
		Enemy:   &s.Enemy,
		LastDir: s.lastDir,
	})
}

func (s *Snake) UnmarshalJSON(data []byte) error {
	aux := &struct {
		Type string `json:"type"`
		*Enemy
		LastDir Coord `json:"lastDir"`
	}{
		Enemy: &s.Enemy,
	}
	if err := json.Unmarshal(data, aux); err != nil {
		return err
	}
	s.lastDir = aux.LastDir
	return nil
}

// ==================  Utils  ==================
func getCoord(room Room) Coord {

	// ToDo добавить проверки на занятость клетки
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
		numberEnemys = randInt(0, 2) + int(gs.Level.Index)*room.getSize()/200
	}

	for j := 0; j < numberEnemys; j++ {
		kindEnemy := randInt(data.Zombie, data.Snake)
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
	case data.Ghost:
		return ConstructGhost(location)
	case data.Ogre:
		return ConstructOgre(location)
	case data.Snake:
		return ConstructSnake(location)
	default:
		return ConstructZombie(location)
	}
}
