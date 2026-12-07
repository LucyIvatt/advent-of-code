package main

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/LucyIvatt/advent-of-code/go/helpers"
)

const stuff = "*/-"

func pressButton(value string, button string) string {
	if button == "oct" {
		return strconv.FormatInt(int64(helpers.ParseInt(value)), 8)
	}
	if button == "bksp" {
		if len(value) == 1 {
			return "0"
		} else {
			return value[:len(value)-1]
		}
	}
	if button[0] == stuff[0] {
		return strconv.Itoa(helpers.ParseInt(value) * helpers.ParseInt(button[1:]))

	}
	if button[0] == stuff[1] {
		return strconv.Itoa(helpers.ParseInt(value) / helpers.ParseInt(button[1:]))
	}
	if len(button) > 1 && button[1] == stuff[2] {
		temp := strings.Clone(value)
		for i, char := range value {
			if string(char) == string(button[0]) {
				temp = temp[:i] + string(button[3]) + temp[i+1:]
			}
		}
		return temp
	}

	if value == "0" {
		return button
	}

	return value + button

}

func partOne(file helpers.InputFile) int {
	input := helpers.ReadFileAsString(file.Filename())

	re := regexp.MustCompile(`\[([^\]]*)\]`)
	matches := re.FindAllStringSubmatch(input, -1)

	var s []string
	for _, m := range matches {
		s = append(s, m[1])
	}

	perms := helpers.Permutations(s, 3)

	validNums := make(map[int]int)

	for _, perm := range perms {
		number := "0"
		for _, button := range perm {
			number = pressButton(number, button)
		}
		validNums[helpers.ParseInt(number)] = helpers.ParseInt(number)
	}

	return helpers.Reduce(helpers.GetKeysOfMap(validNums), 0, func(acc int, val int) int {
		return acc + val
	})
}

func partTwo(file helpers.InputFile) int {
	input := helpers.ReadFileAsString(file.Filename())

	re := regexp.MustCompile(`\[([^\]]*)\]`)
	matches := re.FindAllStringSubmatch(input, -1)

	var s []string
	for _, m := range matches {
		s = append(s, m[1])
	}

	displayValues := []string{"0"}
	validNums := make(map[int]int)
	cache := make(map[string]string)
	// cache displayvalue-button = new value

	for len(displayValues) > 0 {
		fmt.Println("displayValues", displayValues)
		newDisplayValues := []string{}
		for _, value := range displayValues {
			for _, button := range s {
				_, exists := cache[value+"-"+button]

				if exists {
					continue
				} else {
					newValue := pressButton(value, button)
					if !(len(newValue) > 4) {
						numInt := helpers.ParseInt(newValue)
						validNums[numInt] = numInt
						newDisplayValues = append(newDisplayValues, newValue)
						cache[value+"-"+button] = newValue
					}

				}
			}

		}

		displayValues = newDisplayValues
	}
	return helpers.Reduce(helpers.GetKeysOfMap(validNums), 0, func(acc int, val int) int {
		return acc + val
	})
}

func main() {
	helpers.RunDay(
		"Day 05: rhythmic_factory",
		partOne,
		partTwo,
		[]helpers.InputFile{helpers.Example, helpers.Input},
	)
}
