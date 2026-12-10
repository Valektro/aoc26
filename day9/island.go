package main

import (
	"fmt"
	"maps"
	"slices"
)

type Island struct {
	id               int
	points           map[Coordinate]Point
	islandConnectors []Coordinate
}

func (grid Grid) constructIsland(c Coordinate, newId int) Island {
	discover := []Point{grid.constructPoint(c)}
	points := make(map[Coordinate]Point)
	for len(discover) > 0 {
		p := discover[0]
		discover = discover[1:]
		points[p.pos] = p

		_, ok := points[p.pos.top()]
		if !ok && p.top.anotherPoint() {
			discover = append(discover, grid.constructPoint(p.pos.top()))
		}

		_, ok = points[p.pos.right()]
		if !ok && p.right.anotherPoint() {
			discover = append(discover, grid.constructPoint(p.pos.right()))
		}

		_, ok = points[p.pos.bottom()]
		if !ok && p.bottom.anotherPoint() {
			discover = append(discover, grid.constructPoint(p.pos.bottom()))
		}

		_, ok = points[p.pos.left()]
		if !ok && p.left.anotherPoint() {
			discover = append(discover, grid.constructPoint(p.pos.left()))
		}
	}

	island := Island{newId, points, []Coordinate{}}
	return island
}

func (islands Islands) explore() {
	for id, island := range islands.islands {
		for c, point := range island.points {
			var target Coordinate
			if point.top.connected() {
				target = islands.findNextPoint(point, UP)
			} else if point.right.connected() {
				target = islands.findNextPoint(point, RIGHT)
			} else if point.bottom.connected() {
				target = islands.findNextPoint(point, DOWN)
			} else if point.left.connected() {
				target = islands.findNextPoint(point, LEFT)
			} else {
				continue
			}

			targetIslandiId, _ := islands.cToIslandIds[target]
			if targetIslandiId == id {
				point.targetType = TARGET_POS
				point.targetPos = target
			} else {
				point.targetType = TARGET_ISLAND
				point.targetIsland = targetIslandiId
				point.targetPos = target
				island.islandConnectors = append(island.islandConnectors, point.pos)
			}

			island.points[c] = point
			islands.allPoints[c] = point
		}

		islands.islands[id] = island
	}
}

func (islands Islands) findNextPoint(point Point, direction Direction) Coordinate {
	curPos := point.pos
	curDir := direction
	for {
		switch curDir {
		case UP:
			curPos = curPos.top()
		case RIGHT:
			curPos = curPos.right()
		case DOWN:
			curPos = curPos.bottom()
		case LEFT:
			curPos = curPos.left()
		}

		symbol := Symbol(islands.grid.at(curPos))
		if symbol == '.' {
			return curPos
		}

		curDir = symbol.nextDirection(curDir)
	}
}

func (island Island) string() string {
	s := fmt.Sprintf("Island with id %v: \n", island.id)
	for c, point := range island.points {
		s += fmt.Sprintf("%v: %v\n", c.string(), point.string())
	}
	return s
}

func (island Island) stringIslandConnections() string {
	s := fmt.Sprintf("Island with id %v: \n", island.id)
	for c, point := range island.points {
		if point.targetType != TARGET_ISLAND {
			continue
		}
		s += fmt.Sprintf("%v: %v\n", c.string(), point.string())
	}
	return s
}

type Islands struct {
	islands      map[int]Island
	cToIslandIds map[Coordinate]int
	allPoints    map[Coordinate]Point
	grid         Grid
}

func (grid Grid) buildIslands() Islands {
	islands := make(map[int]Island)
	cToIslandIds := make(map[Coordinate]int)
	allPoints := make(map[Coordinate]Point)
	islandId := 0
	for y, row := range grid {
		for x, r := range row {
			if r != '.' {
				continue
			}

			c := Coordinate{x, y}
			if _, ok := allPoints[c]; ok {
				continue
			}

			island := grid.constructIsland(c, islandId)
			islands[island.id] = island
			islandId++
			maps.Copy(allPoints, island.points)
			for coordinate := range island.points {
				cToIslandIds[coordinate] = island.id
			}
		}
	}
	return Islands{islands, cToIslandIds, allPoints, grid}
}

func (islands Islands) fill(island Island, start, end Point, fillAllIslands bool) {
	expectedSize := len(island.points)
	if fillAllIslands {
		expectedSize = 0
		for _, island := range islands.islands {
			expectedSize += len(island.points)
		}
	}

	visited := make(map[Coordinate]struct{})

	path := make([]Coordinate, expectedSize)
	var finalPath []Coordinate
	directions := make([]Direction, expectedSize)
	var finalDirections []Direction

	numPossiblePaths := 0

	var traverse func(point Point, comingFrom Direction, depth int)
	traverse = func(point Point, comingFrom Direction, depth int) {
		path[depth-1] = point.pos
		directions[depth-1] = comingFrom
		//fmt.Printf("%v depth %v, path: %v \n", island.id, depth, path[:depth])
		visited[point.pos] = struct{}{}

		if depth == expectedSize {
			finishConditionIsland := !fillAllIslands && point.targetType == TARGET_ISLAND
			finishConditionAllIslands := fillAllIslands && point.pos == end.pos
			if finishConditionIsland || finishConditionAllIslands {
				// found perfect route
				finalPath = slices.Clone(path)
				finalDirections = slices.Clone(directions)
				numPossiblePaths++
			}
			delete(visited, point.pos)
			return
		}

		if comingFrom != FROM_CONNECTION && point.targetType != NO_TARGET {
			_, ok := visited[point.targetPos]
			if !ok && (point.targetType == TARGET_POS || fillAllIslands) {
				// Into wormhole
				traverse(islands.allPoints[point.targetPos], FROM_CONNECTION, depth+1)
			}

			if point.targetType == TARGET_ISLAND && !fillAllIslands {
				for i := 0; i < len(island.islandConnectors); i++ {
					possibleTargetPos := island.islandConnectors[i]
					_, ok := visited[possibleTargetPos]
					if !ok {
						// Into wormhole
						traverse(islands.allPoints[possibleTargetPos], FROM_CONNECTION, depth+1)
					}
				}
			}

			delete(visited, point.pos)
			return
		}

		_, ok := visited[point.pos.top()]
		if !ok && point.top.anotherPoint() {
			traverse(islands.allPoints[point.pos.top()], UP, depth+1)
		}
		_, ok = visited[point.pos.right()]
		if !ok && point.right.anotherPoint() {
			traverse(islands.allPoints[point.pos.right()], RIGHT, depth+1)

		}
		_, ok = visited[point.pos.bottom()]
		if !ok && point.bottom.anotherPoint() {
			traverse(islands.allPoints[point.pos.bottom()], DOWN, depth+1)

		}
		_, ok = visited[point.pos.left()]
		if !ok && point.left.anotherPoint() {
			traverse(islands.allPoints[point.pos.left()], LEFT, depth+1)
		}

		delete(visited, point.pos)
	}

	traverse(start, FROM_CONNECTION, 1)

	if numPossiblePaths > 2 {
		//fmt.Printf("Island with id %v has %v possible paths\n", island.id, numPossiblePaths)
		return
	}

	if numPossiblePaths == 0 {
		fmt.Printf("Island with id %v has no possible path!!!\n", island.id)
		return
	}

	// Now modify points
	finalDirections = append(finalDirections, FROM_CONNECTION)
	for i, pos := range finalPath {
		comingFrom := finalDirections[i]
		lookAheadDir := finalDirections[i+1]

		point := islands.allPoints[pos]

		if comingFrom == UP {
			point.bottom.t = CONNECTED
		}

		switch comingFrom {
		case UP:
			point.bottom.t = CONNECTED
		case RIGHT:
			point.left.t = CONNECTED
		case DOWN:
			point.top.t = CONNECTED
		case LEFT:
			point.right.t = CONNECTED
		}

		switch lookAheadDir {
		case UP:
			point.top.t = CONNECTED
		case RIGHT:
			point.right.t = CONNECTED
		case DOWN:
			point.bottom.t = CONNECTED
		case LEFT:
			point.left.t = CONNECTED
		}

		// draw point into grid
		islands.grid.set(pos, point.deduceSymbol())
	}
}

func (islands Islands) fillIsland(island Island, start Point) {
	islands.fill(island, start, Point{}, false)
}

func (islands Islands) fillRemainingIslands(start, end Point) {
	islands.fill(Island{}, start, end, true)
}
