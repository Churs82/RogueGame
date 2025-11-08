package datalayer

import (
	"encoding/json"
	"os"
	"rogue/internal/domain"
)

type exportLvl struct {
	Rooms       []domain.Room
	Connections []domain.Corridor
	Enemies     []*domain.Enemy
	Items       []domain.Item
	Exit        domain.Entity
	Index       uint
}

type exportData struct {
	Level   exportLvl
	Player  domain.Character
	LastMap domain.GameMap
}

type JSONSaver struct{}

func (js *JSONSaver) SaveGame() error {
	gs := domain.GetGameSession()

	enemies := make([]*domain.Enemy, len(gs.Level.Enemies))
	for i, e := range gs.Level.Enemies {
		enemies[i] = e.Me()
	}

	save := &exportData{
		Level: exportLvl{
			Rooms:       gs.Level.Rooms,
			Connections: gs.Level.Connections,
			Enemies:     enemies,
			Items:       gs.Level.Items,
			Exit:        gs.Level.Exit,
			Index:       gs.Level.Index,
		},
		Player:  gs.Player,
		LastMap: gs.LastMap,
	}

	data, err := json.MarshalIndent(save, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile("saveGame.json", data, 0644)
}

// LoadGameSession loads a game session from a JSON file
// This is a conceptual implementation showing what would be needed
//
// Implementation approach:
// 1. Read JSON from file
// 2. Unmarshal to GameSaveData structure
// 3. Reconstruct game state using domain methods
func LoadGameSession(filename string) error {
	//data, err := os.ReadFile("saveGame.json")
	//
	//if err != nil {
	//	return err
	//}

	return nil
}
