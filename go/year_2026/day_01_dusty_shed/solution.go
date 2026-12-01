package main

import (
	"sort"
	"strconv"

	"github.com/LucyIvatt/advent-of-code/go/helpers"
)

func getIdCountMap(input []string) (map[string]int, []string) {
	counts := make(map[string]int)

	for _, element := range input {
		counts[element]++
	}

	keys := make([]string, 0, len(counts))
	for key := range counts {
		keys = append(keys, key)
	}

	return counts, keys
}

func sortIds(asc bool, counts map[string]int, keys []string) {
	if !asc {
		sort.SliceStable(keys, func(i, j int) bool {
			return counts[keys[i]] > counts[keys[j]]
		})
	} else {
		sort.SliceStable(keys, func(i, j int) bool {
			return counts[keys[i]] < counts[keys[j]]
		})
	}
}

func multiplyFirstItems(n int, array []string) int {
	ans := 1
	for _, v := range array[:n] {
		thing, err := strconv.Atoi(v)
		if err != nil {
			panic(err)
		}
		ans *= thing
	}
	return ans

}

func partOne(file helpers.InputFile) int {
	input := helpers.InputLines(file.Filename())
	counts, keys := getIdCountMap(input)

	sortIds(false, counts, keys)
	return multiplyFirstItems(3, keys)

}

func partTwo(file helpers.InputFile) int {
	input := helpers.InputLines(file.Filename())
	counts, keys := getIdCountMap(input)

	sortIds(true, counts, keys)
	return multiplyFirstItems(3, keys)
}

func main() {
	helpers.RunDay(
		"Day 01: dusty_shed",
		partOne,
		partTwo,
	)
}
