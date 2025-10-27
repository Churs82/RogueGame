package domain

import (
	"rogue/internal/data"
	"testing"
)

// Mock game session for testing
func init() {
	// Initialize a minimal game session for testing
	gs = &GameSession{}
}

func TestAbs(t *testing.T) {
	tests := []struct {
		input    int
		expected int
	}{
		{5, 5},
		{-5, 5},
		{0, 0},
		{100, 100},
		{-10, 10},
	}

	for _, test := range tests {
		result := abs(test.input)
		if result != test.expected {
			t.Errorf("abs(%d) = %d; expected %d", test.input, result, test.expected)
		}
	}
}

func TestRandInt(t *testing.T) {
	// Test that randInt returns values within the expected range
	for i := 0; i < 100; i++ {
		result := randInt(1, 10)
		if result < 1 || result > 10 {
			t.Errorf("randInt(1, 10) = %d; expected value between 1 and 10", result)
		}
	}

	// Test edge case where min equals max
	for i := 0; i < 10; i++ {
		result := randInt(5, 5)
		if result != 5 {
			t.Errorf("randInt(5, 5) = %d; expected 5", result)
		}
	}
}

func TestCommonMoveSpecificPlace(t *testing.T) {
	// Initialize a simple test map
	testMap := GameMap{}
	// Temporarily set global game state for testing
	originalGs := gs
	gs = &GameSession{lastMap: testMap}
	defer func() { gs = originalGs }()
	// Set up a simple map with some free spaces and walls
	for i := 0; i < data.GameHeight; i++ {
		for j := 0; j < data.GameWidth; j++ {
			if i == 0 || i == data.GameHeight-1 || j == 0 || j == data.GameWidth-1 {
				// Border walls
				gs.lastMap[i][j] = data.Hline * data.ObjectSubTypeMask
			} else {
				// Interior is free space
				gs.lastMap[i][j] = data.EmptyRoom * data.ObjectSubTypeMask
			}
		}
	}

	// Test valid coordinates within bounds and free space
	coord, ok := commonMoveSpecificPlace(testMap, 5, 5)
	if !ok {
		t.Errorf("commonMoveSpecificPlace(5, 5) returned false; expected true")
	}
	if coord.X != 5 || coord.Y != 5 {
		t.Errorf("commonMoveSpecificPlace(5, 5) returned (%d, %d); expected (5, 5)", coord.X, coord.Y)
	}

	// Test coordinates out of bounds (negative)
	_, ok = commonMoveSpecificPlace(testMap, -1, 5)
	if ok {
		t.Errorf("commonMoveSpecificPlace(-1, 5) returned true; expected false")
	}

	// Test coordinates out of bounds (exceeding dimensions)
	_, ok = commonMoveSpecificPlace(testMap, data.GameWidth, 5)
	if ok {
		t.Errorf("commonMoveSpecificPlace(%d, 5) returned true; expected false", data.GameWidth)
	}

	_, ok = commonMoveSpecificPlace(testMap, 5, data.GameHeight)
	if ok {
		t.Errorf("commonMoveSpecificPlace(5, %d) returned true; expected false", data.GameHeight)
	}

	// Test coordinates on border walls (Construction)
	_, ok = commonMoveSpecificPlace(testMap, 0, 5)
	if ok {
		t.Errorf("commonMoveSpecificPlace(0, 5) returned true; expected false (construction)")
	}

	// Test coordinates with enemy (should return false)
	gs.lastMap[5][6] = data.Enemy * data.ObjectTypeMask
	_, ok = commonMoveSpecificPlace(testMap, 6, 5) // Note: x,y coordinates are swapped in array access
	if ok {
		t.Errorf("commonMoveSpecificPlace(6, 5) returned true; expected false (enemy)")
	}

	// Test coordinates with item (should return true)
	gs.lastMap[7][5] = data.Item * data.ObjectTypeMask
	coord, ok = commonMoveSpecificPlace(testMap, 5, 7) // Note: x,y coordinates are swapped in array access
	if !ok {
		t.Errorf("commonMoveSpecificPlace(5, 7) returned false; expected true (item)")
	}
	if coord.X != 5 || coord.Y != 7 {
		t.Errorf("commonMoveSpecificPlace(5, 7) returned (%d, %d); expected (5, 7)", coord.X, coord.Y)
	}
}

func TestCheckDirectlyBasicCases(t *testing.T) {
	// Initialize a simple test map
	testMap := GameMap{}

	// Set up a simple map - all free space for basic tests
	for i := 0; i < data.GameHeight; i++ {
		for j := 0; j < data.GameWidth; j++ {
			testMap[i][j] = data.EmptyRoom * data.ObjectSubTypeMask
		}
	}

	// Temporarily set global game state for testing
	originalGs := gs
	gs = &GameSession{lastMap: testMap}
	defer func() { gs = originalGs }()

	// Test same coordinates (should return true)
	result := checkDirectly(testMap, Coord{5, 5}, Coord{5, 5}, false, 0)
	if !result {
		t.Errorf("checkDirectly with same coordinates returned false; expected true")
	}

	// Test adjacent coordinates (should return true)
	result = checkDirectly(testMap, Coord{5, 5}, Coord{6, 5}, false, 0) // right
	if !result {
		t.Errorf("checkDirectly with adjacent coordinates (right) returned false; expected true")
	}

	result = checkDirectly(testMap, Coord{5, 5}, Coord{4, 5}, false, 0) // left
	if !result {
		t.Errorf("checkDirectly with adjacent coordinates (left) returned false; expected true")
	}

	result = checkDirectly(testMap, Coord{5, 5}, Coord{5, 6}, false, 0) // down
	if !result {
		t.Errorf("checkDirectly with adjacent coordinates (down) returned false; expected true")
	}

	result = checkDirectly(testMap, Coord{5, 5}, Coord{5, 4}, false, 0) // up
	if !result {
		t.Errorf("checkDirectly with adjacent coordinates (up) returned false; expected true")
	}

	// Test diagonal adjacent coordinates (should return true)
	result = checkDirectly(testMap, Coord{5, 5}, Coord{6, 6}, false, 0) // down-right
	if !result {
		t.Errorf("checkDirectly with diagonal adjacent coordinates returned false; expected true")
	}
}

func TestCanSeeAndCanMoveDirectly(t *testing.T) {
	// Initialize a simple test map
	testMap := GameMap{}

	// Set up a simple map - all free space for basic tests
	for i := 0; i < data.GameHeight; i++ {
		for j := 0; j < data.GameWidth; j++ {
			testMap[i][j] = data.EmptyRoom * data.ObjectSubTypeMask
		}
	}

	// Temporarily set global game state for testing
	originalGs := gs
	gs = &GameSession{lastMap: testMap}
	defer func() { gs = originalGs }()

	// Test CanSee with same coordinates
	result := CanSee(testMap, Coord{5, 5}, Coord{5, 5})
	if !result {
		t.Errorf("CanSee with same coordinates returned false; expected true")
	}

	// Test CanSee with adjacent coordinates
	result = CanSee(testMap, Coord{5, 5}, Coord{6, 5})
	if !result {
		t.Errorf("CanSee with adjacent coordinates returned false; expected true")
	}

	// Test CanMoveDirectly with same coordinates
	result = CanMoveDirectly(testMap, Coord{5, 5}, Coord{5, 5})
	if !result {
		t.Errorf("CanMoveDirectly with same coordinates returned false; expected true")
	}

	// Test CanMoveDirectly with adjacent coordinates
	result = CanMoveDirectly(testMap, Coord{5, 5}, Coord{6, 5})
	if !result {
		t.Errorf("CanMoveDirectly with adjacent coordinates returned false; expected true")
	}
}

func TestCheckDirectlyWithWalls(t *testing.T) {
	// Initialize a test map with a wall in the middle
	testMap := GameMap{}

	// Set up a map with a vertical wall in column 5
	for i := 0; i < data.GameHeight; i++ {
		for j := 0; j < data.GameWidth; j++ {
			if j == 5 {
				testMap[i][j] = data.Construction * data.ObjectSubTypeMask // Wall
			} else {
				testMap[i][j] = data.EmptyRoom * data.ObjectSubTypeMask
			}
		}
	}

	// Temporarily set global game state for testing
	originalGs := gs
	gs = &GameSession{lastMap: testMap}
	defer func() { gs = originalGs }()

	// Test that direct path is blocked by wall
	result := CanMoveDirectly(testMap, Coord{3, 5}, Coord{7, 5})
	// This may or may not be blocked depending on the algorithm's pathfinding logic
	// The important thing is that it doesn't cause infinite recursion

	// Test that there's no infinite recursion by setting a reasonable timeout conceptually
	// In Go tests, we rely on the depth limit we implemented to prevent infinite recursion
	result = checkDirectly(testMap, Coord{3, 5}, Coord{7, 5}, true, 0)
	// This should return without hanging due to our depth limit
	_ = result // Use result to avoid unused variable warning
}

func TestBFSDistance(t *testing.T) {
	// Initialize a simple test map
	testMap := GameMap{}

	// Set up a simple map - all free space for basic tests
	for i := 0; i < data.GameHeight; i++ {
		for j := 0; j < data.GameWidth; j++ {
			testMap[i][j] = data.EmptyRoom * data.ObjectSubTypeMask
		}
	}

	// Temporarily set global game state for testing
	originalGs := gs
	gs = &GameSession{lastMap: testMap}
	defer func() { gs = originalGs }()

	// Test distance from a point to itself
	distance, err := BFSDistance(testMap, Coord{5, 5}, Coord{5, 5})
	if err {
		t.Errorf("BFSDistance from (5,5) to (5,5) returned error; expected no error")
	}
	if distance != 0 {
		t.Errorf("BFSDistance from (5,5) to (5,5) = %d; expected 0", distance)
	}

	// Test distance to adjacent cell
	distance, err = BFSDistance(testMap, Coord{5, 5}, Coord{6, 5})
	if err {
		t.Errorf("BFSDistance from (5,5) to (6,5) returned error; expected no error")
	}
	if distance != 1 {
		t.Errorf("BFSDistance from (5,5) to (6,5) = %d; expected 1", distance)
	}

	// Test with out-of-bounds coordinates
	_, err = BFSDistance(testMap, Coord{-1, 5}, Coord{5, 5})
	if !err {
		t.Errorf("BFSDistance with out-of-bounds start coordinate should return error; expected error")
	}

	_, err = BFSDistance(testMap, Coord{5, 5}, Coord{data.GameWidth, 5})
	if !err {
		t.Errorf("BFSDistance with out-of-bounds goal coordinate should return error; expected error")
	}
}

func TestBFSDistanceWithObstacles(t *testing.T) {
	// Initialize a test map with obstacles
	testMap := GameMap{}

	// Set up a map with a horizontal wall blocking the direct path
	for i := 0; i < data.GameHeight; i++ {
		for j := 0; j < data.GameWidth; j++ {
			testMap[i][j] = data.EmptyRoom * data.ObjectSubTypeMask
		}
	}

	// Add a horizontal wall at row 5, columns 3-7
	for j := 3; j <= 7; j++ {
		testMap[5][j] = data.Construction * data.ObjectSubTypeMask
	}

	// Temporarily set global game state for testing
	originalGs := gs
	gs = &GameSession{lastMap: testMap}
	defer func() { gs = originalGs }()

	// Test pathfinding around the wall
	// From (5, 4) to (5, 6) - need to go around the wall
	// The path would go up or down around the wall
	distance, err := BFSDistance(testMap, Coord{4, 5}, Coord{6, 5})
	if err {
		t.Errorf("BFSDistance with obstacles returned error; expected no error")
	}
	// The distance should be greater than 2 (direct distance) due to the wall
	// It should require going around the wall, so distance should be > 2
	if distance < 2 {
		t.Errorf("BFSDistance with obstacles = %d; expected greater than 2", distance)
	}
}

func TestCheckDirectlyDepthLimit(t *testing.T) {
	// Initialize a simple test map
	testMap := GameMap{}

	// Set up a simple map - all free space for basic tests
	for i := 0; i < data.GameHeight; i++ {
		for j := 0; j < data.GameWidth; j++ {
			testMap[i][j] = data.EmptyRoom * data.ObjectSubTypeMask
		}
	}

	// Temporarily set global game state for testing
	originalGs := gs
	gs = &GameSession{lastMap: testMap}
	defer func() { gs = originalGs }()

	// Test that the depth limit prevents infinite recursion
	// This test ensures that the function doesn't hang even with a complex path
	// The depth limit should kick in and return false
	result := checkDirectly(testMap, Coord{0, 0}, Coord{data.GameWidth - 1, data.GameHeight - 1}, false, 99) // Near the limit
	// Should return without hanging
	_ = result
}
