package main

import (
	"testing"

	"github.com/RyanConnell/adventofcode/2025/pkg/tester"
)

func TestDay00(t *testing.T) {
	tester.TimeAndCheck(0, []tester.TestCase[int]{
		{
			Description: "Part 1 (sample)",
			File:        "sample.txt",
			Solution:    solve,
			Expected:    0,
		},
	})
}
