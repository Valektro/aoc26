package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"gonum.org/v1/gonum/mat"
)

const INPUT = "input.txt"
const TARGET = "X"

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

func main() {
	input, _ := os.ReadFile(INPUT)
	lines := strings.Split(string(input), "\n")

	coordinates := make(map[string]Coordinate)
	betweens := []BetweenInstruction{}
	diffs := []DiffInstruction{}
	namesMap := make(map[string]int)
	for _, line := range lines {
		parts := strings.Split(line, " ")
		if strings.Contains(line, "is at") {
			xStr, yStr, _ := strings.Cut(parts[3], ",")
			x, _ := strconv.Atoi(xStr)
			y, _ := strconv.Atoi(yStr)
			coordinates[parts[0]] = Coordinate{x, y}
			namesMap[parts[0]] = 0
		} else if strings.Contains(line, "is between") {
			betweens = append(betweens, BetweenInstruction{left: parts[3], center: parts[0], right: parts[5]})
			namesMap[parts[0]] = 0
			namesMap[parts[3]] = 0
			namesMap[parts[5]] = 0
		} else {
			xStr, yStr, _ := strings.Cut(parts[2], ",")
			x, _ := strconv.Atoi(xStr)
			y, _ := strconv.Atoi(yStr)
			diffs = append(diffs, DiffInstruction{from: parts[4], to: parts[0], diff: Coordinate{x, y}})
			namesMap[parts[0]] = 0
			namesMap[parts[4]] = 0
		}
	}
	names := []string{}
	for name := range namesMap {
		names = append(names, name)
	}
	for index, name := range names {
		namesMap[name] = index
	}

	rowCount := len(coordinates) + len(diffs) + len(betweens)
	aVec := []float64{}
	bxVec := []float64{}
	byVec := []float64{}

	// EXACT = (x, y)
	for name, c := range coordinates {
		row := make([]float64, len(names))
		row[namesMap[name]] = 1
		aVec = append(aVec, row...)

		bxVec = append(bxVec, float64(c.x))
		byVec = append(byVec, float64(c.y))
	}

	// TO - FROM = (diffX, diffY)
	for _, d := range diffs {
		row := make([]float64, len(names))
		row[namesMap[d.to]] = 1
		row[namesMap[d.from]] = -1
		aVec = append(aVec, row...)

		bxVec = append(bxVec, float64(d.diff.x))
		byVec = append(byVec, float64(d.diff.y))
	}

	// 2*CENTER - LEFT - RIGHT = (0, 0)
	for _, b := range betweens {
		row := make([]float64, len(names))
		row[namesMap[b.center]] = 2
		row[namesMap[b.left]] = -1
		row[namesMap[b.right]] = -1
		aVec = append(aVec, row...)

		bxVec = append(bxVec, 0)
		byVec = append(byVec, 0)
	}

	a := mat.NewDense(rowCount, len(names), aVec)
	bx := mat.NewVecDense(rowCount, bxVec)
	by := mat.NewVecDense(rowCount, byVec)

	var svd mat.SVD
	svd.Factorize(a, mat.SVDThin)
	rank := svd.Rank(1e-12)

	var resX mat.VecDense
	svd.SolveVecTo(&resX, bx, rank)
	fmt.Printf("x: %.2f\n", resX.AtVec(namesMap[TARGET]))

	var resY mat.VecDense
	svd.SolveVecTo(&resY, by, rank)
	fmt.Printf("y: %.2f\n", resY.AtVec(namesMap[TARGET]))
}
