package domain

import (
	"math/rand"
	"time")

func initRand() {
	rand.Seed(time.Now().UnixNano())
}

func randInt(min, max int) int {
	return rand.Intn(max-min) + min
}

func randCoord(tl Coord, br Coord) Coord {
	return Coord{X: randInt(tl.X, br.X), Y: randInt(tl.Y, br.Y)}
}