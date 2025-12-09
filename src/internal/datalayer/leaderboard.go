package datalayer

import (
	"encoding/json"
	"os"
	"rogue/internal/domain"
	"sort"
)

/* В игре собирается и отображается в отдельном представлении статистика всех прохождений,
отсортированная по количеству набранных сокровищ:

количество сокровищ,
достигнутый уровень,
количество побежденных противников,
количество съеденной еды,
количество выпитых эликсиров,
количество прочитанных свитков,
количество нанесенных и пропущенных ударов,
количество пройденных клеток.

*/

// LeaderboardEntry represents a single entry in the leaderboard
type LeaderboardEntry struct {
	PlayerName      string `json:"player_name"`
	GoldCollected   uint   `json:"gold_collected"`
	DungeonLevel    uint   `json:"dungeon_level"`
	EnemiesDefeated uint   `json:"enemies_defeated"`
	FoodEaten       uint   `json:"food_eaten"`
	ElixirsDrunk    uint   `json:"elixirs_drunk"`
	SpellsRead      uint   `json:"spells_read"`
	HitsGiven       uint   `json:"hits_given"`
	HitsMissed      uint   `json:"hits_missed"`
	VisitedCells    uint   `json:"visited_cells"`
}

// Leaderboard manages the top 20 high scores
type Leaderboard struct {
	Entries []LeaderboardEntry `json:"entries"`
}

const (
	MaxLeaderboardEntries = 20
	LevelThreshold        = 22
)

// NewLeaderboard creates a new empty leaderboard
func NewLeaderboard() *Leaderboard {
	return &Leaderboard{
		Entries: make([]LeaderboardEntry, 0),
	}
}

// LoadLeaderboard loads the leaderboard from file
func LoadLeaderboard(filename string) (*Leaderboard, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		// If file doesn't exist, return a new empty leaderboard
		if os.IsNotExist(err) {
			return NewLeaderboard(), nil
		}
		return nil, err
	}

	var leaderboard Leaderboard
	if err := json.Unmarshal(data, &leaderboard); err != nil {
		return nil, err
	}

	return &leaderboard, nil
}

// Save saves the leaderboard to file
func (lb *Leaderboard) Save(filename string) error {
	data, err := json.MarshalIndent(lb, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(filename, data, 0644)
}

// AddOrUpdateEntry adds a new entry or updates an existing one if the player has more gold
func (lb *Leaderboard) AddOrUpdateEntry(lbe LeaderboardEntry) {
	// Check if player already exists in the leaderboard
	playerIndex := -1
	for i, entry := range lb.Entries {
		if entry.PlayerName == lbe.PlayerName {
			playerIndex = i
			break
		}
	}

	// If player exists and the new score is not better, do nothing
	if playerIndex != -1 && lb.Entries[playerIndex].GoldCollected >= lbe.GoldCollected {
		return
	}

	if playerIndex != -1 {
		// Update existing entry
		lb.Entries[playerIndex] = lbe
	} else {
		// Add new entry
		lb.Entries = append(lb.Entries, lbe)
	}

	// Sort entries by gold collected (descending)
	sort.Slice(lb.Entries, func(i, j int) bool {
		return lb.Entries[i].GoldCollected > lb.Entries[j].GoldCollected
	})

	// Keep only top 20 entries
	if len(lb.Entries) > MaxLeaderboardEntries {
		lb.Entries = lb.Entries[:MaxLeaderboardEntries]
	}
}

// GetTopEntries returns the top entries from the leaderboard
func (lb *Leaderboard) GetTopEntries() []LeaderboardEntry {
	return lb.Entries
}

// LeaderboardManagerImpl implements the LeaderboardManager interface from the domain layer
type LeaderboardManagerImpl struct{}

// AddPlayerToLeaderboard implements the LeaderboardManager interface
func (lbm *LeaderboardManagerImpl) AddPlayerToLeaderboard(player *domain.Character) {
	if player == nil {
		return
	}

	// Load the existing leaderboard
	leaderboard := lbm.GetLeaderboard()

	// Add or update the player's entry in the leaderboard
	leaderboard.AddOrUpdateEntry(LeaderboardEntry{
		PlayerName:      player.Name,
		GoldCollected:   player.Gold,
		DungeonLevel:    player.GetLevel(),
		VisitedCells:    player.GetVisitedCells(),
		EnemiesDefeated: player.EnemiesDefeated,

		FoodEaten:    player.FoodEaten,
		ElixirsDrunk: player.ElixirsDrunk,
		SpellsRead:   player.SpellsRead,

		HitsGiven:  player.HitsGiven,
		HitsMissed: player.HitsMissed,
	})

	// Save the updated leaderboard
	leaderboard.Save("leaderboard.json")
}

func (lbm *LeaderboardManagerImpl) GetLeaderboard() *Leaderboard {
	// Load the existing leaderboard
	leaderboard, err := LoadLeaderboard("leaderboard.json")
	if err != nil {
		// If there's an error loading the leaderboard, create a new one
		leaderboard = NewLeaderboard()
	}

	return leaderboard
}
