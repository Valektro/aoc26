package main

import "fmt"

const (
	UP              = 0
	RIGHT           = 1
	DOWN            = 2
	LEFT            = 3
	FROM_CONNECTION = 4
)

type Direction int

type Coordinate struct {
	x int
	y int
}

func (c Coordinate) top() Coordinate {
	return Coordinate{c.x, c.y - 1}
}
func (c Coordinate) right() Coordinate {
	return Coordinate{c.x + 1, c.y}
}
func (c Coordinate) bottom() Coordinate {
	return Coordinate{c.x, c.y + 1}
}
func (c Coordinate) left() Coordinate {
	return Coordinate{c.x - 1, c.y}
}

func (c Coordinate) string() string {
	return fmt.Sprintf("(%v,%v)", c.x, c.y)
}
