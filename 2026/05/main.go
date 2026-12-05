package main

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/RyanConnell/adventofcode/pkg/parser"
)

func main() {
	lines := parser.MustReadFile("input/sample.txt")

	solutionPart1, err := solve(lines)
	if err != nil {
		fmt.Printf("Error: %v", err)
		return
	}
	fmt.Printf("Part 1 Result: %d\n", solutionPart1)

	solutionPart2, err := solvePart2(lines)
	if err != nil {
		fmt.Printf("Error: %v", err)
		return
	}
	fmt.Printf("Part 2 Result: %d\n", solutionPart2)
}

/// Part 1 \\\

type Method int

const (
	Append Method = iota
	Multiply
	Divide
	Replace
	Octal
	Remove
)

type Operation struct {
	a      int // Only set for Append, Multiply, Divide, Replace
	b      int // Only set for Replace
	method Method
}

func (op *Operation) Result(last int) (int, error) {
	switch op.method {
	case Append:
		if last == 0 {
			return op.a, nil
		}
		return strconv.Atoi(fmt.Sprintf("%d%d", last, op.a))

	case Multiply:
		if last == 0 {
			return 0, nil
		}
		return last * op.a, nil

	case Divide:
		if last == 0 {
			return 0, nil
		}
		return last / op.a, nil

	case Replace:
		strVal := strconv.Itoa(last)
		strVal = strings.ReplaceAll(strVal, strconv.Itoa(op.a), strconv.Itoa(op.b))
		return strconv.Atoi(strVal)

	case Octal:
		return strconv.Atoi(strconv.FormatInt(int64(last), 8))

	case Remove:
		if last < 10 {
			return 0, nil
		}
		strVal := strconv.Itoa(last)
		return strconv.Atoi(strVal[:len(strVal)-1])
	}
	return 0, fmt.Errorf("unknown operation")
}

func parseOperations(line string) ([]Operation, error) {
	var ops []Operation
	for _, opStr := range strings.Split(line, " ") {
		opStr = opStr[1 : len(opStr)-1]
		var op Operation
		switch {
		case opStr[0] == '*':
			v, err := strconv.Atoi(opStr[1:])
			if err != nil {
				return nil, err
			}
			op = Operation{method: Multiply, a: v}
		case opStr[0] == '/':
			v, err := strconv.Atoi(opStr[1:])
			if err != nil {
				return nil, err
			}
			op = Operation{method: Divide, a: v}
		case opStr == "oct":
			op = Operation{method: Octal}
		case opStr == "bksp":
			op = Operation{method: Remove}
		default:
			vs := strings.Split(opStr, "->")
			if len(vs) == 2 {
				v1, err := strconv.Atoi(vs[0])
				if err != nil {
					return nil, err
				}
				v2, err := strconv.Atoi(vs[1])
				if err != nil {
					return nil, err
				}
				op = Operation{method: Replace, a: v1, b: v2}
			} else {
				v, err := strconv.Atoi(opStr)
				if err != nil {
					return nil, err
				}
				op = Operation{method: Append, a: v}
			}
		}
		ops = append(ops, op)
	}
	return ops, nil
}

func solve(lines []string) (int, error) {
	ops, err := parseOperations(lines[0])
	if err != nil {
		return 0, err
	}

	possible := map[int]struct{}{0: struct{}{}}
	if err := process(ops, 0, 3, possible); err != nil {
		return 0, err
	}

	var sum int
	for i := range possible {
		sum += i
	}

	return sum, nil
}

func process(operations []Operation, last, remainingSteps int, visited map[int]struct{}) error {
	visited[last] = struct{}{}
	if remainingSteps == 0 {
		return nil
	}
	for _, op := range operations {
		next, err := op.Result(last)
		if err != nil {
			return err
		}
		if err := process(operations, next, remainingSteps-1, visited); err != nil {
			return err
		}
	}
	return nil
}

/// Part 2 \\\

func solvePart2(lines []string) (int, error) {
	ops, err := parseOperations(lines[0])
	if err != nil {
		return 0, err
	}

	possible := map[int]struct{}{}
	if err := processPart2(ops, 0, possible); err != nil {
		return 0, err
	}

	var sum int
	for i := range possible {
		sum += i
	}

	return sum, nil
}

func processPart2(operations []Operation, last int, visited map[int]struct{}) error {
	if _, ok := visited[last]; ok || last >= 10000 {
		return nil
	}
	visited[last] = struct{}{}
	for _, op := range operations {
		next, err := op.Result(last)
		if err != nil {
			return err
		}
		if err := processPart2(operations, next, visited); err != nil {
			return err
		}
	}
	return nil
}
