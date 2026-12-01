package main

import (
	"sort"
	"strconv"

	"github.com/LucyIvatt/advent-of-code/go/helpers"
)

func getIdCounts(input []string) (map[string]int, []string) {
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

func partOne(file helpers.InputFile) int {
	input := helpers.InputLines(file.Filename())
	counts, keys := getIdCounts(input)

	sort.SliceStable(keys, func(i, j int) bool {
		return counts[keys[i]] > counts[keys[j]]
	})

	ans := 1
	for _, v := range keys[:3] {
		thing, err := strconv.Atoi(v)
		if err != nil {
			panic(err)
		}
		ans *= thing
	}
	return ans
}

func partTwo(file helpers.InputFile) int {
	input := helpers.InputLines(file.Filename())
	counts, keys := getIdCounts(input)

	sort.SliceStable(keys, func(i, j int) bool {
		return counts[keys[i]] < counts[keys[j]]
	})

	ans := 1
	for _, v := range keys[:3] {
		thing, err := strconv.Atoi(v)
		if err != nil {
			panic(err)
		}
		ans *= thing
	}
	return ans
}

func main() {
	helpers.RunDay(
		"Day 01: dusty_shed",
		partOne,
		partTwo,
	)
}
