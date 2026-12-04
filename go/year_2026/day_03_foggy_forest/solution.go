package main

import (
	"github.com/LucyIvatt/advent-of-code/go/helpers"
)

type Square [4]helpers.Position

func isTreeSquare(grid helpers.Grid, square Square) bool {
	for _, position := range square {
		if !grid.CellIs(position, "#") {
			return false
		}
	}

	return true
}

func partOne(file helpers.InputFile) int {
	grid := helpers.BuildGridFromInput(file.Filename())
	squareCount := 0

	for y, row := range grid {
		for x, cell := range row {
			if cell != "#" {
				continue
			}

			corner := helpers.Position{X: x, Y: y}

			for opposite := corner.Offset(1, 1); grid.InBounds(opposite); opposite = opposite.Offset(1, 1) {

				topRight := helpers.Position{X: opposite.X, Y: corner.Y}
				bottomLeft := helpers.Position{X: corner.X, Y: opposite.Y}

				square := Square{
					corner,
					topRight,
					bottomLeft,
					opposite,
				}

				if isTreeSquare(grid, square) {
					squareCount++
				}

			}

		}
	}

	return squareCount
}

func partTwo(file helpers.InputFile) int {
	grid := helpers.BuildGridFromInput(file.Filename())

	trees := []helpers.Position{}

	for y, row := range grid {
		for x, cell := range row {
			if cell == "#" {
				trees = append(trees, helpers.Position{X: x, Y: y})
			}
		}
	}

	squares := make(map[Square]struct{})

	for i, first := range trees {
		for _, second := range trees[i+1:] {
			dx := first.X - second.X
			dy := first.Y - second.Y

			for _, direction := range [2]int{1, -1} {
				perpendicular := helpers.Position{X: -dy * direction, Y: dx * direction}

				third := first.Offset(perpendicular.X, perpendicular.Y)
				fourth := second.Offset(perpendicular.X, perpendicular.Y)

				square := Square{first, second, third, fourth}

				if isTreeSquare(grid, square) {
					helpers.SortPositionArray(square[:])
					squares[square] = struct{}{}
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
		[]helpers.InputFile{helpers.Example, helpers.Input},
	)
}
