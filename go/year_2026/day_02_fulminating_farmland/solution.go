package main

import (
	"strings"

	"github.com/LucyIvatt/advent-of-code/go/helpers"
)

var waypoints = []string{"r", "o", "y", "g", "b", "v"}

var waypointPositions = map[string]int{
	"r": 0,
	"o": 1,
	"y": 2,
	"g": 3,
	"b": 4,
	"v": 5,
}

func getDistanceBetweenWaypoints(s, e string) int {
	start := waypointPositions[s]
	end := waypointPositions[e]
	n := len(waypoints)

	if start == end {
		return n
	}

	return (end - start + n) % n
}

func getWaypointAtDistance(s string, dist int) string {
	start := waypointPositions[s]
	n := len(waypoints)

	return waypoints[(start+dist)%n]
}

func partOne(file helpers.InputFile) int {
	program := helpers.SplitInputByNewline(file.Filename())[0]
	pos := "r"

	totalDistance := 0
	for _, step := range program {
		next := string(step)
		totalDistance += getDistanceBetweenWaypoints(pos, next)
		pos = next
	}

	return totalDistance
}

func partTwo(file helpers.InputFile) int {
	program := helpers.SplitInputByNewline(file.Filename())[0]
	pos := "r"

	counter := helpers.CountItems(strings.Split(program, ""))

	totalDistance := 0
	for range len(program) {
		idealMoveDist := 6

		for {
			idealStep := getWaypointAtDistance(pos, idealMoveDist)

			if counter[idealStep] > 0 {
				counter[idealStep]--
				pos = idealStep
				totalDistance += idealMoveDist
				break
			}

			idealMoveDist--
		}
	}

	return totalDistance
}

func main() {
	helpers.RunDay(
		"Day 02: fulminating_farmland",
		partOne,
		partTwo,
		[]helpers.InputFile{helpers.Example, helpers.Input},
	)
}
