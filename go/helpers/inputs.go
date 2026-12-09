package helpers

import (
	"os"
	"strings"
)

func ReadFileAsString(path string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}
	return string(b)
}

func SplitInputOnNewline(path string) []string {
	return strings.Split(ReadFileAsString(path), "\n")
}

func JoinInputOnNewline(path string) string {
	return strings.ReplaceAll(ReadFileAsString(path), "\n", "")
}

func BuildGridFromInput(path string) Grid {
	input := SplitInputOnNewline(path)

	matrix := make([][]string, len(input))

	for i, line := range input {
		matrix[i] = strings.Split(line, "")
	}

	return matrix
}
