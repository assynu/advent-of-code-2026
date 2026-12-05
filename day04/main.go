package main

import (
	"fmt"
	"strings"

	"github.com/assynu/advent-of-code-2026/internal/utils"
)

func main() {
	fmt.Println("Barcodes:")
	input := utils.ReadInput("day04/input.txt")
	barcodes := utils.Lines(input)

	fmt.Println("\n-- Part One --")
	totalInstuctions := 0

	for _, barcode := range barcodes {
		barcodeSequence := findRepeatingSequence(barcode)
		totalInstuctions += len(barcodeSequence)
	}

	fmt.Println("Total instructions", totalInstuctions)

	fmt.Println("\n-- Part Two --")

	var barcodeBuilder strings.Builder
	for _, line := range barcodes {
		barcodeBuilder.WriteString(line)
	}
	barcode := barcodeBuilder.String()
	barcodeSequence := findRepeatingSequence(barcode)
	barcodeInstructions := len(barcodeSequence)
	fmt.Println("Total instructions", barcodeInstructions)
}

func findRepeatingSequence(barcode string) string {
	barcodeLength := len(barcode)

	for sequenceLength := 1; sequenceLength <= barcodeLength; sequenceLength++ {
		sequence := make([]byte, sequenceLength)
		for i := range sequence {
			sequence[i] = '?'
		}

		ok := true
		for i := 0; i < barcodeLength && ok; i++ {
			color := barcode[i]
			if color == '?' {
				continue
			}
			slot := i % sequenceLength
			if sequence[slot] == '?' {
				sequence[slot] = color
			} else if sequence[slot] != color {
				ok = false
			}
		}

		if ok {
			for i := range sequence {
				if sequence[i] == '?' {
					sequence[i] = 'r'
				}
			}
			return string(sequence)
		}
	}

	return barcode
}
