package helpers

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPosition_Offset(t *testing.T) {
	position := Position{X: 2, Y: 3}

	result := position.Offset(4, -1)

	assert.Equal(t, Position{X: 6, Y: 2}, result)
}

func TestSortPositionArray(t *testing.T) {
	positions := []Position{
		{X: 3, Y: 2},
		{X: 1, Y: 4},
		{X: 1, Y: 2},
		{X: 2, Y: 1},
	}

	SortPositionArray(positions)

	assert.Equal(t, []Position{
		{X: 1, Y: 2},
		{X: 1, Y: 4},
		{X: 2, Y: 1},
		{X: 3, Y: 2},
	}, positions)
}

func TestGrid_InBounds(t *testing.T) {
	grid := Grid{
		{"A", "B", "C"},
		{"D", "E", "F"},
	}

	tests := []struct {
		name     string
		position Position
		expected bool
	}{
		{"top left", Position{0, 0}, true},
		{"bottom right", Position{2, 1}, true},
		{"negative X", Position{-1, 0}, false},
		{"negative Y", Position{0, -1}, false},
		{"X out of bounds", Position{3, 0}, false},
		{"Y out of bounds", Position{0, 2}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, grid.InBounds(tt.position))
		})
	}
}

func TestGrid_CellIs(t *testing.T) {
	grid := Grid{
		{"A", "B", "C"},
		{"D", "E", "F"},
	}

	tests := []struct {
		name     string
		position Position
		value    string
		expected bool
	}{
		{"matching cell", Position{0, 0}, "A", true},
		{"different value", Position{0, 0}, "B", false},
		{"out of bounds X", Position{3, 0}, "A", false},
		{"out of bounds Y", Position{0, 2}, "A", false},
		{"negative X position", Position{-1, 0}, "A", false},
		{"negative Y position", Position{-1, 0}, "A", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, grid.CellIs(tt.position, tt.value))
		})
	}
}
