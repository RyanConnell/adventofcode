package main

import (
	"fmt"

	"github.com/RyanConnell/adventofcode/pkg/parser"
)

func main() {
	lines := parser.MustReadFile("input/sample.txt")

	solutionPart1, err := solve(lines)
	if err != nil {
		fmt.Printf("Error: %v", err)
		return
	}
	fmt.Printf("Part 1 Result: %d\n", solutionPart1)

	solutionPart2, err := solvePart2(lines)
	if err != nil {
		fmt.Printf("Error: %v", err)
		return
	}
	fmt.Printf("Part 2 Result: %d\n", solutionPart2)
}

/// Part 1 \\\

var ordering []rune = []rune{'r', 'o', 'y', 'g', 'b', 'v'}
var distances = map[rune]int{
	'r': 0,
	'o': 1,
	'y': 2,
	'g': 3,
	'b': 4,
	'v': 5,
}

func solve(lines []string) (int, error) {
	var travelled int
	start := 'r'
	for _, next := range lines[0] {
		distance := distances[next] - distances[start]
		if distance <= 0 {
			distance += 6
		}
		start = next
		travelled += distance
	}
	return travelled, nil
}

/// Part 2 \\\

func solvePart2(lines []string) (int, error) {
	paths := make(map[rune]int)
	start := 'r'
	for _, char := range lines[0] {
		paths[char]++
	}

	var travelled int
	for {
		// Find next best move
		var next string
		for i := 0; i <= 6; i++ {
			check := ordering[(distances[start]-i+6)%6]
			if paths[check] > 0 {
				paths[check]--
				next = string(check)
				break
			}
		}
		if next == "" {
			break
		}

		distance := distances[rune(next[0])] - distances[start]
		if distance <= 0 {
			distance += 6
		}
		start = rune(next[0])
		travelled += distance
	}

	return travelled, nil
}
