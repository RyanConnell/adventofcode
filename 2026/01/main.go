package main

import (
	"fmt"
	"sort"
	"strconv"

	"github.com/RyanConnell/adventofcode/pkg/parser"
)

func main() {
	lines := parser.MustReadFile("input/input.txt")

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

func sortedFrequencies(lines []string) []string {
	count := make(map[string]int)
	var uniqueLines []string
	for _, line := range lines {
		if _, ok := count[line]; !ok {
			uniqueLines = append(uniqueLines, line)
		}
		count[line] += 1
	}
	sort.Slice(uniqueLines, func(i, j int) bool {
		return count[uniqueLines[i]] < count[uniqueLines[j]]
	})
	return uniqueLines
}

func sumStrs(strs ...string) (int, error) {
	result, err := strconv.Atoi(strs[0])
	if err != nil {
		return 0, err
	}
	for _, str := range strs[1:] {
		v, err := strconv.Atoi(str)
		if err != nil {
			return 0, err
		}
		result *= v
	}
	return result, nil
}

func solve(lines []string) (int, error) {
	sorted := sortedFrequencies(lines)
	size := len(sorted)
	return sumStrs(sorted[size-3], sorted[size-2], sorted[size-1])
}

/// Part 2 \\\

func solvePart2(lines []string) (int, error) {
	sorted := sortedFrequencies(lines)
	return sumStrs(sorted[0], sorted[1], sorted[2])
}
