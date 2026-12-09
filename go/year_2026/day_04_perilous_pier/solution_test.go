package main

import (
	"testing"

	"github.com/LucyIvatt/advent-of-code/go/helpers"
	"github.com/stretchr/testify/assert"
)

func TestInstructionMatches(t *testing.T) {
	tests := []struct {
		name            string
		instruction     []byte
		colours         []byte
		wantOutcome     bool
		wantInstruction []byte
	}{
		{
			name:            "returns true when instruction and colours are identical",
			instruction:     []byte{'r', 'g', 'b'},
			colours:         []byte{'r', 'g', 'b'},
			wantOutcome:     true,
			wantInstruction: []byte{'r', 'g', 'b'},
		},

		{
			name:            "returns true and updates the instruction wildcard when instruction and colours match",
			instruction:     []byte{'?', 'g', 'b'},
			colours:         []byte{'r', 'g', 'b'},
			wantOutcome:     true,
			wantInstruction: []byte{'r', 'g', 'b'},
		},

		{
			name:            "returns true when the instruction and colour match when the colours includes a wildcard",
			instruction:     []byte{'r', 'g', 'b'},
			colours:         []byte{'?', 'g', 'b'},
			wantOutcome:     true,
			wantInstruction: []byte{'r', 'g', 'b'},
		},
		{
			name:            "returns true when the instruction is longer than the colours",
			instruction:     []byte{'r', 'g', 'b'},
			colours:         []byte{'?', 'g'},
			wantOutcome:     true,
			wantInstruction: []byte{'r', 'g', 'b'},
		},
		{
			name:            "returns false when there is no match",
			instruction:     []byte{'r', 'g', 'b'},
			colours:         []byte{'?', 'a'},
			wantOutcome:     false,
			wantInstruction: []byte{'r', 'g', 'b'},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := instructionMatches(tt.instruction, tt.colours)

			assert.Equal(t, got, tt.wantOutcome)
			assert.Equal(t, tt.wantInstruction, tt.instruction)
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
			want:  31,
		},
		{
			part:  helpers.P1,
			file:  helpers.Input,
			solve: partOne,
			want:  8157,
		},
		{
			part:  helpers.P2,
			file:  helpers.Example,
			solve: partTwo,
			want:  16,
		},
		{
			part:  helpers.P2,
			file:  helpers.Input,
			solve: partTwo,
			want:  1675,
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
