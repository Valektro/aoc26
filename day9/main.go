package main

import (
	"fmt"
	"os"
	"strings"
)

const INPUT = "input.txt"
const ITERATIONS = 5

func main() {
	input, _ := os.ReadFile(INPUT)
	lines := strings.Split(string(input), "\n")
	grid := make(Grid, 0)
	for _, line := range lines {
		grid = append(grid, []rune(line))
	}

	fmt.Println("Before:")
	grid.print()

	deduceTraces(grid)

	fmt.Println("After:")
	grid.print()

	// Part 2
	var islands Islands
	for range ITERATIONS {
		islands = grid.buildIslands()
		islands.explore()

		fmt.Printf("Islands count: %v\n", len(islands.islands))

		for _, island := range islands.islands {
			//start, _, _ := island.findStartEndPoint()
			if len(island.islandConnectors) == 0 {
				continue
			}
			start := island.points[island.islandConnectors[0]]
			if true {
				islands.fillIsland(island, start)
			}
		}
	}

	// Brute force remaining islands
	if len(islands.islands) > 0 {
		islands.fillRemainingIslands(islands.allPoints[Coordinate{52, 93}], islands.allPoints[Coordinate{61, 134}])
	}

	fmt.Println()
	grid.print()

	fmt.Printf("\nCost: %v\n\n", eval(grid))
}

func deduceTraces(grid Grid) {
	for {
		done := true
		for y, row := range grid {
			for x, r := range row {
				if r != '.' {
					continue
				}

				c := Coordinate{x, y}
				point := grid.constructPoint(c)
				symbol := point.deduceSymbol()
				if symbol != '.' {
					done = false
					grid.set(c, symbol)
				}
			}
		}
		if done {
			break
		}
	}
}

func eval(grid Grid) int {
	sum := 0
	for y, row := range grid {
		for x, r := range row {
			cost := 0
			switch r {
			case '|':
				cost = 2
			case '-':
				cost = 3
			case 'F':
				cost = 5
			case '7':
				cost = 7
			case 'L':
				cost = 11
			case 'J':
				cost = 13
			}

			sum += cost * (1 + y + 1000*x)
		}
	}

	return sum
}
