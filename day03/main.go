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
		fmt.Println(row)
		for x, cell := range row {
			forestMatrix[y][x] = int(cell)
		}
	}

	squares := 0

	for y, row := range forestLines {
		for x, cell := range row {
			isTree := cell == 35
			if isTree {
				squares += checkSquare(forestMatrix, x, y)
			}
		}
	}

	fmt.Println("\nSquares")
	fmt.Println(squares)
}

func checkSquare(matrix [][]int, x1 int, y1 int) int {
	squares := 0
	fmt.Println("CheckSquares")
	fmt.Println("Start TR", x1, y1)
	for x := x1; x < len(matrix[y1]); x++ {
		cell_tl := matrix[y1][x]
		if x != x1 && cell_tl == 35 {
			x2 := x
			fmt.Println("Found TL", x2, y1)
			width := x2 - x1
			y2 := y1 + width
			if len(matrix) > y2 && matrix[y2][x2] == 35 {
				fmt.Println("Found BL", x2, y2)
				if matrix[y2][x1] == 35 {
					squares++
					fmt.Println("Confirmed BR", x1, y2)
					fmt.Println("SQUARE FOUND")
				}
			}
		}
	}

	return squares
}
