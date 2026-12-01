package helpers

import (
	"cmp"
	"sort"
)

func CountItems[T comparable](input []T) (map[T]int, []T) {
	counter := make(map[T]int, len(input))

	for _, item := range input {
		counter[item]++
	}

	keys := make([]T, 0, len(counter))

	for key := range counter {
		keys = append(keys, key)
	}

	return counter, keys
}

func SortKeysByFrequency[T cmp.Ordered](keys []T, frequencyMap map[T]int, descending bool) {
	sort.Slice(keys, func(i, j int) bool {
		leftValue := frequencyMap[keys[i]]
		rightValue := frequencyMap[keys[j]]

		if leftValue != rightValue {
			if descending {
				return leftValue > rightValue
			}
			return leftValue < rightValue
		}

		return keys[i] < keys[j]
	})
}
