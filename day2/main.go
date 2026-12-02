package main

import (
	"fmt"
	"os"
	"strings"
)

const INPUT = "input.txt"

func main() {
	input, _ := os.ReadFile(INPUT)
	lines := strings.Split(string(input), "\n")
	for _, line := range lines {
		fmt.Println(line)
		fmt.Printf("Normal distance: %v\n", normalDistance(line))
		fmt.Printf("Rearranged distance: %v\n\n", rearrangedDistance(line))
	}
}

func normalDistance(line string) int {
	waypoints := []rune{'r', 'o', 'y', 'g', 'b', 'v'}
	currentIndex := 0
	distance := 0
	for _, waypoint := range line {
		for {
			distance++
			currentIndex = (currentIndex + 1) % len(waypoints)
			if waypoints[currentIndex] == waypoint {
				break
			}
		}
	}
	return distance
}

func rearrangedDistance(line string) int {
	waypoints := []rune{'r', 'o', 'y', 'g', 'b', 'v'}
	stock := make(map[rune]int)
	for _, waypoint := range line {
		stock[waypoint] += 1
	}

	currentIndex := 0
	distance := 0
	for range len(line) {
		for i := range 6 {
			checkWaypoint := waypoints[(currentIndex-i+6)%len(waypoints)]
			if stock[checkWaypoint] > 0 {
				stock[checkWaypoint] -= 1
				distance += (6 - i)
				currentIndex += (6 - i)
				break
			}
		}
	}
	return distance
}
