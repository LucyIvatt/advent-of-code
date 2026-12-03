package helpers

import (
	"fmt"
	"math"
	"strconv"
)

func FormatToSignificantFigures(value float64, figures int) string {
	if value == 0 {
		return "0"
	}

	exponent := int(math.Floor(math.Log10(math.Abs(value))))
	decimalPlaces := figures - exponent - 1

	scale := math.Pow10(decimalPlaces)
	rounded := math.Round(value*scale) / scale

	if decimalPlaces < 0 {
		decimalPlaces = 0
	}

	return fmt.Sprintf("%.*f", decimalPlaces, rounded)
}

func ParseInt(value string) int {
	result, err := strconv.Atoi(value)
	if err != nil {
		panic(err)
	}

	return result
}

func ProductOfFirstN[T any](values []T, toInt func(T) int, n int) int {
	if len(values[:n]) == 0 {
		return 0
	}

	product := 1

	for _, value := range values[:n] {
		product *= toInt(value)
	}

	return product
}

func Abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
