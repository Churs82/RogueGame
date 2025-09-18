package data

import (
	gc "github.com/rthornton128/goncurses"
)

// размеры окон
const (
	MainWindowWidth  = 102
	MainWindowHeight = 42

	GameWidth  = (MainWindowWidth - 2)
	GameHeight = (MainWindowHeight - 6)

	RoomMinHeight = 2
	RoomMinWidth  = 2

	NumRoomsX = 3
	NumRoomsY = 3
	NumRooms  = NumRoomsX * NumRoomsY
)

// стартовые значения
const (
	StartHealth    = 10
	StartDexterity = 10
	StartStrength  = 10
)

// отображения

var Pixels = map[int]gc.Char{
	0: ' ',
	1: gc.ACS_ULCORNER, // верхний левый угол
	2: gc.ACS_URCORNER, // верхний правый угол
	3: gc.ACS_LLCORNER, // нижний левый угол
	4: gc.ACS_LRCORNER, // нижний правый угол
	5: gc.ACS_VLINE,    // вертикальная стенка
	6: gc.ACS_HLINE,    // горизонтальная стенка
	7: gc.ACS_PLUS,     // проход

	100: '.', // комната

	101: gc.ACS_CKBOARD, // коридор
}
