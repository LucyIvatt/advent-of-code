package helpers

func GetKeysOfMap[K comparable, V any](itemMap map[K]V) []K {
	keys := make([]K, 0, len(itemMap))

	for key := range itemMap {
		keys = append(keys, key)
	}

	return keys
}

// https://vitaneri.com/posts/implementing-map-filter-and-reduce-using-generic-in-go
func Reduce[T1, T2 any](s []T1, accumulator T2, f func(T2, T1) T2) T2 {
	r := accumulator
	for _, v := range s {
		r = f(r, v)
	}
	return r
}

func Permutations[T any](items []T, maxLen int) [][]T {
	var results [][]T

	var generate func(current []T)

	generate = func(current []T) {
		if len(current) > 0 {
			perm := make([]T, len(current))
			copy(perm, current)
			results = append(results, perm)
		}

		if len(current) == maxLen {
			return
		}

		for _, item := range items {
			generate(append(current, item))
		}
	}

	generate(nil)
	return results
}
