package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strconv"
)

const INPUT = "input.txt"

type IDCount struct {
	id    int
	count int
}

func IDCountMax() IDCount {
	return IDCount{0, math.MaxInt64}
}

func swap[T any](first, second *T) {
	*first, *second = *second, *first
}

func main() {
	file, _ := os.Open(INPUT)
	defer file.Close()

	counts := make(map[int]int)
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		id, err := strconv.Atoi(scanner.Text())
		if err != nil {
			continue
		}
		counts[id] += 1
	}

	max1, max2, max3 := IDCount{}, IDCount{}, IDCount{}
	min1, min2, min3 := IDCountMax(), IDCountMax(), IDCountMax()
	for id, count := range counts {
		if count > max3.count {
			max3 = IDCount{id, count}
			if max3.count > max2.count {
				swap(&max2, &max3)
			}
			if max2.count > max1.count {
				swap(&max1, &max2)
			}
		}

		if count < min3.count {
			min3 = IDCount{id, count}
			if min3.count < min2.count {
				swap(&min2, &min3)
			}
			if min2.count < min1.count {
				swap(&min1, &min2)
			}
		}
	}

	maxProduct := max1.id * max2.id * max3.id
	minProduct := min1.id * min2.id * min3.id
	fmt.Printf("Max: %v %v %v, Product: %v \n", max1, max2, max3, maxProduct)
	fmt.Printf("Min: %v %v %v, Product: %v \n", min1, min2, min3, minProduct)
}
