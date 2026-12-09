package main

import (
	"slices"

	"github.com/LucyIvatt/advent-of-code/go/helpers"
)

const wildcard = '?'

func instructionMatches(instruction, colours []byte) bool {
	for i, colour := range colours {
		if instruction[i] == wildcard {
			instruction[i] = colour
		} else if colour != wildcard && colour != instruction[i] {
			return false
		}
	}
	return true
}

func getInstructionCountForBarcode(barcode string) int {
	colours := []byte(barcode)

	for length := 1; length <= len(colours); length++ {
		instruction := slices.Clone(colours[:length])
		matches := true
		for start := length; start < len(colours); start += length {
			end := min(start+length, len(colours))

			if !instructionMatches(instruction, colours[start:end]) {
				matches = false
				break
			}

		}
		if matches {
			return length
		}
	}
	panic("Unreachable - not a valid instruction")
}

func partOne(file helpers.InputFile) int {
	return helpers.Reduce(helpers.SplitInputOnNewline(file.Filename()), 0, func(acc int, barcode string) int {
		return acc + getInstructionCountForBarcode(barcode)
	})
}

func partTwo(file helpers.InputFile) int {
	return getInstructionCountForBarcode(helpers.JoinInputOnNewline(file.Filename()))
}

func main() {
	helpers.RunDay(
		"Day 04: perilous_pier",
		partOne,
		partTwo,
		[]helpers.InputFile{helpers.Example, helpers.Input},
	)
}
