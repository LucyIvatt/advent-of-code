package main

import (
	"fmt"

	"github.com/LucyIvatt/advent-of-code/go/helpers"
)

type Position struct {
	X int
	Y int
}

func buildMatrix(input []string) [][]string {
	matrix := make([][]string, len(input))

	for i, line := range input {
		matrix[i] = make([]string, len(line))

		for j, element := range line {
			matrix[i][j] = string(element)
		}
	}
	return matrix
}

func partOne(file helpers.InputFile) int {
	input := helpers.InputLines(file.Filename())

	matrix := buildMatrix(input)
	count := 0

	for x, y := range matrix {
		fmt.Println(x, y)
	}

	topLeftPossibilities := []Position{}

	// find possible top left cells
	for i := 0; i < len(matrix)-1; i++ {
		for j := 0; j < len(matrix[i])-1; j++ {
			if matrix[i][j] == "#" {
				topLeftPossibilities = append(topLeftPossibilities, Position{X: i, Y: j})
			}
		}
	}

	squarePossibilities := [][2]Position{}

	// find possible bottom right cells:
	for _, position := range topLeftPossibilities {
		for i, j := position.X+1, position.Y+1; i < len(matrix) && j < len(matrix[i]); i, j = i+1, j+1 {
			if matrix[i][j] == "#" {
				squarePossibilities = append(
					squarePossibilities,
					[2]Position{
						position,
						{X: i, Y: j},
					},
				)
			}

		}
	}

	for _, coords := range squarePossibilities {
		topLeft := coords[0]
		bottomRight := coords[1]

		topRight := Position{topLeft.X, bottomRight.Y}
		bottomLeft := Position{bottomRight.X, topLeft.Y}

		if matrix[topRight.X][topRight.Y] == "#" && matrix[bottomLeft.X][bottomLeft.Y] == "#" {
			count++
			fmt.Println("found square at - ", topLeft, topRight, bottomLeft, bottomRight)
		}
	}

	fmt.Println("squarePossibilities", squarePossibilities)

	return count
}

// loop across top left cells (can ignore last column and last row) - get coords of all possible top left corners
// loop across possible bottom right cells anything right & below of it
// for all possible pairings, check the other corners, if populated increase count?

func partTwo(file helpers.InputFile) int {
	//	input := helpers.InputLines(file.Filename())

	return 0
}

func main() {
	helpers.RunDay(
		"Day 03: foggy_forest",
		partOne,
		partTwo,
	)
}
