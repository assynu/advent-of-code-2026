package main

import (
	"fmt"

	"github.com/assynu/advent-of-code-2026/internal/utils"
)

var field = []string{"r", "o", "y", "g", "b", "v"}

func main() {
	steps := 0
	robotProgram := utils.ReadInput("day02/input.txt")

	fmt.Println("robotProgram", robotProgram, len(robotProgram))

	fmt.Println("-- Part One --")

	robotProgramChars := utils.Chars(robotProgram)
	for _, char := range robotProgramChars {
		steps += goTo(steps, char)
	}

	fmt.Println("Overall Steps", steps)

	fmt.Println("-- Part Two --")

	robotProgramChars = sortProgram(robotProgramChars)
	steps = 0
	for _, char := range robotProgramChars {
		steps += goTo(steps, char)
	}

	fmt.Println("Sorted Program", robotProgramChars)
	fmt.Println("Sorted Program Steps", steps)
}

func goTo(current int, target string) int {
	step := 1
	index := (current + step) % len(field)
	for field[index] != target {
		step++
		index = (current + step) % len(field)
	}

	return step
}

func sortProgram(program []string) []string {
	sortIndex := 0
	fieldIndex := 0

	for range field {
		fmt.Println("field", fieldIndex, field[fieldIndex])
		for i := sortIndex; i < len(program); i++ {
			if program[i] == field[fieldIndex] {
				tmp := program[sortIndex]
				program[sortIndex] = program[i]
				program[i] = tmp
				fmt.Println("swap", sortIndex, program[sortIndex], "|", i, program[i])

				sortIndex++
			}
		}
		fieldIndex = (fieldIndex - 1 + len(field)) % (len(field))
	}

	return program
}
