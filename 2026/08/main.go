package main

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/RyanConnell/adventofcode/pkg/parser"
)

func main() {
	lines := parser.MustReadFile("input/sample.txt")

	solutionPart1, err := solve(lines)
	if err != nil {
		fmt.Printf("Error: %v", err)
		return
	}
	fmt.Printf("Part 1 Result: %s\n", solutionPart1)

	solutionPart2, err := solvePart2(lines)
	if err != nil {
		fmt.Printf("Error: %v", err)
		return
	}
	fmt.Printf("Part 2 Result: %s\n", solutionPart2)
}

/// Part 1 \\\

func reverse(str string) string {
	bytes := []byte(str)
	for i := 0; i < len(str)/2; i++ {
		bytes[i], bytes[len(str)-1-i] = bytes[len(str)-1-i], bytes[i]
	}
	return string(bytes)
}

func parseInput(lines []string) (string, int, int, error) {
	seed := strings.Split(lines[0], " ")[1]
	start, err := strconv.Atoi(strings.Split(lines[1], " ")[2])
	if err != nil {
		return "", 0, 0, err
	}
	length, err := strconv.Atoi(strings.Split(lines[2], " ")[2])
	if err != nil {
		return "", 0, 0, err
	}
	return seed, start, length, nil
}

func solve(lines []string) (string, error) {
	seed, start, length, err := parseInput(lines)
	if err != nil {
		return "", err
	}

	var i int
	for {
		seed += reverse(seed[i : i+i+1])
		i++
		if len(seed) >= start+length {
			return seed[start-1 : start+length-1], nil
		}
	}
}

/// Part 2 \\\

func solvePart2(lines []string) (string, error) {
	return "", nil
}
