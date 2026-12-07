package main

import (
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

const INPUT = "input.txt"
const TARGET = "X"
const LIMIT = 20

type Coordinate struct {
	x int
	y int
}

type BetweenInstruction struct {
	left              string
	center            string
	right             string
	markedForDeletion bool
}

type DiffInstruction struct {
	from              string
	to                string
	diff              Coordinate
	markedForDeletion bool
}

type RenameInstruction struct {
	name1 string
	name2 string
}

func main() {
	input, _ := os.ReadFile(INPUT)
	lines := strings.Split(string(input), "\n")

	coordinates := make(map[string]Coordinate)
	betweens := []BetweenInstruction{}
	diffs := []DiffInstruction{}
	for _, line := range lines {
		parts := strings.Split(line, " ")
		if strings.Contains(line, "is at") {
			xStr, yStr, _ := strings.Cut(parts[3], ",")
			x, _ := strconv.Atoi(xStr)
			y, _ := strconv.Atoi(yStr)
			coordinates[parts[0]] = Coordinate{x, y}
		} else if strings.Contains(line, "is between") {
			betweens = append(betweens, BetweenInstruction{left: parts[3], center: parts[0], right: parts[5]})
		} else {
			xStr, yStr, _ := strings.Cut(parts[2], ",")
			x, _ := strconv.Atoi(xStr)
			y, _ := strconv.Atoi(yStr)
			diffs = append(diffs, DiffInstruction{from: parts[4], to: parts[0], diff: Coordinate{x, y}})
		}
	}

	diffs, betweens = eliminateUniques(coordinates, diffs, betweens)

	/*nameCounts := countNames(coordinates, diffs, betweens)
	for name, count := range nameCounts {
		if count != 2 {
			fmt.Printf("%v appears %v times\n", name, count)
		}
	}*/

	renames, diffs := findRenamesInDiffs(diffs)
	betweenRenames, betweens := findRenamesInBetweens(betweens)
	renames = append(renames, betweenRenames...)

	counter := 0
	for {
		if counter > LIMIT {
			break
		}
		counter++

		targetCoordinate, ok := coordinates[TARGET]
		if ok {
			fmt.Printf("%v is at %v,%v", TARGET, targetCoordinate.x, targetCoordinate.y)
			break
		}

		fmt.Println("---")
		fmt.Printf("Len coordinates: %v\n", len(coordinates))
		fmt.Printf("Len betweens: %v\n", len(betweens))
		fmt.Printf("Len diffs: %v\n", len(diffs))
		fmt.Printf("Len renames: %v\n", len(renames))
		fmt.Println("---")

		diffs = resolveDiffInstructions(coordinates, diffs)
		betweens = resolveBetweenInstructions(coordinates, betweens)
		renames = resolveRenameInstructions(coordinates, renames)
	}

	fmt.Println("---")
	fmt.Printf("Len coordinates: %v\n", len(coordinates))
	fmt.Printf("Len betweens: %v\n", len(betweens))
	fmt.Printf("Len diffs: %v\n", len(diffs))
	fmt.Printf("Len renames: %v\n", len(renames))
	fmt.Println("---")

	//printCoordinates(coordinates)
}

func findRenamesInDiffs(diffs []DiffInstruction) ([]RenameInstruction, []DiffInstruction) {
	renames := []RenameInstruction{}
	for i, d1 := range diffs {
		for j := i + 1; j < len(diffs); j++ {
			d2 := diffs[j]

			if d1.diff != d2.diff {
				continue
			}

			if d1.from == d2.from {
				renames = append(renames, RenameInstruction{d1.to, d2.to})
				diffs[i].markedForDeletion = true
				diffs[j].markedForDeletion = true
				continue
			}
			if d1.to == d2.to {
				renames = append(renames, RenameInstruction{d1.from, d2.from})
				diffs[i].markedForDeletion = true
				diffs[j].markedForDeletion = true
				continue
			}
		}
	}

	remainingDiffs := []DiffInstruction{}
	for _, diff := range diffs {
		if diff.markedForDeletion {
			continue
		}
		remainingDiffs = append(remainingDiffs, diff)
	}

	return renames, remainingDiffs
}

func findRenamesInBetweens(betweens []BetweenInstruction) ([]RenameInstruction, []BetweenInstruction) {
	renames := []RenameInstruction{}
	for i, b1 := range betweens {
		for j := i + 1; j < len(betweens); j++ {
			b2 := betweens[j]

			if b1.left == b2.left && b1.center == b2.center {
				renames = append(renames, RenameInstruction{b1.right, b2.right})
				betweens[i].markedForDeletion = true
				betweens[j].markedForDeletion = true
				continue
			}
			if b1.left == b2.left && b1.right == b2.right {
				renames = append(renames, RenameInstruction{b1.center, b2.center})
				betweens[i].markedForDeletion = true
				betweens[j].markedForDeletion = true
				continue
			}
			if b1.right == b2.right && b1.center == b2.center {
				renames = append(renames, RenameInstruction{b1.left, b2.left})
				betweens[i].markedForDeletion = true
				betweens[j].markedForDeletion = true
				continue
			}
			if b1.left == b2.right && b1.right == b2.left {
				renames = append(renames, RenameInstruction{b1.center, b2.center})
				betweens[i].markedForDeletion = true
				betweens[j].markedForDeletion = true
				continue
			}
		}
	}

	remainingBetweens := []BetweenInstruction{}
	for _, between := range betweens {
		if between.markedForDeletion {
			continue
		}
		remainingBetweens = append(remainingBetweens, between)
	}

	return renames, remainingBetweens
}

func resolveDiffInstructions(coordinates map[string]Coordinate, diffs []DiffInstruction) []DiffInstruction {
	remainingDiffs := []DiffInstruction{}
	for _, d := range diffs {
		from, ok := coordinates[d.from]
		if ok {
			coordinates[d.to] = Coordinate{
				from.x + d.diff.x,
				from.y + d.diff.y,
			}
			continue
		}

		to, ok := coordinates[d.to]
		if ok {
			coordinates[d.from] = Coordinate{
				to.x - d.diff.x,
				to.y - d.diff.y,
			}
			continue
		}

		remainingDiffs = append(remainingDiffs, d)
	}

	return remainingDiffs
}

func resolveBetweenInstructions(coordinates map[string]Coordinate, betweens []BetweenInstruction) []BetweenInstruction {
	remainingBetweens := []BetweenInstruction{}
	for _, b := range betweens {
		left, leftPresent := coordinates[b.left]
		center, centerPresent := coordinates[b.center]
		right, rightPresent := coordinates[b.right]

		if leftPresent && rightPresent {
			coordinates[b.center] = Coordinate{
				(left.x + right.x) / 2,
				(left.y + right.y) / 2,
			}
			continue
		}

		if leftPresent && centerPresent {
			coordinates[b.right] = Coordinate{
				2*center.x - left.x,
				2*center.y - left.y,
			}
			continue
		}

		if rightPresent && centerPresent {
			coordinates[b.left] = Coordinate{
				2*center.x - right.x,
				2*center.y - right.y,
			}
			continue
		}

		remainingBetweens = append(remainingBetweens, b)
	}

	return remainingBetweens
}

func resolveRenameInstructions(coordinates map[string]Coordinate, renames []RenameInstruction) []RenameInstruction {
	remainingRenames := []RenameInstruction{}
	for _, r := range renames {
		name1Coordinates, ok := coordinates[r.name1]
		if ok {
			coordinates[r.name2] = name1Coordinates
			continue
		}

		name2Coordinates, ok := coordinates[r.name2]
		if ok {
			coordinates[r.name1] = name2Coordinates
			continue
		}

		remainingRenames = append(remainingRenames, r)
	}

	return remainingRenames
}

func countNames(coordinates map[string]Coordinate, diffs []DiffInstruction, betweens []BetweenInstruction) map[string]int {
	nameCounts := make(map[string]int)
	for name := range coordinates {
		nameCounts[name] += 1
	}
	for _, d := range diffs {
		nameCounts[d.from] += 1
		nameCounts[d.to] += 1
	}
	for _, b := range betweens {
		nameCounts[b.left] += 1
		nameCounts[b.center] += 1
		nameCounts[b.right] += 1
	}

	return nameCounts
}

func eliminateUniques(coordinates map[string]Coordinate, diffs []DiffInstruction,
	betweens []BetweenInstruction) ([]DiffInstruction, []BetweenInstruction) {

	nameCounts := countNames(coordinates, diffs, betweens)
	uniques := make(map[string]struct{})
	for name, count := range nameCounts {
		if count == 1 && name != TARGET {
			uniques[name] = struct{}{}
		}
	}

	for name := range coordinates {
		if _, ok := uniques[name]; ok {
			delete(coordinates, name)
		}
	}

	remainingDiffs := []DiffInstruction{}
	for _, d := range diffs {
		if _, ok := uniques[d.from]; ok {
			continue
		}
		if _, ok := uniques[d.to]; ok {
			continue
		}
		remainingDiffs = append(remainingDiffs, d)
	}

	remainingBetweens := []BetweenInstruction{}
	for _, b := range betweens {
		if _, ok := uniques[b.left]; ok {
			continue
		}
		if _, ok := uniques[b.center]; ok {
			continue
		}
		if _, ok := uniques[b.right]; ok {
			continue
		}
		remainingBetweens = append(remainingBetweens, b)
	}

	return remainingDiffs, remainingBetweens
}

func printCoordinates(coordinates map[string]Coordinate) {
	names := []string{}
	for name := range coordinates {
		names = append(names, name)
	}

	sort.Slice(names, func(i, j int) bool {
		return names[i] < names[j]
	})
	for _, name := range names {
		fmt.Println(name)
	}
}

/*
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
*/
