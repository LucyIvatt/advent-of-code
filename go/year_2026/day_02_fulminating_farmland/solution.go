package main

import (
	"fmt"
	"strings"

	"github.com/LucyIvatt/advent-of-code/go/helpers"
)

const Cycle = "roygbvroygbv"

func partOne(file helpers.InputFile) int {
	program := helpers.InputLines(file.Filename())[0]
	currentWaypoint := "r"
	totalDistance := 0

	for _, step := range strings.Split(program, "") {
		fmt.Println("step", step)

		pos := strings.Index(Cycle, currentWaypoint)
		fmt.Println("pos in cycle", pos)

		substring := Cycle[pos+1:]
		fmt.Println("substring of cycle", substring)

		totalDistance += strings.Index(substring, step) + 1
		fmt.Println("added distance", strings.Index(step, substring)+1)

		currentWaypoint = step

		fmt.Println("totalDistance", totalDistance)
	}

	return totalDistance
}

func partTwo(file helpers.InputFile) int {
	//	input := helpers.InputLines(file.Filename())

	return 0
}

func main() {
	helpers.RunDay(
		"Day 02: fulminating_farmland",
		partOne,
		partTwo,
	)
}
