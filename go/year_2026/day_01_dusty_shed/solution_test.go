package main

import (
	"testing"

	"github.com/LucyIvatt/advent-of-code/go/helpers"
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
			want:  186276,
		},
		{
			part:  helpers.P1,
			file:  helpers.Input,
			solve: partOne,
			want:  51261734,
		},
		{
			part:  helpers.P2,
			file:  helpers.Example,
			solve: partTwo,
			want:  193050,
		},
		{
			part:  helpers.P2,
			file:  helpers.Input,
			solve: partTwo,
			want:  317759715,
		},
	}

	for _, tt := range tests {
		testName := string(tt.part) + "_" + string(tt.file)

		t.Run(testName, func(t *testing.T) {
			if got := tt.solve(tt.file); got != tt.want {
				t.Errorf("%s(%s) = %d; want %d",
					tt.part,
					tt.file,
					got,
					tt.want,
				)
			}
		})
	}
}
