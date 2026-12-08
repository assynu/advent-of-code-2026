package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/assynu/advent-of-code-2026/internal/utils"
)

type equation struct {
	coefficients map[string]float64
	value        [2]float64
}

var locations map[string][2]int
var instructions map[string]func() [2]int

func main() {
	fmt.Println("Location instructions:")
	input := strings.TrimSpace(utils.ReadInput("day07/input.txt"))
	fmt.Println(input)

	locations = make(map[string][2]int)
	instructions = make(map[string]func() [2]int)
	equations := make([]equation, 0)
	for _, line := range utils.Lines(input) {
		name, description, _ := strings.Cut(line, " is ")
		switch {
		case strings.HasPrefix(description, "at "):
			coordinates := parseCoordinates(strings.TrimPrefix(description, "at "))
			instructions[name] = func() [2]int { return coordinates }
			equations = append(equations, newEquation(
				map[string]float64{name: 1},
				coordinates,
			))
		case strings.HasPrefix(description, "between "):
			first, second, _ := strings.Cut(strings.TrimPrefix(description, "between "), " and ")
			instructions[name] = func() [2]int { return between(first, second) }
			coefficients := map[string]float64{name: 2}
			coefficients[first]--
			coefficients[second]--
			equations = append(equations, newEquation(coefficients, [2]int{0, 0}))
		case strings.Contains(description, " from "):
			offsetText, from, _ := strings.Cut(description, " from ")
			offset := parseCoordinates(offsetText)
			instructions[name] = func() [2]int { return moveFrom(from, offset) }
			coefficients := map[string]float64{name: 1}
			coefficients[from]--
			equations = append(equations, newEquation(coefficients, offset))
		default:
			panic("unknown instruction: " + line)
		}
	}

	fmt.Println("\n-- Part One --")

	shovel := locate("SHOVEL")
	fmt.Printf("SHOVEL: %d,%d\n", shovel[0], shovel[1])

	fmt.Println("\n-- Part Two --")

	solved := solve(equations)
	fmt.Println("Solved", len(solved), "locations")

	x, ok := solved["X"]
	if !ok {
		panic("X can not be located")
	}
	fmt.Printf("X: %d,%d\n", x[0], x[1])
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

func newEquation(coefficients map[string]float64, value [2]int) equation {
	for name, coefficient := range coefficients {
		if coefficient == 0 {
			delete(coefficients, name)
		}
	}
	return equation{coefficients, [2]float64{float64(value[0]), float64(value[1])}}
}

func solve(equations []equation) map[string][2]int {
	pivots := make(map[string]*equation)

	for i := range equations {
		eq := &equations[i]
		for {
			pivotName := ""
			for name := range eq.coefficients {
				if _, ok := pivots[name]; ok {
					pivotName = name
					break
				}
			}
			if pivotName == "" {
				break
			}
			eliminate(eq, pivots[pivotName], pivotName)
		}

		if len(eq.coefficients) == 0 {
			continue
		}

		pivotName := ""
		for name := range eq.coefficients {
			pivotName = name
			break
		}

		factor := eq.coefficients[pivotName]
		for name := range eq.coefficients {
			eq.coefficients[name] /= factor
		}
		eq.value[0] /= factor
		eq.value[1] /= factor

		for _, pivot := range pivots {
			if _, ok := pivot.coefficients[pivotName]; ok {
				eliminate(pivot, eq, pivotName)
			}
		}
		pivots[pivotName] = eq
	}

	solved := make(map[string][2]int)
	for name, pivot := range pivots {
		if len(pivot.coefficients) == 1 {
			solved[name] = [2]int{int(math.Round(pivot.value[0])), int(math.Round(pivot.value[1]))}
		}
	}
	return solved
}

func eliminate(eq *equation, pivot *equation, name string) {
	factor := eq.coefficients[name]
	for pivotName, coefficient := range pivot.coefficients {
		eq.coefficients[pivotName] -= factor * coefficient
		if math.Abs(eq.coefficients[pivotName]) < 1e-9 {
			delete(eq.coefficients, pivotName)
		}
	}
	eq.value[0] -= factor * pivot.value[0]
	eq.value[1] -= factor * pivot.value[1]
}
