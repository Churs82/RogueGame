package data

// размеры окон
const (
	MainWindowWidth  = 120
	MainWindowHeight = 54

	GameWidth  = (MainWindowWidth - 10)
	GameHeight = (MainWindowHeight - 6)

	RoomWidht  = (GameWidth / 3)
	RoomHeight = (GameHeight / 3)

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

var Pixels = map[int]string{
	0: " ",
	1: "╔", // верхний правый угол
	2: "╗", // верхний левый угол
	3: "╚", // нижний правый угол
	4: "╝", // нижний левый угол
	5: "║", // вертикальная стенка
	6: "═", // горизонтальная стенка
	7: "╬", // проход

	100: ".", // комната

	101: "▓", // коридор
}
