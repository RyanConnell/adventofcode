package main

import (
	"testing"

	"github.com/RyanConnell/adventofcode/pkg/tester"
)

func TestDay01(t *testing.T) {
	tester.TimeAndCheck(1, []tester.TestCase[int]{
		{
			Description: "Part 1 (sample)",
			File:        "sample.txt",
			Solution:    solve,
			Expected:    186276,
		},
		{
			Description: "Part 1",
			File:        "input.txt",
			Solution:    solve,
			Expected:    36376469,
		},
		{
			Description: "Part 2 (sample)",
			File:        "sample.txt",
			Solution:    solvePart2,
			Expected:    193050,
		},
		{
			Description: "Part 2",
			File:        "input.txt",
			Solution:    solvePart2,
			Expected:    284762202,
		},
	})
}
