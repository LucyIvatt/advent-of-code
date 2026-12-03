package helpers

func GetKeysOfMap[K comparable, V any](itemMap map[K]V) []K {
	keys := make([]K, 0, len(itemMap))

	for key := range itemMap {
		keys = append(keys, key)
	}

	return keys
}
