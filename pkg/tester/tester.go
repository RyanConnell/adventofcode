package tester

import (
	"fmt"
	"time"

	"github.com/RyanConnell/adventofcode/pkg/parser"
)

type SolutionFunc[V comparable] func(lines []string) (V, error)

func (s SolutionFunc[V]) Run(lines []string, expected V) string {
	start := time.Now()
	result, err := s(lines)
	duration := time.Now().Sub(start)
	if err != nil {
		return fmt.Sprintf("unexpected failure: %v", err)
	}
	if result != expected {
		return fmt.Sprintf("incorrect result; want %v got %v", expected, result)
	}
	return fmt.Sprintf("took %s", duration)
}

type TestCase[V comparable] struct {
	Description    string
	File           string
	Solution       SolutionFunc[V]
	ExtraSolutions []SolutionFunc[V]
	Expected       V
}

func (tc *TestCase[V]) Solutions() []SolutionFunc[V] {
	return append([]SolutionFunc[V]{tc.Solution}, tc.ExtraSolutions...)
}

func TimeAndCheck[V comparable](day int, cases []TestCase[V]) {
	fmt.Println("|=========================================================|")
	for _, tc := range cases {
		lines, ok := parser.ReadFile(fmt.Sprintf("input/%s", tc.File))
		if !ok && tc.File == "input.txt" {
			fmt.Printf("| Day %02d | %-20s| %-24s |\n", day, tc.Description, "skipped: FileNotFound")
			continue
		}

		fmt.Printf("| Day %02d | %-20s|", day, tc.Description)
		for i, solution := range tc.Solutions() {
			message := solution.Run(lines, tc.Expected)
			if i != 0 {
				fmt.Printf("|")
			}
			fmt.Printf(" %-24s", message)
		}
		fmt.Printf("|\n")
	}
	fmt.Println("|=========================================================|")
}
