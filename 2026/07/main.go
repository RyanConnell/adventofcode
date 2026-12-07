package main

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/RyanConnell/adventofcode/pkg/parser"
)

func main() {
	lines := parser.MustReadFile("input/input.txt")

	solutionPart1, err := solve(lines)
	if err != nil {
		fmt.Printf("Error: %v", err)
		return
	}
	fmt.Printf("Part 1 Result: %s\n", solutionPart1)

	solutionPart2, err := solvePart2(lines)
	if err != nil {
		fmt.Printf("Error: %v", err)
		return
	}
	fmt.Printf("Part 2 Result: %s\n", solutionPart2)
}

/// Part 1 \\\

type Method int

const (
	Exact     Method = iota
	Translate        // Opposite is another Translate
	Middle
	Mirror
)

type Instruction struct {
	label      string
	location   *Point // Nil if Translate/Middle
	operations []*Operation
}

type Operation struct {
	method       Method
	point        *Point
	dependencies []string
}

func (i *Instruction) Solve(instructions map[string]*Instruction, seen map[string]struct{}) {
	if i == nil {
		fmt.Println("what the fuck happened?")
	}
	if _, ok := seen[i.label]; ok {
		return
	}
	seen[i.label] = struct{}{}
	for _, op := range i.operations {
		i.EvaluateOperation(op, instructions, seen)
	}
}

func (i *Instruction) EvaluateOperation(op *Operation, instructions map[string]*Instruction, seen map[string]struct{}) {
	//fmt.Printf("Solve %q (op=%v)\n", i.label, op)
	for _, key := range op.dependencies {
		dependency := instructions[key]
		dependency.Solve(instructions, seen)
	}

	if i.location != nil {
		return
	}

	switch op.method {
	case Exact: // Does nothing

	case Translate:
		if instructions[op.dependencies[0]].location == nil {
			fmt.Printf("\tFailed to compute TRANSLATE %v for %s\n", op, i.label)
			return
		}
		start := instructions[op.dependencies[0]].location
		op.point = &Point{
			x: start.x + op.point.x,
			y: start.y + op.point.y,
		}
		op.method = Exact

	case Middle:
		if instructions[op.dependencies[0]].location == nil || instructions[op.dependencies[1]].location == nil {
			fmt.Printf("\tFailed to compute MIDDLE %v for %s\n", op, i.label)
			return
		}
		start := instructions[op.dependencies[0]].location
		end := instructions[op.dependencies[1]].location
		midpoint := start.Midpoint(end)
		op.point = &Point{
			midpoint.x,
			midpoint.y,
		}
		op.method = Exact

	case Mirror:
		if instructions[op.dependencies[0]].location == nil || instructions[op.dependencies[1]].location == nil {
			fmt.Printf("\tFailed to compute MIRROR %v for %s\n", op, i.label)
			return
		}
		midpoint := instructions[op.dependencies[0]].location
		start := instructions[op.dependencies[1]].location
		//fmt.Println("MIRROR:", start.x, start.y, midpoint.x, midpoint.y)
		op.point = &Point{
			midpoint.x + (midpoint.x - start.x),
			midpoint.y + (midpoint.y - start.y),
		}
		op.method = Exact
	}

	i.location = op.point
}

type Point struct {
	x, y int
}

func (p *Point) Midpoint(p2 *Point) *Point {
	dx := (p2.x - p.x) / 2
	dy := (p2.y - p.y) / 2
	return &Point{p.x + dx, p.y + dy}
}

func parseInstructions(lines []string) ([]*Instruction, error) {
	instructions := make([]*Instruction, len(lines))
	for i, line := range lines {
		parts := strings.Split(line, " ")
		switch len(parts) {
		case 4: // Exact:    KEY is at X,Y
			coords := strings.Split(parts[3], ",")
			x, err := strconv.Atoi(coords[0])
			if err != nil {
				return nil, err
			}
			y, err := strconv.Atoi(coords[1])
			if err != nil {
				return nil, err
			}
			instructions[i] = &Instruction{
				label: parts[0],
				operations: []*Operation{
					&Operation{
						method: Exact,
						point:  &Point{x, y},
					},
				},
			}

		case 5: // Translate: KEY is +X,-Y from KEY2
			coords := strings.Split(parts[2], ",")
			x, err := strconv.Atoi(coords[0])
			if err != nil {
				return nil, err
			}
			y, err := strconv.Atoi(coords[1])
			if err != nil {
				return nil, err
			}
			instructions[i] = &Instruction{
				label: parts[0],
				operations: []*Operation{
					&Operation{
						method:       Translate,
						point:        &Point{x, y},
						dependencies: []string{parts[4]},
					},
				},
			}

		case 6: // Middle:   KEY is between KEY2 and KEY3
			instructions[i] = &Instruction{
				label: parts[0],
				operations: []*Operation{
					&Operation{
						method:       Middle,
						dependencies: []string{parts[3], parts[5]},
					},
				},
			}

		default:
			return nil, fmt.Errorf("unknown instruction: %q", line)
		}
	}
	return instructions, nil
}

func solve(lines []string) (string, error) {
	instructions, err := parseInstructions(lines)
	if err != nil {
		return "", err
	}

	instructionMap := make(map[string]*Instruction)
	var shovel *Instruction
	for _, instruction := range instructions {
		instructionMap[instruction.label] = instruction
		if instruction.label == "SHOVEL" {
			shovel = instruction
		}
	}

	shovel.Solve(instructionMap, map[string]struct{}{})
	return fmt.Sprintf("%d,%d", shovel.location.x, shovel.location.y), nil
}

/// Part 2 \\\

func solvePart2(lines []string) (string, error) {
	instructions, err := parseInstructions(lines)
	if err != nil {
		return "", err
	}

	instructionMap := make(map[string]*Instruction)
	for _, in := range instructions {
		if _, ok := instructionMap[in.label]; ok {
			instructionMap[in.label].operations = append(
				instructionMap[in.label].operations, in.operations...)
			continue
		}
		instructionMap[in.label] = in
	}

	for _, instruction := range instructions {
		for _, op := range instruction.operations {
			// Ensure we have an Instruction for each dependency key
			for _, dep := range op.dependencies {
				if _, ok := instructionMap[dep]; !ok {
					instructionMap[dep] = &Instruction{label: dep}
				}
			}

			if op.method == Middle {
				// We're making a 'mirror' equation so that:
				//     - ABC is between X and Y  (X,ABC,Y)
				// becomes
				//     - X mirrored through ABC is Y
				//     - Y mirrored through ABC is X
				instructionMap[op.dependencies[0]].operations = append(
					instructionMap[op.dependencies[0]].operations,
					&Operation{
						method:       Mirror,
						dependencies: []string{instruction.label, op.dependencies[1]},
					},
				)
				instructionMap[op.dependencies[1]].operations = append(
					instructionMap[op.dependencies[1]].operations,
					&Operation{
						method:       Mirror,
						dependencies: []string{instruction.label, op.dependencies[0]},
					},
				)
			} else if op.method == Translate {
				// ABC is +x,+y from XYZ can be flipped to XYZ is -x,-y from ABC
				instructionMap[op.dependencies[0]].operations = append(
					instructionMap[op.dependencies[0]].operations,
					&Operation{
						method:       Translate,
						point:        &Point{-op.point.x, -op.point.y},
						dependencies: []string{instruction.label},
					},
				)
			}

		}
	}

	x := instructionMap["X"]
	for i := range 100 {
		unknownInstructions, unknownOperations := countUnknowns(instructionMap)
		fmt.Printf("Iteration %d, Remaining: instructions=%d, operations=%d\n",
			i+1, unknownInstructions, unknownOperations)
		x.Solve(instructionMap, map[string]struct{}{})
		if x.location != nil {
			break
		}

	}
	return fmt.Sprintf("%d,%d", x.location.x, x.location.y), nil
}

func countUnknowns(instructions map[string]*Instruction) (int, int) {
	var unknownInstructions, unknownOperations int
	for _, instruction := range instructions {
		if instruction.location == nil {
			unknownInstructions++
		} else {
			fmt.Printf("[Result]: %s => %d,%d\n", instruction.label, instruction.location.x, instruction.location.y)
		}
		for _, op := range instruction.operations {
			if op.method != Exact {
				unknownOperations++
			}
		}
	}
	return unknownInstructions, unknownOperations
}
