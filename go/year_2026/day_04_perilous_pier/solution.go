package main

import (
	"fmt"

	"github.com/LucyIvatt/advent-of-code/go/helpers"
)

// take the first character, split the rest of the string into sub chars of the same length (allowing last to be less)
// check all substrings are equal (allowing for wild cards and diff lengths)
// if not, add next char to substring to be checked & iterate

// match = colour is a rune, or colour matches instruyction

func instructionMatches(instruction []rune, colours []rune) bool {
	for i, colour := range colours {
		if instruction[i] == rune('?') && colour != rune('?') {
			instruction[i] = colour
			continue
		}
		if colour == rune('?') || instruction[i] == colour {
			continue
		} else {
			return false
		}
	}
	return true
}

func partOne(file helpers.InputFile) int {
	input := helpers.SplitInputOnNewline(file.Filename())
	totalInstructions := 0

	for _, line := range input {
		cursor := 0
		foundMatch := false

		for !foundMatch {
			instruction := []rune(line[:cursor+1])
			remainingColours := []rune(line[cursor+1:])
			instructionLength := len(instruction)

			var chunks [][]rune
			for i := 0; i < len(remainingColours); i += instructionLength {
				end := min(i+instructionLength, len(remainingColours))

				chunks = append(chunks, remainingColours[i:end])
			}

			allMatch := true
			for _, chunk := range chunks {
				fmt.Println("chunk", string(chunk))
				if !instructionMatches(instruction, chunk) {
					// fmt.Println("false - no match")
					allMatch = false
					break
				}

			}

			if allMatch {
				foundMatch = true
				totalInstructions += len(instruction)
			}

			cursor++
		}

	}

	return totalInstructions
}

func partTwo(file helpers.InputFile) int {
	input := helpers.JoinInputOnNewline(file.Filename())

	fmt.Println(input)
	totalInstructions := 0

	cursor := 0
	foundMatch := false

	for !foundMatch {
		instruction := []rune(input[:cursor+1])
		remainingColours := []rune(input[cursor+1:])
		instructionLength := len(instruction)

		var chunks [][]rune
		for i := 0; i < len(remainingColours); i += instructionLength {
			end := min(i+instructionLength, len(remainingColours))

			chunks = append(chunks, remainingColours[i:end])
		}

		allMatch := true
		for _, chunk := range chunks {
			fmt.Println("chunk", string(chunk))
			if !instructionMatches(instruction, chunk) {
				allMatch = false
				break
			}

		}

		if allMatch {
			foundMatch = true
			totalInstructions += len(instruction)
			fmt.Println("FINAL INSTRUCTION - ", string(instruction))
		}

		cursor++
	}

	return totalInstructions
}

func main() {
	helpers.RunDay(
		"Day 04: perilous_pier",
		partOne,
		partTwo,
		[]helpers.InputFile{helpers.Input},
	)
}
