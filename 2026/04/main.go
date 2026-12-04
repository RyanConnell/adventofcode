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

func solve(lines []string) (int, error) {
	var total int
	for _, line := range lines {
		var match bool
		for i := 1; i <= len(line); i++ {
			if _, ok := matches(line, i); ok {
				total += i
				match = true
				break
			}
		}
		if !match {
			return 0, fmt.Errorf("missed line result")
		}
	}
	return total, nil
}

func matches(str string, size int) (string, bool) {
	var next string
	target := []rune(str[:size])
	for i := 1; i <= len(str)/size; i++ {
		if (i+1)*size > len(str) {
			next = str[i*size:]
		} else {
			next = str[i*size : (i+1)*size]
		}

		for j := range size {
			if j >= len(next) {
				break
			}
			// Replace question marks if needed
			if target[j] == '?' && next[j] != '?' {
				target[j] = rune(next[j])
				continue
			}
			if target[j] != '?' && next[j] == '?' {
				continue
			}

			if target[j] != rune(next[j]) {
				return "", false
			}
		}
	}

	return string(target), true
}

/// Part 2 \\\

func solvePart2(lines []string) (int, error) {
	input := lines[0]
	for _, line := range lines[1:] {
		input += line
	}
	for i := 1; i <= len(input); i++ {
		if _, ok := matches(input, i); ok {
			return i, nil
		}
	}
	return 0, fmt.Errorf("missed line result")
}
