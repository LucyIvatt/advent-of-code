package main

import (
	"github.com/LucyIvatt/advent-of-code/go/helpers"
)

func solve(file helpers.InputFile, descending bool) int {
	input := helpers.SplitInputByNewline(file.Filename())

	counter := helpers.CountItems(input)
	keys := helpers.GetKeysOfMap(counter)

	helpers.SortKeysByFrequency(keys, counter, descending)

	return helpers.ProductOfFirstN(keys, helpers.ParseInt, 3)
}

func partOne(file helpers.InputFile) int {
	return solve(file, true)
}

func partTwo(file helpers.InputFile) int {
	return solve(file, false)
}

func main() {
	helpers.RunDay(
		"Day 01: dusty_shed",
		partOne,
		partTwo,
		[]helpers.InputFile{helpers.Example, helpers.Input},
	)
}
