package main

import (
	"fmt"
	"slices"
	"strconv"

	utils "github.com/assynu/advent-of-code-2026/internal/utils"
)

func main() {
	input := utils.ReadInput("day01/input.txt")
	lines := utils.Lines(input)

	counts := make(map[string]int)
	for _, line := range lines {
		counts[line]++
	}

	keys := make([]string, 0, len(counts))
	for k := range counts {
		keys = append(keys, k)
	}

	slices.SortFunc(keys, func(a, b string) int {
		if counts[a] != counts[b] {
			return counts[b] - counts[a]
		}
		return counts[a]
	})

	multiplied := 1
	fmt.Println("Top 3:")
	for i, k := range keys[:min(3, len(keys))] {
		fmt.Println(i+1, k, counts[k])

		number, err := strconv.Atoi(k)
		if err != nil {
			panic(err)
		}

		multiplied *= number
	}

	fmt.Println("Multiplied:")
	fmt.Println(multiplied)

	slices.SortFunc(keys, func(a, b string) int {
		if counts[a] != counts[b] {
			return counts[a] - counts[b]
		}
		return counts[b]
	})
	multiplied = 1
	fmt.Println("Bottom 3:")
	for i, k := range keys[:min(3, len(keys))] {
		fmt.Println(i+1, k, counts[k])

		number, err := strconv.Atoi(k)
		if err != nil {
			panic(err)
		}

		multiplied *= number
	}

	fmt.Println("Multiplied:")
	fmt.Println(multiplied)
}
