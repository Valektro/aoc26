package main

import (
	"fmt"
	"os"
	"slices"
	"strings"
)

const INPUT = "input.txt"

func main() {
	input, _ := os.ReadFile(INPUT)

	sumPerLine := 0
	codes := strings.Split(string(input), "\n")
	for _, code := range codes {
		if len(code) == 0 {
			continue
		}
		sumPerLine += countInstructions(code)
	}
	fmt.Printf("Sum of instructions for all codes(per line): %v\n", sumPerLine)

	giantCode := strings.ReplaceAll(string(input), "\n", "")
	fmt.Printf("Instructions needed for giant code: %v\n", countInstructions(giantCode))
}

func countInstructions(code string) int {
	for i := 1; i <= len(code); i++ {
		mask := slices.Repeat([]rune{'?'}, i)
		maskFits := true
		for index, c := range code {
			if c == '?' || c == mask[index%i] {
				continue
			}
			if mask[index%i] == '?' {
				mask[index%i] = c
				continue
			}

			maskFits = false
			break
		}

		if maskFits {
			return i
		}
	}
	return 0
}
