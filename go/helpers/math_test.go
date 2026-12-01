package helpers

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFormatToSignificantFigures(t *testing.T) {
	tests := []struct {
		name    string
		value   float64
		figures int
		want    string
	}{
		{
			name:    "zero",
			value:   0,
			figures: 3,
			want:    "0",
		},
		{
			name:    "adds trailing zeroes",
			value:   1.2,
			figures: 3,
			want:    "1.20",
		},
		{
			name:    "rounds down",
			value:   12.34,
			figures: 3,
			want:    "12.3",
		},
		{
			name:    "rounds up",
			value:   12.36,
			figures: 3,
			want:    "12.4",
		},
		{
			name:    "rounds large number",
			value:   12345.6,
			figures: 3,
			want:    "12300",
		},
		{
			name:    "formats small decimal",
			value:   0.012345,
			figures: 3,
			want:    "0.0123",
		},
		{
			name:    "handles negative number",
			value:   -12.36,
			figures: 3,
			want:    "-12.4",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := FormatToSignificantFigures(tt.value, tt.figures)

			assert.Equal(t, tt.want, got)
		})
	}
}

func TestParseInt(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  int
	}{
		{
			name:  "positive integer",
			input: "123",
			want:  123,
		},
		{
			name:  "negative integer",
			input: "-456",
			want:  -456,
		},
		{
			name:  "zero",
			input: "0",
			want:  0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ParseInt(tt.input)

			assert.Equal(t, tt.want, got)
		})
	}
}

func TestParseIntPanicsForInvalidInput(t *testing.T) {
	assert.Panics(t, func() {
		ParseInt("not an integer")
	})
}

func TestProductOfFirstN(t *testing.T) {
	t.Run("converts and multiplies strings", func(t *testing.T) {
		values := []string{"2", "3", "4", "100"}

		got := ProductOfFirstN(values, ParseInt, 3)

		assert.Equal(t, 24, got)
	})

	t.Run("multiplies integers", func(t *testing.T) {
		values := []int{2, 3, 4, 100}

		got := ProductOfFirstN(
			values,
			func(value int) int {
				return value
			},
			3,
		)

		assert.Equal(t, 24, got)
	})

	t.Run("returns 0 when multiplying zero items", func(t *testing.T) {
		values := []int{2, 3, 4}

		got := ProductOfFirstN(
			values,
			func(value int) int {
				return value
			},
			0,
		)

		assert.Equal(t, 1, got)
	})
}

func TestProductOfFirstNPanicsWhenNIsTooLarge(t *testing.T) {
	assert.Panics(t, func() {
		ProductOfFirstN([]string{"2", "3"}, ParseInt, 3)
	})
}
