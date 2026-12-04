package main

import (
	"testing"

	"github.com/RyanConnell/adventofcode/pkg/tester"
)

func TestDay04(t *testing.T) {
	tester.TimeAndCheck(4, []tester.TestCase[int]{
		{
			Description: "Part 1 (sample)",
			File:        "sample.txt",
			Solution:    solve,
			Expected:    16,
		},
		{
			Description: "Part 1",
			File:        "input.txt",
			Solution:    solve,
			Expected:    8001,
		},
		{
			Description: "Part 2 (sample)",
			File:        "sample2.txt",
			Solution:    solvePart2,
			Expected:    16,
		},
		{
			Description: "Part 2",
			File:        "input.txt",
			Solution:    solvePart2,
			Expected:    1597,
		},
	})
}
