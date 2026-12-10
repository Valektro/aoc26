package main

import "fmt"

const (
	UNDETERMINED = 0
	BLOCKED      = 1
	CONNECTED    = 2
)
const (
	NO_TARGET     = 0
	TARGET_POS    = 1
	TARGET_ISLAND = 2
)

type SideType int
type TargetType int

type Side struct {
	t SideType
}

func (side Side) blocked() bool {
	return side.t == BLOCKED
}

func (side Side) connected() bool {
	return side.t == CONNECTED
}

func (side Side) anotherPoint() bool {
	return side.t == UNDETERMINED
}

func (side Side) symbol() string {
	switch side.t {
	case UNDETERMINED:
		return "."
	case CONNECTED:
		return "^"
	default:
		return "B"
	}
}

type Point struct {
	pos    Coordinate
	top    Side
	right  Side
	bottom Side
	left   Side

	targetIsland int
	targetPos    Coordinate
	targetType   TargetType
}

func (p Point) string() string {
	additional := ""
	if p.targetType == TARGET_ISLAND {
		additional = fmt.Sprintf(", goes to island %d", p.targetIsland)
	}
	if p.targetType == TARGET_POS {
		additional = fmt.Sprintf(", ->%v", p.targetPos.string())
	}
	return fmt.Sprintf("t(%v) r(%v) b(%v) l(%v)%v", p.top.symbol(), p.right.symbol(), p.bottom.symbol(), p.left.symbol(), additional)
}

func (grid Grid) constructPoint(c Coordinate) Point {
	p := Point{pos: c}
	switch grid.at(c.top()) {
	case '|', 'F', '7':
		p.top = Side{CONNECTED}
	case '.':
	default:
		p.top = Side{BLOCKED}
	}

	switch grid.at(c.right()) {
	case '-', 'J', '7':
		p.right = Side{CONNECTED}
	case '.':
	default:
		p.right = Side{BLOCKED}
	}

	switch grid.at(c.bottom()) {
	case '|', 'L', 'J':
		p.bottom = Side{CONNECTED}
	case '.':
	default:
		p.bottom = Side{BLOCKED}
	}

	switch grid.at(c.left()) {
	case '-', 'L', 'F':
		p.left = Side{CONNECTED}
	case '.':
	default:
		p.left = Side{BLOCKED}
	}

	return p
}

func (p Point) deduceSymbol() rune {
	if p.top.blocked() && p.right.blocked() {
		return '7'
	}
	if p.top.blocked() && p.bottom.blocked() {
		return '-'
	}
	if p.top.blocked() && p.left.blocked() {
		return 'F'
	}
	if p.right.blocked() && p.bottom.blocked() {
		return 'J'
	}
	if p.right.blocked() && p.left.blocked() {
		return '|'
	}
	if p.bottom.blocked() && p.left.blocked() {
		return 'L'
	}

	if p.top.connected() && p.right.connected() {
		return 'L'
	}
	if p.top.connected() && p.bottom.connected() {
		return '|'
	}
	if p.top.connected() && p.left.connected() {
		return 'J'
	}
	if p.right.connected() && p.bottom.connected() {
		return 'F'
	}
	if p.right.connected() && p.left.connected() {
		return '-'
	}
	if p.bottom.connected() && p.left.connected() {
		return '7'
	}

	return '.'
}

type Symbol rune

func (symbol Symbol) nextDirection(comingFrom Direction) Direction {
	var next Direction
	switch comingFrom {
	case UP:
		switch symbol {
		case '|':
			next = UP
		case 'F':
			next = RIGHT
		case '7':
			next = LEFT
		}
	case RIGHT:
		switch symbol {
		case '-':
			next = RIGHT
		case '7':
			next = DOWN
		case 'J':
			next = UP
		}
	case DOWN:
		switch symbol {
		case '|':
			next = DOWN
		case 'L':
			next = RIGHT
		case 'J':
			next = LEFT
		}
	case LEFT:
		switch symbol {
		case '-':
			next = LEFT
		case 'F':
			next = DOWN
		case 'L':
			next = UP
		}
	}

	return next
}
