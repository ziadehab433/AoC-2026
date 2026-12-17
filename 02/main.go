package main

import (
	"fmt"
	"os"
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

	sum := 0
	wayPoints := "roygbv"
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
