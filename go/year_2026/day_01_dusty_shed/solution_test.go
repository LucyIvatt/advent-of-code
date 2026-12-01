package main

import (
	"testing"

	"github.com/LucyIvatt/advent-of-code/go/helpers"
	"github.com/stretchr/testify/assert"
)

func TestDay01Solutions(t *testing.T) {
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
			want:  186_276,
		},
		{
			part:  helpers.P1,
			file:  helpers.Input,
			solve: partOne,
			want:  51_261_734,
		},
		{
			part:  helpers.P2,
			file:  helpers.Example,
			solve: partTwo,
			want:  193_050,
		},
		{
			part:  helpers.P2,
			file:  helpers.Input,
			solve: partTwo,
			want:  317_759_715,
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
