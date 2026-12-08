package main

import (
	"testing"

	"github.com/RyanConnell/adventofcode/pkg/tester"
)

func TestDay08(t *testing.T) {
	tester.TimeAndCheck(8, []tester.TestCase[string]{
		{
			Description: "Part 1 (sample)",
			File:        "sample.txt",
			Solution:    solve,
			Expected:    "dceacbed",
		},
		{
			Description: "Part 1",
			File:        "input.txt",
			Solution:    solve,
			Expected:    "fqphvmkbmfbhvmfq",
		},
	})
}
