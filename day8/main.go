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
	_, seed, _ := strings.Cut(lines[0], ": ")
	_, startIndexStr, _ := strings.Cut(lines[1], ": ")
	startIndex, _ := strconv.Atoi(startIndexStr)
	_, pwLengthStr, _ := strings.Cut(lines[2], ": ")
	pwLength, _ := strconv.Atoi(pwLengthStr)

	startIndex += 100000000000000

	initialPWLength := math.Sqrt(float64(startIndex)*2) * 2
	seedStart := expandSeed(seed, int(initialPWLength))

	idxLast := 0
	idxCurrent := len(seed) + 1
	step := 2
	for ; ; step++ {
		idxLast = idxCurrent
		idxCurrent += (step - 1)

		if idxLast <= startIndex && idxCurrent+step >= startIndex+pwLength {
			break
		}
	}
	lastSlice := reverse(seedStart[step-2 : 2*(step-1)-1])
	currentSlice := reverse(seedStart[step-1 : 2*step-1])
	fullSlice := lastSlice + currentSlice
	relativeIndex := startIndex - idxLast

	password := fullSlice[relativeIndex : relativeIndex+pwLength]
	fmt.Printf("Password is %v\n", password)
}

func expandSeed(seed string, minLen int) string {
	pw := seed
	step := 1
	for len(pw) < minLen {
		slice := pw[step-1 : 2*step-1]
		pw += reverse(slice)
		step++
	}
	return pw
}

func reverse(s string) string {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}
