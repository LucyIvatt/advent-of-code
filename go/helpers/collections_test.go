package helpers

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGetKeysOfMap(t *testing.T) {
	itemMap := map[string]int{"foo": 1, "bar": 2}

	got := GetKeysOfMap(itemMap)

	assert.ElementsMatch(t, []string{"foo", "bar"}, got)
}

func TestReduce(t *testing.T) {
	nums := []int{1, 2, 3, 4}

	got := Reduce(nums, 5, func(acc int, num int) int { return acc + num })

	assert.Equal(t, 15, got)
}

func TestReduceEmptySlice(t *testing.T) {
	got := Reduce([]int{}, 5, func(acc, num int) int {
		return acc + num
	})

	assert.Equal(t, 5, got)
}
