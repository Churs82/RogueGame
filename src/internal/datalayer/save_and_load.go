package datalayer

import (
	"encoding/json"
	"os"
	"rogue/internal/domain"
)

type exportLvl struct {
	Rooms        []domain.Room
	Connections  []domain.Corridor
	Enemies      []Enemy
	Items        []domain.Item
	Exit         domain.Entity
	NumberLvl    uint
	VisitedCells map[domain.Coord]bool
}

type Enemy struct {
	Data  domain.IEnemy
	EType int
}

func (e *Enemy) UnmarshalJSON(data []byte) error {
	aux := &struct {
		EType int
		Data  json.RawMessage
	}{}
	if err := json.Unmarshal(data, aux); err != nil {
		return err
	}
	Enemy := domain.NewEnemy(aux.EType, domain.Coord{X: 0, Y: 0})
	if err := json.Unmarshal(aux.Data, Enemy); err != nil {
		return err
	}
	e.Data = Enemy
	return nil
}
func (js *JSONSaver) WriteSave() {
	gs := domain.GetGameSession()
	os.WriteFile("saveGame.json", gs.DataForSave, 0644)
}
func (js *JSONSaver) SaveGame() []byte {
	gs := domain.GetGameSession()

	// Convert enemies to json.RawMessage for proper serialization
	Enemies := make([]Enemy, len(gs.Level.Enemies))
	for i, enemy := range gs.Level.Enemies {
		Enemies[i] = Enemy{enemy, enemy.GetType()}
	}

	save := &exportData{
		Level: exportLvl{
			Rooms:        gs.Level.Rooms,
			Connections:  gs.Level.Connections,
			Enemies:      Enemies,
			Items:        gs.Level.Items,
			Exit:         gs.Level.Exit,
			NumberLvl:    gs.Level.NumberLvl,
			VisitedCells: gs.Level.VisitedCells,
		},
		Player:        gs.Player,
		ExploredMap:   gs.ExploredMap,
		ExploredRooms: gs.ExploredRooms,
	}

	data, err := json.MarshalIndent(save, "", "  ")
	if err != nil {
		//panic(err)
		return data
	}

	return data
}

func (js *JSONSaver) LoadGame(gs *domain.GameSession) error {
	data, err := os.ReadFile("saveGame.json")
	if err != nil {
		return err
	}

	load := exportData{}
	if err := json.Unmarshal(data, &load); err != nil {
		return err
	}

	Enemies := make([]domain.IEnemy, len(load.Level.Enemies))
	for i, enemy := range load.Level.Enemies {
		Enemies[i] = enemy.Data
	}

	gs.Player = load.Player
	gs.Level.Enemies = Enemies
	gs.Level.Items = load.Level.Items
	gs.Level.Exit = load.Level.Exit
	gs.Level.NumberLvl = load.Level.NumberLvl
	gs.Level.Rooms = load.Level.Rooms
	gs.Level.Connections = load.Level.Connections
	gs.ExploredRooms = load.ExploredRooms

	return nil
}

func (js *JSONSaver) DeleteSave() error {
	return os.Remove("saveGame.json")
}

func (js *JSONSaver) CheckSave() bool {
	_, err := os.Stat("saveGame.json")
	return err == nil
}

type exportData struct {
	Level         exportLvl
	Player        domain.Character
	ExploredMap   map[domain.Coord]bool
	ExploredRooms map[int]bool
}

type JSONSaver struct{}
