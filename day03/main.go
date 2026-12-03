package main

import (
	"fmt"

	"github.com/assynu/advent-of-code-2026/internal/utils"
)

func main() {
	fmt.Println("Forest:")
	forest := utils.ReadInput("day03/input.txt")
	forestLines := utils.Lines(forest)
	forestMatrix := make([][]int, len(forestLines))
	for y, row := range forestLines {
		forestMatrix[y] = make([]int, len(row))
		if y == 0 {
			fmt.Print("\\ ")
		}
		for x, cell := range row {
			forestMatrix[y][x] = int(cell)
			if y == 0 {
				fmt.Print(x)
			}
		}
		if y == 0 {
			fmt.Print("\n")
		}
		fmt.Println(y, row)
	}

	uprightSquares := 0
	squares := 0

	for y, row := range forestLines {
		for x, cell := range row {
			isTree := cell == 35
			if isTree {
				upright, all := checkSquare(forestMatrix, x, y)
				uprightSquares += upright
				squares += all
			}
		}
	}

	fmt.Println("\n-- Part One --")
	fmt.Println("Squares")
	fmt.Println(uprightSquares)

	fmt.Println("\n-- Part Two --")
	fmt.Println("Squares")
	fmt.Println(squares)
}

func checkSquare(matrix [][]int, x1 int, y1 int) (int, int) {
	uprightSquares := 0
	squares := 0
	for y := y1; y < len(matrix); y++ {
		for x := x1; x < len(matrix[y]); x++ {
			cell_tl := matrix[y][x]
			if x != x1 && cell_tl == 35 {
				x2 := x
				y2 := y
				vector := [2]int{x2 - x1, y2 - y1}
				x3 := x2 - vector[1]
				y3 := y2 + vector[0]
				if y3 >= 0 && y3 < len(matrix) && x3 >= 0 && x3 < len(matrix[y3]) && matrix[y3][x3] == 35 {
					x4 := x1 - vector[1]
					y4 := y1 + vector[0]

					if y4 >= 0 && y4 < len(matrix) && x4 >= 0 && x4 < len(matrix[y4]) && matrix[y4][x4] == 35 {
						squares++
						if vector[1] == 0 {
							uprightSquares++
						}
					}
				}
			}
		}
	}

	return uprightSquares, squares
}
