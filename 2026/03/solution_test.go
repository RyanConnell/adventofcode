package main

import (
	"testing"

	"github.com/RyanConnell/adventofcode/pkg/tester"
)

func TestDay03(t *testing.T) {
	tester.TimeAndCheck(3, []tester.TestCase[int]{
		{
			Description: "Part 1 (sample)",
			File:        "sample1.txt",
			Solution:    solve,
			Expected:    1,
		},
		{
			Description: "Part 1 (sample2)",
			File:        "sample2.txt",
			Solution:    solve,
			Expected:    2,
		},
		{
			Description: "Part 1 (sample3)",
			File:        "sample3.txt",
			Solution:    solve,
			Expected:    5,
		},
		{
			Description: "Part 1 (sample4)",
			File:        "sample4.txt",
			Solution:    solve,
			Expected:    30,
		},
		{
			Description: "Part 1",
			File:        "input.txt",
			Solution:    solve,
			Expected:    394,
		},
		{
			Description: "Part 2 (sample)",
			File:        "sample1.txt",
			Solution:    solvePart2,
			Expected:    5,
		},
		{
			Description: "Part 2 (sample2)",
			File:        "sample2.txt",
			Solution:    solvePart2,
			Expected:    2,
		},
		{
			Description: "Part 2 (sample3)",
			File:        "sample3.txt",
			Solution:    solvePart2,
			Expected:    6,
		},
		{
			Description: "Part 2 (sample5)",
			File:        "sample5.txt",
			Solution:    solvePart2,
			Expected:    1,
		},
		{
			Description: "Part 2 (sample6)",
			File:        "sample6.txt",
			Solution:    solvePart2,
			Expected:    1,
		},
		{
			Description: "Part 2 (sample7)",
			File:        "sample7.txt",
			Solution:    solvePart2,
			Expected:    6,
		},
		{
			Description: "Part 2 (sample8)",
			File:        "sample8.txt",
			Solution:    solvePart2,
			Expected:    196,
		},
		{
			Description: "Part 2",
			File:        "input.txt",
			Solution:    solvePart2,
			Expected:    1968,
		},
	})
}
