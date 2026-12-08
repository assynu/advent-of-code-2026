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

	fmt.Println("\n-- Part Two --")

	positions := findGridPositions(lights)
	anchors := map[string][2]int{
		"1": {47, 30},
		"2": {29, 59},
		"3": {56, 35},
	}
	coordinates := orientLight(positions, anchors, "2026")
	fmt.Printf("Light 2026: %d,%d\n", coordinates[0], coordinates[1])
}

func findGridPositions(lights map[string]map[string]bool) map[string][2]int {
	corners := make([]string, 0)
	for light, connectedLights := range lights {
		if len(connectedLights) == 2 {
			corners = append(corners, light)
		}
	}

	distancesFromCorner := distances(lights, corners[0])
	maxDistance := 0
	for _, distance := range distancesFromCorner {
		maxDistance = max(maxDistance, distance)
	}
	side := maxDistance/2 + 1

	rowCorner := ""
	for _, corner := range corners {
		if distancesFromCorner[corner] == side-1 {
			rowCorner = corner
			break
		}
	}
	distancesFromRowCorner := distances(lights, rowCorner)

	positions := make(map[string][2]int)
	for light := range lights {
		fromCorner := distancesFromCorner[light]
		fromRowCorner := distancesFromRowCorner[light]
		x := (fromCorner - fromRowCorner + side - 1) / 2
		y := (fromCorner + fromRowCorner - (side - 1)) / 2
		positions[light] = [2]int{x, y}
	}

	return positions
}

func distances(lights map[string]map[string]bool, start string) map[string]int {
	distances := map[string]int{start: 0}
	queue := []string{start}
	for len(queue) > 0 {
		light := queue[0]
		queue = queue[1:]
		for connectedLight := range lights[light] {
			if _, visited := distances[connectedLight]; !visited {
				distances[connectedLight] = distances[light] + 1
				queue = append(queue, connectedLight)
			}
		}
	}
	return distances
}

func orientLight(positions map[string][2]int, anchors map[string][2]int, light string) [2]int {
	p1 := positions["1"]
	p2 := positions["2"]
	p3 := positions["3"]
	q1 := anchors["1"]
	q2 := anchors["2"]
	q3 := anchors["3"]

	u := [2]int{p2[0] - p1[0], p2[1] - p1[1]}
	v := [2]int{p3[0] - p1[0], p3[1] - p1[1]}
	uTarget := [2]int{q2[0] - q1[0], q2[1] - q1[1]}
	vTarget := [2]int{q3[0] - q1[0], q3[1] - q1[1]}

	det := u[0]*v[1] - u[1]*v[0]
	if det == 0 {
		panic("lights 1, 2 and 3 are in a line")
	}

	position := positions[light]
	w := [2]int{position[0] - p1[0], position[1] - p1[1]}
	a := w[0]*v[1] - w[1]*v[0]
	b := u[0]*w[1] - u[1]*w[0]

	x := a*uTarget[0] + b*vTarget[0]
	y := a*uTarget[1] + b*vTarget[1]
	if x%det != 0 || y%det != 0 {
		panic("coordinates are not whole numbers")
	}

	return [2]int{q1[0] + x/det, q1[1] + y/det}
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
