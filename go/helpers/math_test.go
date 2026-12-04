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
	assert.Panics(t, func() { ParseInt("not an integer") })
}

func TestProductOfFirstN(t *testing.T) {
	tests := []struct {
		name   string
		values []int
		n      int
		want   int
	}{
		{
			name:   "multiplies first three items",
			values: []int{2, 3, 4, 100},
			n:      3,
			want:   24,
		},
		{
			name:   "multiplies all items",
			values: []int{2, 3, 4},
			n:      3,
			want:   24,
		},
		{
			name:   "multiplies a single item",
			values: []int{5, 10},
			n:      1,
			want:   5,
		},
		{
			name:   "returns zero when multiplying zero items",
			values: []int{2, 3, 4},
			n:      0,
			want:   0,
		},
		{
			name:   "handles empty input",
			values: []int{},
			n:      0,
			want:   0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ProductOfFirstN(
				tt.values,
				func(value int) int { return value },
				tt.n,
			)

			assert.Equal(t, tt.want, got)
		})
	}
}

func TestProductOfFirstNPanicsWhenNIsTooLarge(t *testing.T) {
	assert.Panics(t, func() {
		ProductOfFirstN([]string{"2", "3"}, ParseInt, 3)
	})
}
