package main

const (
	UNDETERMINED = 0
	BLOCKED      = 1
	CONNECTED    = 2
)

type SideType int
type Side struct {
	t SideType
}

func (side Side) blocked() bool {
	return side.t == BLOCKED
}

func (side Side) connected() bool {
	return side.t == CONNECTED
}

type Sides struct {
	top    Side
	right  Side
	bottom Side
	left   Side
}

func (grid Grid) determineSides(c Coordinate) Sides {
	sides := Sides{}
	switch grid.at(c.top()) {
	case '|', 'F', '7':
		sides.top = Side{CONNECTED}
	case '.':
	default:
		sides.top = Side{BLOCKED}
	}

	switch grid.at(c.right()) {
	case '-', 'J', '7':
		sides.right = Side{CONNECTED}
	case '.':
	default:
		sides.right = Side{BLOCKED}
	}

	switch grid.at(c.bottom()) {
	case '|', 'L', 'J':
		sides.bottom = Side{CONNECTED}
	case '.':
	default:
		sides.bottom = Side{BLOCKED}
	}

	switch grid.at(c.left()) {
	case '-', 'L', 'F':
		sides.left = Side{CONNECTED}
	case '.':
	default:
		sides.left = Side{BLOCKED}
	}

	return sides
}

func (s Sides) deduceSymbol() rune {
	if s.top.blocked() && s.right.blocked() {
		return '7'
	}
	if s.top.blocked() && s.bottom.blocked() {
		return '-'
	}
	if s.top.blocked() && s.left.blocked() {
		return 'F'
	}
	if s.right.blocked() && s.bottom.blocked() {
		return 'J'
	}
	if s.right.blocked() && s.left.blocked() {
		return '|'
	}
	if s.bottom.blocked() && s.left.blocked() {
		return 'L'
	}

	if s.top.connected() && s.right.connected() {
		return 'L'
	}
	if s.top.connected() && s.bottom.connected() {
		return '|'
	}
	if s.top.connected() && s.left.connected() {
		return 'J'
	}
	if s.right.connected() && s.bottom.connected() {
		return 'F'
	}
	if s.right.connected() && s.left.connected() {
		return '-'
	}
	if s.bottom.connected() && s.left.connected() {
		return '7'
	}

	return '.'
}
