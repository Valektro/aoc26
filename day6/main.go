package main

import (
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

const INPUT = "input.txt"

func main() {
	input, _ := os.ReadFile(INPUT)
	lines := strings.Split(string(input), "\n")

	board := make(map[int][]int)
	for _, line := range lines {
		idStr, neighboursStr, _ := strings.Cut(line, "-")
		id, _ := strconv.Atoi(idStr)

		neighbours := strings.Split(neighboursStr, ",")
		for _, nStr := range neighbours {
			n, _ := strconv.Atoi(nStr)
			board[id] = append(board[id], n)
			board[n] = append(board[n], id)
		}
	}

	pathLengthToCenter := int(math.Sqrt(float64(len(board))) - 1)
	corners := []int{}
	for id, neighbours := range board {
		if len(neighbours) == 2 {
			corners = append(corners, id)
		}
	}

	// Three corners are needed for center identification
	set1 := findNodesWithExactPathDistance(board, corners[0], pathLengthToCenter)
	set2 := findNodesWithExactPathDistance(board, corners[1], pathLengthToCenter)
	set3 := findNodesWithExactPathDistance(board, corners[2], pathLengthToCenter)
	for id := range set1 {
		_, inSet2 := set2[id]
		_, inSet3 := set3[id]
		if inSet2 && inSet3 {
			fmt.Printf("Center node has id %v\n", id)
			break
		}
	}

	// Now find coordinates of 2026
	target := 2026
	knownCoordinates := []Coordinate{
		{id: 1, x: 47, y: 30},
		{id: 2, x: 29, y: 59},
		{id: 3, x: 56, y: 35},
		{id: 724, x: 27, y: 33}, // found with a few randowm tries, exactly determined through 1, 2, 3
	}
	whiteList := make(map[Coordinate]struct{})
	for _, c := range knownCoordinates {
		distance1 := findDistanceToNode(board, c.id, target)
		whiteList = generatePossibleCoordinates(Coordinate{x: c.x, y: c.y}, distance1, whiteList)
	}

	fmt.Println(whiteList)
}

type Node struct {
	id       int
	distance int
}

func findNodesWithExactPathDistance(board map[int][]int, startId, pathDistance int) map[int]struct{} {
	resultSet := make(map[int]struct{})
	marked := map[int]struct{}{startId: {}}
	queue := []Node{{id: startId, distance: 0}}

	for len(queue) > 0 {
		node := queue[0]
		queue = queue[1:]

		if node.distance == pathDistance {
			resultSet[node.id] = struct{}{}
			continue
		}

		for _, n := range board[node.id] {
			if _, ok := marked[n]; ok {
				continue
			}

			marked[n] = struct{}{}
			queue = append(queue, Node{id: n, distance: node.distance + 1})
		}
	}

	return resultSet
}

func findDistanceToNode(board map[int][]int, startId, targetId int) int {
	marked := map[int]struct{}{startId: {}}
	queue := []Node{{id: startId, distance: 0}}

	for len(queue) > 0 {
		node := queue[0]
		queue = queue[1:]

		for _, n := range board[node.id] {
			if n == targetId {
				return node.distance + 1
			}
			if _, ok := marked[n]; ok {
				continue
			}

			marked[n] = struct{}{}
			queue = append(queue, Node{id: n, distance: node.distance + 1})
		}
	}

	return 0
}

type Coordinate struct {
	x  int
	y  int
	id int
}

func generatePossibleCoordinates(center Coordinate, distance int, whiteList map[Coordinate]struct{}) map[Coordinate]struct{} {
	resultSet := make(map[Coordinate]struct{})
	for xStep := 0; xStep <= distance; xStep++ {
		yStep := distance - xStep

		candidates := []Coordinate{
			{x: center.x + xStep, y: center.y + yStep},
			{x: center.x - xStep, y: center.y + yStep},
			{x: center.x + xStep, y: center.y - yStep},
			{x: center.x - xStep, y: center.y - yStep},
		}

		for _, candidate := range candidates {
			if len(whiteList) == 0 {
				resultSet[candidate] = struct{}{}
			}

			_, ok := whiteList[candidate]
			if ok {
				resultSet[candidate] = struct{}{}
			}
		}
	}

	return resultSet
}
