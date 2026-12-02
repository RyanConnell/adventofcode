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
	seen := []bool{false, false, false, false, false, false}
	for _, char := range lines[0] {
		seen[distances[char]] = true
	}

	travelled := len(lines[0]) * 6
	for i := 1; i < 6; i++ {
		if seen[i] {
			travelled -= 6 - i
			break
		}
	}

	return travelled, nil
}
