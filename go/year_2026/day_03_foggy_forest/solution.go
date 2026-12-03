package main

import (
	"sort"

	"github.com/LucyIvatt/advent-of-code/go/helpers"
)

type Position struct {
	I int
	J int
}

type Square [4]Position

type Edge [2]Position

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

func normalise(positions []Position) {
	sort.Slice(positions, func(i, j int) bool {
		if positions[i].J == positions[j].J {
			return positions[i].I < positions[j].I
		}

		return positions[i].J < positions[j].J
	})
}

func partOne(file helpers.InputFile) int {
	input := helpers.InputLines(file.Filename())

	matrix := buildMatrix(input)
	count := 0

	topLeftPossibilities := []Position{}

	// find possible top left cells
	for i := 0; i < len(matrix)-1; i++ {
		for j := 0; j < len(matrix[i])-1; j++ {
			if matrix[i][j] == "#" {
				topLeftPossibilities = append(topLeftPossibilities, Position{I: i, J: j})
			}
		}
	}

	squarePossibilities := [][2]Position{}

	// find possible bottom right cells:
	for _, position := range topLeftPossibilities {
		for i, j := position.I+1, position.J+1; i < len(matrix) && j < len(matrix[i]); i, j = i+1, j+1 {
			if matrix[i][j] == "#" {
				squarePossibilities = append(
					squarePossibilities,
					[2]Position{
						position,
						{I: i, J: j},
					},
				)
			}

		}
	}

	for _, coords := range squarePossibilities {
		topLeft := coords[0]
		bottomRight := coords[1]

		topRight := Position{topLeft.I, bottomRight.J}
		bottomLeft := Position{bottomRight.I, topLeft.J}

		if matrix[topRight.I][topRight.J] == "#" && matrix[bottomLeft.I][bottomLeft.J] == "#" {
			count++
		}
	}

	return count
}

func partTwo(file helpers.InputFile) int {
	input := helpers.InputLines(file.Filename())

	matrix := buildMatrix(input)
	squares := make(map[Square]struct{})
	seenEdges := make(map[Edge]struct{})

	for i := 0; i < len(matrix); i++ {
		for j := 0; j < len(matrix[i]); j++ {
			if matrix[i][j] == "#" {
				firstPos := Position{i, j}
				for k := 0; k < len(matrix); k++ {
					for l := 0; l < len(matrix[k]); l++ {
						if matrix[k][l] == "#" && !(k == i && l == j) {
							secondPos := Position{k, l}

							edge := Edge{firstPos, secondPos}
							normalise(edge[:])

							if _, exists := seenEdges[edge]; exists {
								continue
							}

							seenEdges[edge] = struct{}{}

							di := i - k
							dj := j - l

							sq1c1 := Position{I: i - dj, J: j + di}
							sq1c2 := Position{I: k - dj, J: l + di}

							if sq1c1.I >= 0 &&
								sq1c1.I < len(matrix) &&
								sq1c1.J >= 0 &&
								sq1c1.J < len(matrix[sq1c1.I]) &&
								sq1c2.I >= 0 &&
								sq1c2.I < len(matrix) &&
								sq1c2.J >= 0 &&
								sq1c2.J < len(matrix[sq1c2.I]) {
								{
									if matrix[sq1c1.I][sq1c1.J] == "#" && matrix[sq1c2.I][sq1c2.J] == "#" {
										square := Square{
											sq1c1,
											sq1c2,
											Position{i, j},
											Position{k, l},
										}
										normalise(square[:])

										if _, exists := squares[square]; !exists {
											squares[square] = struct{}{}
										}

									}
								}

								sq2c1 := Position{I: i + dj, J: j - di}
								sq2c2 := Position{I: k + dj, J: l - di}

								if sq2c1.I >= 0 &&
									sq2c1.I < len(matrix) &&
									sq2c1.J >= 0 &&
									sq2c1.J < len(matrix[sq2c1.I]) &&
									sq2c2.I >= 0 &&
									sq2c2.I < len(matrix) &&
									sq2c2.J >= 0 &&
									sq2c2.J < len(matrix[sq2c2.I]) {
									{
										if matrix[sq2c1.I][sq2c1.J] == "#" && matrix[sq2c2.I][sq2c2.J] == "#" {
											square := Square{
												sq2c1,
												sq2c2,
												Position{i, j},
												Position{k, l},
											}
											normalise(square[:])

											if _, exists := squares[square]; !exists {
												squares[square] = struct{}{}
											}

										}
									}

								}

							}
						}
					}
				}
			}
		}
	}
	return len(squares)
}

func main() {
	helpers.RunDay(
		"Day 03: foggy_forest",
		partOne,
		partTwo,
	)
}
