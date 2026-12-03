package main

import (
	"fmt"
	"os"
	"strings"
)

const INPUT = "input.txt"

func main() {
	input, _ := os.ReadFile(INPUT)
	rows := strings.Split(string(input), "\n")

	squares := 0
	rotatedSquares := 0
	for yTop, row := range rows {
		for xLeft, c := range row {
			if c == '.' {
				continue
			}
			squares += countSquaresAt(yTop, xLeft, rows)
			rotatedSquares += countRotatedSquaresAt(yTop, xLeft, rows)
		}
	}

	fmt.Printf("Count of squares: %v\n", squares)
	fmt.Printf("Count of rotated squares: %v\n", rotatedSquares)
}

func countSquaresAt(yTop, xLeft int, rows []string) int {
	squares := 0
	row := rows[yTop]
	for i := 1; i < min(len(rows)-yTop, len(row)-xLeft); i++ {
		topRight := row[xLeft+i] == '#'
		bottomLeft := rows[yTop+i][xLeft] == '#'
		bottomRight := rows[yTop+i][xLeft+i] == '#'
		if topRight && bottomLeft && bottomRight {
			squares++
		}
	}
	return squares
}

func countRotatedSquaresAt(yTop, xLeft int, rows []string) int {
	squares := 0
	row := rows[yTop]
	for distance := 1; distance < len(row); distance++ {
		for xStep := 1; xStep <= distance; xStep++ {
			yStep := distance - xStep
			if xLeft+xStep >= len(row) || xLeft-yStep < 0 {
				continue
			}
			if yTop+distance >= len(rows) {
				continue
			}

			second := rows[yTop+yStep][xLeft+xStep] == '#'
			third := rows[yTop+distance][xLeft+xStep-yStep] == '#'
			fourth := rows[yTop+xStep][xLeft-yStep] == '#'
			if second && third && fourth {
				squares++
			}
		}
	}

	return squares
}
