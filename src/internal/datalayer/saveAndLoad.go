package datalayer

import (
	"encoding/json"
	"os"
	"rogue/internal/domain"
)

// Implementation approach:
// 1. Export necessary GameSession methods to access game state
// 2. Create serializable data structure (GameSaveData)
// 3. Serialize game state to JSON format
// 4. Write to file

func SaveGameSession(filename string) error {
	gs := domain.GetGameSession()
	data, err := json.MarshalIndent(gs, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(filename, data, 0644)
}

// LoadGameSession loads a game session from a JSON file
// This is a conceptual implementation showing what would be needed
//
// Implementation approach:
// 1. Read JSON from file
// 2. Unmarshal to GameSaveData structure
// 3. Reconstruct game state using domain methods
func LoadGameSession(filename string) error {
	data, err := os.ReadFile("saveGame.json")

	if err != nil {
		return err
	}

	return nil
}
