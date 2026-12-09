package main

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
