package helpers

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCountItems(t *testing.T) {
	tests := []struct {
		name        string
		input       []string
		wantCounter map[string]int
		wantKeys    []string
	}{
		{
			name:        "counts item instances",
			input:       []string{"dog", "cat", "fish", "cat", "dog", "cat"},
			wantCounter: map[string]int{"dog": 2, "cat": 3, "fish": 1},
			wantKeys:    []string{"dog", "cat", "fish"},
		},
		{
			name:        "returns an empty map and keys when array is empty",
			input:       []string{},
			wantCounter: map[string]int{},
			wantKeys:    []string{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotCounter, gotKeys := CountItems(tt.input)

			assert.Equal(t, tt.wantCounter, gotCounter)
			assert.ElementsMatch(t, tt.wantKeys, gotKeys)
		})
	}
}

func TestSortMapByFrequency(t *testing.T) {
	tests := []struct {
		name         string
		keys         []string
		frequencyMap map[string]int
		descending   bool
		want         []string
	}{
		{
			name:         "sorts by descending frequency",
			keys:         []string{"fish", "dog", "cat"},
			frequencyMap: map[string]int{"dog": 2, "cat": 3, "fish": 1},
			descending:   true,
			want:         []string{"cat", "dog", "fish"},
		},
		{
			name:         "sorts by ascending frequency",
			keys:         []string{"cat", "fish", "dog"},
			frequencyMap: map[string]int{"dog": 2, "cat": 3, "fish": 1},
			descending:   false,
			want:         []string{"fish", "dog", "cat"},
		},
		{
			name:         "sorts equal frequencies alphabetically",
			keys:         []string{"cat", "dog", "fish"},
			frequencyMap: map[string]int{"dog": 2, "cat": 2, "fish": 1},
			descending:   true,
			want:         []string{"cat", "dog", "fish"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			keys := slices.Clone(tt.keys)

			SortKeysByFrequency(keys, tt.frequencyMap, tt.descending)

			assert.Equal(t, tt.want, keys)
		})
	}
}
