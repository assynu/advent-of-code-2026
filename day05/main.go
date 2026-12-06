package main

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/assynu/advent-of-code-2026/internal/utils"
)

var microwaveValue = 0
var instructions map[string]func()

func main() {
	fmt.Println("Input:")
	input := strings.TrimSpace(utils.ReadInput("day05/input.txt"))
	fmt.Println(input)

	instructions = make(map[string]func())
	for instruction := range strings.SplitSeq(input, " ") {
		switch {
		case strings.Contains(instruction, "->"):
			oldValue := string(instruction[1])
			newValue := string(instruction[4])
			instructions[instruction] = func() { replace(oldValue, newValue) }
		case strings.Contains(instruction, "/"):
			value := string(instruction[2])
			intValue, err := strconv.Atoi(value)
			if err != nil {
				panic(err)
			}
			instructions[instruction] = func() { divide(intValue) }
		case strings.Contains(instruction, "*"):
			value := string(instruction[2])
			intValue, err := strconv.Atoi(value)
			if err != nil {
				panic(err)
			}
			instructions[instruction] = func() { multiply(intValue) }
		case strings.Contains(instruction, "oct"):
			instructions[instruction] = oct
		case strings.Contains(instruction, "bksp"):
			instructions[instruction] = bksp
		default:
			value := string(instruction[1])
			intValue, err := strconv.Atoi(value)
			if err != nil {
				panic(err)
			}
			instructions[instruction] = func() { append(intValue) }
		}
	}

	fmt.Println("\n-- Part One --")

	values := map[int]bool{0: true}
	for range 3 {
		values = pressAllInstructions(values, false)
	}
	fmt.Println("Sum:", sum(values))

	fmt.Println("\n-- Part Two --")

	distinctResults := map[int]bool{0: true}
	newValues := map[int]bool{0: true}
	for len(newValues) > 0 {
		results := pressAllInstructions(newValues, true)
		newValues = make(map[int]bool)
		for result := range results {
			if !distinctResults[result] {
				distinctResults[result] = true
				newValues[result] = true
			}
		}
	}
	fmt.Println("Sum:", sum(distinctResults))
}

func pressAllInstructions(values map[int]bool, limitToFourDigits bool) map[int]bool {
	results := make(map[int]bool)
	for value := range values {
		for _, instruction := range instructions {
			microwaveValue = value
			instruction()
			if limitToFourDigits && microwaveValue > 9999 {
				microwaveValue = value
			}
			results[microwaveValue] = true
		}
	}
	return results
}

func sum(values map[int]bool) int {
	sum := 0
	for value := range values {
		sum += value
	}
	return sum
}

func replace(oldValue string, newValue string) {
	microwaveValueString := strings.ReplaceAll(strconv.Itoa(microwaveValue), oldValue, newValue)
	newMicrowaveValue, err := strconv.Atoi(microwaveValueString)
	if err != nil {
		panic(err)
	}

	microwaveValue = newMicrowaveValue
}

func divide(value int) {
	microwaveValue /= value
}

func multiply(value int) {
	microwaveValue *= value
}

func append(value int) {
	microwaveValue = microwaveValue*10 + value
}

func oct() {
	octMicrowaveValue := strconv.FormatInt(int64(microwaveValue), 8)
	newMicrowaveValue, err := strconv.Atoi(octMicrowaveValue)
	if err != nil {
		panic(err)
	}

	microwaveValue = newMicrowaveValue
}

func bksp() {
	microwaveValue /= 10
}
