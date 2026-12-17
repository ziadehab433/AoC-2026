package main

import (
	"cmp"
	"fmt"
	"os"
	"slices"
)

func main() {
	input, err := os.ReadFile("./input.txt")
	if err != nil {
		fmt.Println("couldnt read file: ", err)
		os.Exit(1)
	}

	// POSIX standard for text files to
	// have a trailing '\n' at the end
	length := len(input)
	if input[length-1] == '\n' {
		input = input[:length-1]
	}

	wayPoints := []byte{'r', 'o', 'y', 'g', 'b', 'v'}
	input = rearrangeInput(input, wayPoints)

	sum := 0
	current := 1
	for _, v := range input {
		for {
			sum++
			if v == wayPoints[current] {
				current = (current + 1) % len(wayPoints)
				break
			}
			current = (current + 1) % len(wayPoints)
		}

	}

	fmt.Println("puzzle answer is ", sum)
}

func rearrangeInput(input, wayPoints []byte) []byte {
	slices.SortFunc(input, func(i, j byte) int {
		left := slices.Index(wayPoints, i)
		right := slices.Index(wayPoints, j)
		// because 'r' with index 0 should be in the front
		// the rest shoud be in descending order
		if left == 0 {
			return -1
		}
		return cmp.Compare(right, left)

	})

	return input
}
