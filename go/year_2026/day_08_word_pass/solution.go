package main

import (
	"math"
	"strings"

	"github.com/LucyIvatt/advent-of-code/go/helpers"
)

func reverseString(str string) (result string) {
	for _, v := range str {
		result = string(v) + result
	}
	return
}

func extendString(currentString string, n int) string {
	return currentString + reverseString(currentString[n-1:n+n-1])
}

func partOne(file helpers.InputFile) string {
	input := helpers.SplitInputOnNewline(file.Filename())

	s := strings.Split(input[0], " ")[1]
	n := 1
	passwordStart := helpers.ParseInt(strings.Split(input[1], " ")[2])
	passwordLength := helpers.ParseInt(strings.Split(input[2], " ")[2])

	for len(s) <= passwordStart+passwordLength {
		s = extendString(s, n)
		n++
	}

	return s[passwordStart-1 : passwordStart+passwordLength-1]
}

func findStepNumber(index int, seedLength int) int {
	squareRoot := math.Sqrt(float64(8*(index-seedLength) + 1))
	numerator := squareRoot - 1

	beforeCeil := numerator / float64(2)
	return int(math.Ceil(beforeCeil))
}

func findEndOfStepIndex(step int, seedLength int) int {
	square := math.Pow(float64((2*step)+1), 2)
	return int(math.Floor((square / 8) + float64(seedLength)))
}

func findIndexCopiedFrom(index int, seedLength int) int {
	stepNum := findStepNumber(index, seedLength)
	endOfStep := findEndOfStepIndex(stepNum, seedLength)
	return stepNum + (endOfStep - index)
}

func partTwo(file helpers.InputFile) string {

	// fmt.Println("findStepNumber", findStepNumber(6, 5))
	// fmt.Println("findStepNumber", findStepNumber(7, 5))
	// fmt.Println("findStepNumber", findStepNumber(9, 5))
	// fmt.Println("findStepNumber", findStepNumber(10, 5))

	// fmt.Println("findEndOfStepIndex", findEndOfStepIndex(1, 5))
	// fmt.Println("findEndOfStepIndex", findEndOfStepIndex(2, 5))
	// fmt.Println("findEndOfStepIndex", findEndOfStepIndex(3, 5))
	// fmt.Println("findEndOfStepIndex", findEndOfStepIndex(4, 5))

	// fmt.Println(findIndexCopiedFrom(6, 5))
	// fmt.Println(findIndexCopiedFrom(7, 5))
	// fmt.Println(findIndexCopiedFrom(8, 5))
	// fmt.Println(findIndexCopiedFrom(9, 5))
	// fmt.Println(findIndexCopiedFrom(10, 5))
	// fmt.Println(findIndexCopiedFrom(11, 5))
	// fmt.Println(findIndexCopiedFrom(12, 5))

	input := helpers.SplitInputOnNewline(file.Filename())

	seed := strings.Split(input[0], " ")[1]
	passwordStart := helpers.ParseInt(strings.Split(input[1], " ")[2]) + 100000000000000
	passwordLength := helpers.ParseInt(strings.Split(input[2], " ")[2])

	password := ""

	for i := passwordStart; i < passwordStart+passwordLength; i++ {
		j := i
		for j > len(seed) {
			j = findIndexCopiedFrom(j, len(seed))
		}
		password = password + string(seed[j-1])
	}

	return password
}

func main() {
	helpers.RunDay(
		"Day 08: word_pass",
		partOne,
		partTwo,
		[]helpers.InputFile{helpers.Example, helpers.Input},
	)
}
