package main

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/LucyIvatt/advent-of-code/go/helpers"
)

type InstructionType string

const (
	At       InstructionType = "at"
	Relative InstructionType = "relative"
	Between  InstructionType = "between"
)

type Instruction struct {
	Label string
	Type  InstructionType

	// at
	Position helpers.Position

	// relative
	ReferenceLabel string
	Offset         helpers.Position

	// between
	BetweenLabels [2]string
}

var (
	atRegex       = regexp.MustCompile(`^(\w+)\s+is\s+at\s+(-?\d+),\s*(-?\d+)$`)
	relativeRegex = regexp.MustCompile(`^(\w+)\s+is\s+([+-]?\d+),\s*([+-]?\d+)\s+from\s+(\w+)$`)
	betweenRegex  = regexp.MustCompile(`^(\w+)\s+is\s+between\s+(\w+)\s+and\s+(\w+)$`)
)

func parseInstruction(line string) Instruction {
	line = strings.TrimSpace(line)

	if matches := atRegex.FindStringSubmatch(line); matches != nil {
		x, _ := strconv.Atoi(matches[2])
		y, _ := strconv.Atoi(matches[3])

		return Instruction{
			Label: matches[1],
			Type:  At,
			Position: helpers.Position{
				X: x,
				Y: y,
			},
		}
	}

	if matches := relativeRegex.FindStringSubmatch(line); matches != nil {
		x, _ := strconv.Atoi(matches[2])
		y, _ := strconv.Atoi(matches[3])

		return Instruction{
			Label:          matches[1],
			Type:           Relative,
			ReferenceLabel: matches[4],
			Offset: helpers.Position{
				X: x,
				Y: y,
			},
		}
	}

	if matches := betweenRegex.FindStringSubmatch(line); matches != nil {
		return Instruction{
			Label: matches[1],
			Type:  Between,
			BetweenLabels: [2]string{
				matches[2],
				matches[3],
			},
		}
	}

	panic("unrecognised instruction")
}

func partOne(file helpers.InputFile) helpers.Position {
	instructions := helpers.SplitInputOnNewline(file.Filename())

	instructionMap := make(map[string]Instruction)

	for _, instruction := range instructions {
		parsed := parseInstruction(instruction)
		instructionMap[parsed.Label] = parsed
	}

	unresolvedInstructions := []Instruction{instructionMap["SHOVEL"]}
	locations := make(map[string]helpers.Position)
	known := map[string]int{"Shovel": 1}

	for len(unresolvedInstructions) > 0 {
		newInstructions := []Instruction{}
		for _, instruction := range unresolvedInstructions {
			if instruction.Type == At {
				locations[instruction.Label] = instruction.Position
			} else if instruction.Type == Between {
				{
					if known[instruction.BetweenLabels[0]] != 1 {
						newInstructions = append(newInstructions, instructionMap[instruction.BetweenLabels[0]])
						known[instruction.BetweenLabels[0]] = 1
					}
					if known[instruction.BetweenLabels[1]] != 1 {
						newInstructions = append(newInstructions, instructionMap[instruction.BetweenLabels[1]])
						known[instruction.BetweenLabels[1]] = 1
					}

					v1, exists1 := locations[instruction.BetweenLabels[0]]
					v2, exists2 := locations[instruction.BetweenLabels[1]]

					if exists1 && exists2 {

						locations[instruction.Label] = helpers.Position{X: (v1.X + v2.X) / 2, Y: (v1.Y + v2.Y) / 2}
					} else {
						newInstructions = append(newInstructions, instruction)
					}
				}
			} else {
				if known[instruction.ReferenceLabel] != 1 {
					newInstructions = append(newInstructions, instructionMap[instruction.ReferenceLabel])
					known[instruction.ReferenceLabel] = 1
				}

				v1, exists1 := locations[instruction.ReferenceLabel]
				if exists1 {
					locations[instruction.Label] = helpers.Position{X: v1.X + instruction.Offset.X, Y: v1.Y + instruction.Offset.Y}
				} else {
					newInstructions = append(newInstructions, instruction)
				}
			}
		}

		unresolvedInstructions = newInstructions
	}

	fmt.Println(locations)

	return locations["SHOVEL"]
}

func partTwo(file helpers.InputFile) int {
	//	input := helpers.SplitInputOnNewline(file.Filename())

	return 0
}

func main() {
	helpers.RunDay(
		"Day 07: lava_flows",
		partOne,
		partTwo,
		[]helpers.InputFile{helpers.Example, helpers.Input},
	)
}
