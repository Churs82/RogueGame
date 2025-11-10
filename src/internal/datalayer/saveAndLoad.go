package datalayer

import (
	"encoding/json"
	"fmt"
	"os"
	"rogue/internal/domain"
)

type exportLvl struct {
	Rooms       []domain.Room
	Connections []domain.Corridor
	Enemies     []domain.IEnemy
	Items       []domain.Item
	Exit        domain.Entity
	Index       uint
}

func (js *JSONSaver) SaveGame() error {
	gs := domain.GetGameSession()

	// Convert enemies to json.RawMessage for proper serialization
	var enemyMessages []json.RawMessage
	for _, enemy := range gs.Level.Enemies {
		enemyData, err := json.Marshal(enemy)
		if err != nil {
			return err
		}
		enemyMessages = append(enemyMessages, enemyData)
	}

	save := &exportData{
		Level: exportLvl{
			Rooms:       gs.Level.Rooms,
			Connections: gs.Level.Connections,
			Enemies:     gs.Level.Enemies,
			Items:       gs.Level.Items,
			Exit:        gs.Level.Exit,
			Index:       gs.Level.Index,
		},
		Player: gs.Player,
	}

	data, err := json.MarshalIndent(save, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile("saveGame.json", data, 0644)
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

	// Convert json.RawMessage back to IEnemy interfaces
	var enemies []domain.IEnemy
	for _, enemyData := range load.Level.Enemies {
		var enemyMap map[string]interface{}
		if err := json.Unmarshal(enemyData, &enemyMap); err != nil {
			return err
		}

		enemyType, ok := enemyMap["type"].(string)
		if !ok {
			return fmt.Errorf("enemy type not found in data")
		}

		var enemy domain.IEnemy
		switch enemyType {
		case "Zombie":
			enemy = &domain.Zombie{}
		case "Vampire":
			enemy = &domain.Vampire{}
		case "Ghost":
			enemy = &domain.Ghost{}
		case "Ogre":
			enemy = &domain.Ogre{}
		case "Snake":
			enemy = &domain.Snake{}
		default:
			return fmt.Errorf("unknown enemy type: %s", enemyType)
		}

		// Unmarshal the data into the proper enemy type
		if err := json.Unmarshal(enemyData, enemy); err != nil {
			return err
		}

		enemies = append(enemies, enemy)
	}

	gs.Player = load.Player
	gs.Level.Enemies = enemies
	gs.Level.Items = load.Level.Items
	gs.Level.Exit = load.Level.Exit
	gs.Level.Index = load.Level.Index
	gs.Level.Rooms = load.Level.Rooms
	gs.Level.Connections = load.Level.Connections

	return nil
}

type exportData struct {
	Level  exportLvl
	Player domain.Character
}

type JSONSaver struct{}
