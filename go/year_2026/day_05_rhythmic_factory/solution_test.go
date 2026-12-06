package main

import (
	"testing"

	"github.com/LucyIvatt/advent-of-code/go/helpers"
	"github.com/stretchr/testify/assert"
)

func TestPressButton(t *testing.T) {
	tests := []struct {
		name   string
		button string
		value  string
		want   string
	}{
		{
			name:   "append button - zero value",
			button: "123",
			value:  "0",
			want:   "123",
		},
		{
			name:   "append button - non-zero value",
			button: "123",
			value:  "45",
			want:   "45123",
		},
		{
			name:   "multiply button - zero value",
			button: "*123",
			value:  "0",
			want:   "0",
		},
		{
			name:   "multiply button - non-zero value",
			button: "*12",
			value:  "12",
			want:   "144",
		},
		{
			name:   "divide button - no remainder",
			button: "/12",
			value:  "12",
			want:   "1",
		},
		{
			name:   "divide button - remainder",
			button: "/12",
			value:  "13",
			want:   "1",
		},
		{
			name:   "replace button",
			button: "1->8",
			value:  "101",
			want:   "808",
		},
		{
			name:   "oct button",
			button: "oct",
			value:  "123",
			want:   "173",
		},
		{
			name:   "backspace button - single digit",
			button: "bksp",
			value:  "5",
			want:   "0",
		},
		{
			name:   "backspace button - multiple digits",
			button: "bksp",
			value:  "532",
			want:   "53",
		},
	}

	for _, tt := range tests {

		t.Run(tt.name, func(t *testing.T) {
			got := pressButton(tt.value, tt.button)

			assert.Equal(t, tt.want, got)
		})
	}
}

func TestDay05Solutions(t *testing.T) {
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
			want:  0,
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
