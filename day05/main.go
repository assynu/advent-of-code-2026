package main

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/assynu/advent-of-code-2026/internal/utils"
)

var microwaveValue = 0
var instructions map[string]func()
var distinctResults map[int]bool

func main() {
	fmt.Println("Input:")
	input := utils.ReadInput("day05/input.txt")
	fmt.Println(input)
	instructions = make(map[string]func())

	for instruction := range strings.SplitSeq(input, " ") {
		fmt.Println("Mapping", instruction)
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
		fmt.Println("Mapped", instruction)
	}

	fmt.Println("\n-- Part One --")

	distinctResults = make(map[int]bool)
	for key1, instruction1 := range instructions {
		for key2, instruction2 := range instructions {
			for key3, instruction3 := range instructions {
				microwaveValue = 0
				instruction1()
				instruction2()
				instruction3()
				if !distinctResults[microwaveValue] {
					fmt.Println(key1, key2, key3, ":", microwaveValue)
					distinctResults[microwaveValue] = true
				}
			}
		}

	}

	sum := 0
	for key := range distinctResults {
		sum += key
	}
	fmt.Println("Sum:", sum)

	fmt.Println("\n-- Part Two --")

	distinctResults = make(map[int]bool)
	tryWithAllInstructions(0)
	sum = 0
	for key := range distinctResults {
		sum += key
	}
	fmt.Println("Sum:", sum)
}

func tryWithAllInstructions(value int) {
	for key, instruction := range instructions {
		fmt.Println(key, "for", value)
		microwaveValue = value
		instruction()
		if microwaveValue > 0 && microwaveValue > 9999 {
			microwaveValue = value
		}
		if !distinctResults[microwaveValue] {
			distinctResults[microwaveValue] = true
			tryWithAllInstructions(microwaveValue)
		}
	}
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
	microwaveValue = microwaveValue / 10
}
