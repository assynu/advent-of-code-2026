package main

import (
	"fmt"
	"strings"

	"github.com/assynu/advent-of-code-2026/internal/utils"
)

func main() {
	fmt.Println("Instruction manual:")
	input := strings.TrimSpace(utils.ReadInput("day06/input.txt"))
	manual := utils.Lines(input)
	fmt.Println(input)

	lights := make(map[string]map[string]bool)
	for _, line := range manual {
		light, connectedLights, _ := strings.Cut(line, "-")
		for connectedLight := range strings.SplitSeq(connectedLights, ",") {
			connect(lights, light, connectedLight)
		}
	}

	fmt.Println("\n-- Part One --")

	middleLight := findMiddleLight(lights)
	fmt.Println("Middle light:", middleLight)
}

func connect(lights map[string]map[string]bool, a string, b string) {
	if lights[a] == nil {
		lights[a] = make(map[string]bool)
	}
	if lights[b] == nil {
		lights[b] = make(map[string]bool)
	}
	lights[a][b] = true
	lights[b][a] = true
}

func findMiddleLight(lights map[string]map[string]bool) string {
	remaining := make(map[string]map[string]bool)
	for light, connectedLights := range lights {
		remaining[light] = make(map[string]bool)
		for connectedLight := range connectedLights {
			remaining[light][connectedLight] = true
		}
	}

	for len(remaining) > 1 {
		outerRing := make([]string, 0)
		for light, connectedLights := range remaining {
			if len(connectedLights) < 4 {
				outerRing = append(outerRing, light)
			}
		}

		for _, light := range outerRing {
			for connectedLight := range remaining[light] {
				delete(remaining[connectedLight], light)
			}
			delete(remaining, light)
		}
	}

	for light := range remaining {
		return light
	}

	panic("no lights left")
}
