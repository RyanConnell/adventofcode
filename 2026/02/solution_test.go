package main

import (
	"testing"

	"github.com/RyanConnell/adventofcode/pkg/tester"
)

func TestDay02(t *testing.T) {
	tester.TimeAndCheck(2, []tester.TestCase[int]{
		{
			Description: "Part 1 (sample1)",
			File:        "sample.txt",
			Solution:    solve,
			Expected:    11,
		},
		{
			Description: "Part 1 (sample2)",
			File:        "sample2.txt",
			Solution:    solve,
			Expected:    30,
		},
		{
			Description: "Part 1 (sample3)",
			File:        "sample3.txt",
			Solution:    solve,
			Expected:    35,
		},
		{
			Description: "Part 1",
			File:        "input.txt",
			Solution:    solve,
			Expected:    3937,
		},
		{
			Description: "Part 2 (sample4)",
			File:        "sample4.txt",
			Solution:    solvePart2,
			Expected:    33,
		},
		{
			Description: "Part 2 (sample5)",
			File:        "sample5.txt",
			Solution:    solvePart2,
			Expected:    55,
		},
		{
			Description: "Part 2 (sample6)",
			File:        "sample6.txt",
			Solution:    solvePart2,
			Expected:    103,
		},
		{
			Description: "Part 2",
			File:        "input.txt",
			Solution:    solvePart2,
			Expected:    6397,
		},
	})
}
