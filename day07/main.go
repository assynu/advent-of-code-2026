package main

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/assynu/advent-of-code-2026/internal/utils"
)

var locations map[string][2]int
var instructions map[string]func() [2]int

func main() {
	fmt.Println("Location instructions:")
	input := strings.TrimSpace(utils.ReadInput("day07/input.txt"))
	fmt.Println(input)

	locations = make(map[string][2]int)
	instructions = make(map[string]func() [2]int)
	for _, line := range utils.Lines(input) {
		name, description, _ := strings.Cut(line, " is ")
		switch {
		case strings.HasPrefix(description, "at "):
			coordinates := parseCoordinates(strings.TrimPrefix(description, "at "))
			instructions[name] = func() [2]int { return coordinates }
		case strings.HasPrefix(description, "between "):
			first, second, _ := strings.Cut(strings.TrimPrefix(description, "between "), " and ")
			instructions[name] = func() [2]int { return between(first, second) }
		case strings.Contains(description, " from "):
			offsetText, from, _ := strings.Cut(description, " from ")
			offset := parseCoordinates(offsetText)
			instructions[name] = func() [2]int { return moveFrom(from, offset) }
		default:
			panic("unknown instruction: " + line)
		}
	}

	fmt.Println("\n-- Part One --")

	shovel := locate("SHOVEL")
	fmt.Printf("SHOVEL: %d,%d\n", shovel[0], shovel[1])
}

func locate(name string) [2]int {
	if location, ok := locations[name]; ok {
		return location
	}

	instruction, ok := instructions[name]
	if !ok {
		panic("no instruction for location " + name)
	}

	location := instruction()
	locations[name] = location
	return location
}

func between(first string, second string) [2]int {
	a := locate(first)
	b := locate(second)
	return [2]int{(a[0] + b[0]) / 2, (a[1] + b[1]) / 2}
}

func moveFrom(from string, offset [2]int) [2]int {
	location := locate(from)
	return [2]int{location[0] + offset[0], location[1] + offset[1]}
}

func parseCoordinates(text string) [2]int {
	xText, yText, _ := strings.Cut(text, ",")
	x, err := strconv.Atoi(xText)
	if err != nil {
		panic(err)
	}
	y, err := strconv.Atoi(yText)
	if err != nil {
		panic(err)
	}
	return [2]int{x, y}
}
