package main

import (
	"testing"

	"github.com/RyanConnell/adventofcode/pkg/tester"
)

func TestDay07(t *testing.T) {
	tester.TimeAndCheck(7, []tester.TestCase[string]{
		{
			Description: "Part 1 (sample)",
			File:        "sample.txt",
			Solution:    solve,
			Expected:    "10185,13797",
		},
		{
			Description: "Part 1",
			File:        "input.txt",
			Solution:    solve,
			Expected:    "18360,14915",
		},
		{
			Description: "Part 2 (sample2)",
			File:        "sample2.txt",
			Solution:    solvePart2,
			Expected:    "90,150",
		},
		{
			Description: "Part 2",
			File:        "sample3.txt",
			Solution:    solvePart2,
			Expected:    "30,30",
		},
		{
			Description: "Part 2",
			File:        "input.txt",
			Solution:    solvePart2,
			Expected:    "N/A",
		},
	})
}
