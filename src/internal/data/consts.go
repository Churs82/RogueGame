package data

import (
	gc "github.com/rthornton128/goncurses"
)

// размеры окон
const (
	MainWindowWidth  = 102
	MainWindowHeight = 25

	GameWidth  = (MainWindowWidth - 2)
	GameHeight = (MainWindowHeight - 2)

	RoomMinHeight = 2
	RoomMinWidth  = 2

	NumRoomsX = 3
	NumRoomsY = 3
	NumRooms  = NumRoomsX * NumRoomsY
)

// стартовые значения
const (
	StartHealth    = 100
	StartDexterity = 100
	StartStrength  = 100
)

// отображения
var Pixels = map[int]gc.Char{
	Nothing:  0,
	UlCorner: gc.ACS_ULCORNER, // верхний левый угол
	UrCorner: gc.ACS_URCORNER, // верхний правый угол
	BlCorner: gc.ACS_LLCORNER, // нижний левый угол
	BrCorner: gc.ACS_LRCORNER, // нижний правый угол
	Vline:    gc.ACS_VLINE,    // вертикальная стенка
	Hline:    gc.ACS_HLINE,    // горизонтальная стенка
	Door:     gc.ACS_PLUS,     // проход

	EmptyRoom: '.', // комната

	Corridor: gc.ACS_CKBOARD, // коридор
	Player:   '@',            // игрок
	Exit:     'E',

	Zombie:         'z', // зомби
	Vampire:        'v', // вампир
	Ghost:          'g', // призрак
	Ogre:           'O', // огр
	Snake:          's', // змей
	InvisibleGhost: 0,   // невидимый призрак
	Mimic:          '^',
	RealMimic:      'm',

	Gold:            '$',
	Food:            '*',
	HealthPotion:    '%',
	StrengthPotion:  '%',
	DexterityPotion: '%',
	HealthScript:    '^',
	StrengthScript:  '^',
	DexterityScript: '^',
	Weapon:          '!',
}

var PixelsColors = map[int]int16{
	// Nothing:  0,
	UlCorner: 11, // верхний левый угол
	UrCorner: 11, // верхний правый угол
	BlCorner: 11, // нижний левый угол
	BrCorner: 11, // нижний правый угол
	Vline:    11, // вертикальная стенка
	Hline:    11, // горизонтальная стенка
	Door:     11, // проход

	// EmptyRoom: -1, // комната

	// Corridor: 11, // коридор

	Player: 6, // игрок
	Exit:   3,

	Zombie:    3, // зомби
	Vampire:   2, // вампир
	Ghost:     1, // призрак
	Ogre:      5, // огр
	Snake:     1, // змей
	Mimic:     7,
	RealMimic: 1,
	// InvisibleGhost: -1,   // невидимый призрак

	Gold:            7,
	Food:            7,
	HealthPotion:    7,
	StrengthPotion:  7,
	DexterityPotion: 7,
	HealthScript:    7,
	StrengthScript:  7,
	DexterityScript: 7,
	Weapon:          7,
}

const (
	InteractionMask   = 10000
	ObjectTypeMask    = 1000
	ObjectSubTypeMask = 100
)

const (
	//типы объектов с которыми невозможно взаимоействие
	Construction = 00
	//ничего
	Nothing = 000
	//стены
	UlCorner = 001
	UrCorner = 002
	BlCorner = 003
	BrCorner = 004
	Vline    = 005
	Hline    = 006

	//типы объектов с которыми возможно взаимоействие
	//по которым ходят
	FreeSpace = 10 //000
	//подтипы
	EmptyRoom = 100 //00
	Corridor  = 101
	Door      = 102

	//по которым не ходят, но атакуют
	Hero  = 11
	Enemy = 12

	//подтипы
	Player         = 110
	Zombie         = 120
	Vampire        = 121
	Ghost          = 122
	Ogre           = 123
	Snake          = 124
	Mimic          = 125
	InvisibleGhost = 126
	RealMimic      = 127

	//предметы, на них можно наступить и забрать
	Item = 13
	//подтипы
	Gold = 130
	Food = 131

	HealthPotion    = 132
	StrengthPotion  = 133
	DexterityPotion = 134

	HealthScript    = 135
	StrengthScript  = 136
	DexterityScript = 137

	Weapon = 138

	Exit           = 140
	Fog            = 999
	HighDifficulty = 1.3
	LowDifficulty  = 0.7
)

var NameTitleInventory = []string{
	"Foods",
	"Potions",
	"Scripts",
	"Weapons",
}
