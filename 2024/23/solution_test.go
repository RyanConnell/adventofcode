package main

import (
	"testing"

	"github.com/RyanConnell/adventofcode/pkg/tester"
)

func TestDay23(t *testing.T) {
	tester.TimeAndCheck(23, []tester.TestCase[int]{
		{
			Description: "Part 1 (sample)",
			File:        "sample.txt",
			Solution:    solve,
			Expected:    7,
		},
	})
}
