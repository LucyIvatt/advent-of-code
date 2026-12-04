package main

import (
	"testing"

	"github.com/LucyIvatt/advent-of-code/go/helpers"
	"github.com/stretchr/testify/assert"
)

func TestInstructionMatches(t *testing.T) {
	tests := []struct {
		name        string
		instruction []rune
		colours     []rune
		want        bool
	}{
		{
			name:        "no wildcards and same length",
			instruction: []rune{'r', 'g', 'b'},
			colours:     []rune{'r', 'g', 'b'},
			want:        true,
		},

		{
			name:        "wildcard in instruction and same length",
			instruction: []rune{'?', 'g', 'b'},
			colours:     []rune{'r', 'g', 'b'},
			want:        true,
		},

		{
			name:        "wildcard in colour and same length",
			instruction: []rune{'r', 'g', 'b'},
			colours:     []rune{'?', 'g', 'b'},
			want:        true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := instructionMatches(tt.instruction, tt.colours)

			assert.Equal(t, got, tt.want)
		})
	}

}

func TestDay04Solutions(t *testing.T) {
	tests := []struct {
		part  helpers.Part
		file  helpers.InputFile
		solve func(helpers.InputFile) int
		want  int
	}{
		{
			part:  helpers.P1,
			file:  helpers.Example,
			solve: partOne,
			want:  16,
		},
		{
			part:  helpers.P1,
			file:  helpers.Input,
			solve: partOne,
			want:  0,
		},
		{
			part:  helpers.P2,
			file:  helpers.Example,
			solve: partTwo,
			want:  0,
		},
		{
			part:  helpers.P2,
			file:  helpers.Input,
			solve: partTwo,
			want:  0,
		},
	}

	for _, tt := range tests {
		testName := string(tt.part) + "_" + string(tt.file)

		t.Run(testName, func(t *testing.T) {
			got := tt.solve(tt.file)

			assert.Equal(t, got, tt.want)
		})
	}
}
