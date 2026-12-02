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

	chars := utils.Chars(robotProgram)
	for _, char := range chars {
		steps += goTo(steps, char)
	}

	fmt.Println("-- Part One --")
	fmt.Println("Overall Steps", steps)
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
