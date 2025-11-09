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

func (js *JSONSaver) LoadGame(gs *domain.GameSession) error {
	data, err := os.ReadFile("saveGame.json")
	if err != nil {
		return err
	}

	load := exportData{}
	if err := json.Unmarshal(data, &load); err != nil {
		return err
	}

	enemies := make([]domain.IEnemy, len(load.Level.Enemies))
	for i, e := range load.Level.Enemies {
		enemies[i] = createEnemyByType(e)
	}

	gs.LastMap = load.LastMap
	gs.Player = load.Player
	gs.Level.Enemies = enemies
	gs.Level.Items = load.Level.Items
	gs.Level.Exit = load.Level.Exit
	gs.Level.Index = load.Level.Index
	gs.Level.Rooms = load.Level.Rooms
	gs.Level.Connections = load.Level.Connections

	return err
}

func createEnemyByType(e *domain.Enemy) domain.IEnemy {
	switch e.GetName() {
	case "Snake":
		return &domain.Snake{Enemy: *e}
	case "Ogre":
		return &domain.Ogre{Enemy: *e}
	case "Ghost":
		return &domain.Ghost{Enemy: *e}
	case "Vampire":
		return &domain.Vampire{Enemy: *e}
	case "Zombie":
		return &domain.Zombie{Enemy: *e}
	default:
		return nil
	}
}
