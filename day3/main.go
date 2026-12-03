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

	fmt.Printf("Count of squares: %v\n", countSquares(rows))
	fmt.Printf("Count of rotated squares: %v\n", countRotatedSquares(rows))
}

func countSquares(rows []string) int {
	squares := 0
	for yTop, row := range rows {
		for xLeft, c := range row {
			if c == '.' {
				continue
			}

			for i := 1; i < min(len(rows)-yTop, len(row)-xLeft); i++ {
				topRight := row[xLeft+i] == '#'
				bottomLeft := rows[yTop+i][xLeft] == '#'
				bottomRight := rows[yTop+i][xLeft+i] == '#'
				if topRight && bottomLeft && bottomRight {
					squares++
				}
			}
		}
	}

	return squares
}

func countRotatedSquares(rows []string) int {
	squares := 0
	for yTop, row := range rows {
		for xLeft, c := range row {
			if c == '.' {
				continue
			}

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
		}
	}

	return squares
}
