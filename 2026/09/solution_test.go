package main

import (
	"testing"

	"github.com/RyanConnell/adventofcode/pkg/tester"
)

func TestDay09(t *testing.T) {
	tester.TimeAndCheck(9, []tester.TestCase[int]{
		{
			Description: "Part 1 (sample)",
			File:        "sample.txt",
			Solution:    solve,
			Expected:    290521,
		},
		{
			Description: "Part 1 (sample2)",
			File:        "sample2.txt",
			Solution:    solve,
			Expected:    50104,
		},
		{
			Description: "Part 1 (sample3)",
			File:        "sample3.txt",
			Solution:    solve,
			Expected:    1853455,
		},
		{
			Description: "Part 1",
			File:        "input.txt",
			Solution:    solve,
			Expected:    7984704548,
		},
	})
}
