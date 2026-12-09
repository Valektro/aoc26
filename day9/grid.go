package main

import "fmt"

type Grid [][]rune

func (grid Grid) at(c Coordinate) rune {
	if grid.outOfBounds(c) {
		return '#'
	}
	return grid[c.y][c.x]
}

func (grid Grid) set(c Coordinate, value rune) {
	if !grid.outOfBounds(c) {
		grid[c.y][c.x] = value
	}

}

func (grid Grid) outOfBounds(c Coordinate) bool {
	lenY := len(grid)
	lenX := len(grid[0])
	if c.x < 0 || c.x >= lenX {
		return true
	}
	if c.y < 0 || c.y >= lenY {
		return true
	}
	return false
}

func (grid Grid) print() {
	for _, row := range grid {
		for _, r := range row {
			fmt.Printf("%v", string(r))
			if r != '.' {
				continue
			}
		}
		fmt.Println("")
	}
}
