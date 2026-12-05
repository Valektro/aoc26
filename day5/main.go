package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

const INPUT = "input.txt"

func main() {
	input, _ := os.ReadFile(INPUT)
	entries := strings.Split(string(input), " ")
	buttons := []Button{}
	for _, entry := range entries {
		entry, _ = strings.CutPrefix(entry, "[")
		entry, _ = strings.CutSuffix(entry, "]")

		if entry == "bksp" {
			buttons = append(buttons, Bksp{})
		} else if entry == "oct" {
			buttons = append(buttons, Oct{})
		} else if strings.Contains(entry, "*") {
			factor, _ := strconv.Atoi(entry[1:])
			buttons = append(buttons, Multiply{factor: factor})
		} else if strings.Contains(entry, "/") {
			denominator, _ := strconv.Atoi(entry[1:])
			buttons = append(buttons, Divide{denominator: denominator})
		} else if strings.Contains(entry, "->") {
			buttons = append(buttons, Replace{from: rune(entry[0]), to: rune(entry[3])})
		} else {
			buttons = append(buttons, Append{number: rune(entry[0])})
		}
	}

	sumThreeButtons := threeButtonPresses(buttons)
	fmt.Printf("Sum for at most three button presses: %v\n", sumThreeButtons)

	sumAllPossibleNumbers := allPossibleNumbers(buttons)
	fmt.Printf("Sum of all possible numbers: %v\n", sumAllPossibleNumbers)
}

func threeButtonPresses(buttons []Button) int {
	reachables := make(map[string]struct{})

	var traverse func(displayed string, depth, currentDepth int)
	traverse = func(displayed string, depth, currentDepth int) {
		reachables[displayed] = struct{}{}
		if depth == currentDepth {
			return
		}

		for _, button := range buttons {
			traverse(button.apply(displayed), depth, currentDepth+1)
		}
	}

	traverse("0", 3, 0)
	return sumReachables(reachables)
}

func allPossibleNumbers(buttons []Button) int {
	reachables := make(map[string]struct{})

	var traverse func(displayed string)
	traverse = func(displayed string) {
		reachables[displayed] = struct{}{}
		for _, button := range buttons {
			applied := button.apply(displayed)
			_, alreadyTraversed := reachables[applied]
			if alreadyTraversed || len(applied) > 4 {
				continue
			}
			traverse(applied)
		}
	}

	traverse("0")
	return sumReachables(reachables)
}

func sumReachables(reachables map[string]struct{}) int {
	sum := 0
	for number := range reachables {
		value, _ := strconv.Atoi(number)
		sum += value
	}
	return sum
}
