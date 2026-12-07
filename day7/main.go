package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

const INPUT = "input.txt"

const (
	EXACT    = 0
	RELATIVE = 1
	BETWEEN  = 2
)

type Variant int

type Coordinate struct {
	x int
	y int
}

type Location struct {
	variant       Variant
	at            Coordinate
	diff          Coordinate
	diffFrom      string
	betweenFirst  string
	betweenSecond string
}

func main() {
	input, _ := os.ReadFile(INPUT)
	lines := strings.Split(string(input), "\n")

	locations := make(map[string]Location)
	for _, line := range lines {
		parts := strings.Split(line, " ")
		locName := parts[0]

		if strings.Contains(line, "is at") {
			xStr, yStr, _ := strings.Cut(parts[3], ",")
			x, _ := strconv.Atoi(xStr)
			y, _ := strconv.Atoi(yStr)
			locations[locName] = Location{variant: EXACT, at: Coordinate{x, y}}
		} else if strings.Contains(line, "is between") {
			locations[locName] = Location{variant: BETWEEN, betweenFirst: parts[3], betweenSecond: parts[5]}
		} else {
			xStr, yStr, _ := strings.Cut(parts[2], ",")
			x, _ := strconv.Atoi(xStr)
			y, _ := strconv.Atoi(yStr)
			locations[locName] = Location{variant: RELATIVE, diff: Coordinate{x, y}, diffFrom: parts[4]}
		}
	}

	//fmt.Printf("%+v\n\n", locations)

	var find func(locName string) Coordinate
	find = func(locName string) Coordinate {
		location := locations[locName]
		if location.variant == EXACT {
			return location.at
		}

		var exactLocation Coordinate
		if location.variant == RELATIVE {
			fromCoordinate := find(location.diffFrom)
			exactLocation = Coordinate{
				fromCoordinate.x + location.diff.x,
				fromCoordinate.y + location.diff.y,
			}
		} else {
			firstCoordinate := find(location.betweenFirst)
			secondCoordinate := find(location.betweenSecond)
			exactLocation = Coordinate{
				(firstCoordinate.x + secondCoordinate.x) / 2,
				(firstCoordinate.y + secondCoordinate.y) / 2,
			}
		}
		fmt.Printf("%v at %v,%v\n", locName, exactLocation.x, exactLocation.y)
		locations[locName] = Location{variant: EXACT, at: exactLocation}
		return exactLocation
	}

	fmt.Println(find("SHOVEL"))
}
