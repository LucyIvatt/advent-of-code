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
		pos := strings.Index(Cycle, currentWaypoint)

		substring := Cycle[pos+1:]

		totalDistance += strings.Index(substring, step) + 1

		currentWaypoint = step
	}

	return totalDistance
}

func partTwo(file helpers.InputFile) int {
	program := helpers.InputLines(file.Filename())[0]
	currentWaypoint := "r"
	totalDistance := 0

	counter, _ := helpers.CountItems(strings.Split(helpers.InputLines(file.Filename())[0], ""))

	// keep a counter of all instructions
	// for length of program, find best instruction, if any left use it

	for i, _ := range strings.Split(program, "") {
		fmt.Println("i", i)
		fmt.Println("counter", counter)
		validMoveFound := false
		idealMoveDist := 6
		for !validMoveFound {
			pos := strings.Index(Cycle, currentWaypoint)
			idealStep := string(Cycle[pos+idealMoveDist])

			if counter[idealStep] > 0 {
				fmt.Println("STEP FOUND", idealStep, " ADDED ", idealMoveDist)

				validMoveFound = true
				counter[idealStep] -= 1
				totalDistance += idealMoveDist
				currentWaypoint = idealStep

			} else {

				idealMoveDist -= 1
			}

		}

	}

	return totalDistance
}

func main() {
	helpers.RunDay(
		"Day 02: fulminating_farmland",
		partOne,
		partTwo,
	)
}
