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
	Exact Method = iota
	Translate
	Middle
)

type Instruction struct {
	label        string
	method       Method
	location     *Point // Nil if Translate/Middle
	translation  *Point // Nil if Exact/Middle
	dependencies []string
}

func (i *Instruction) Solve(instructions map[string]*Instruction) {
	//fmt.Printf("Solve %q (deps=%v)\n", i.label, i.dependencies)
	if i.method == Exact {
		return // Already solved
	}
	for _, key := range i.dependencies {
		dependency := instructions[key]
		dependency.Solve(instructions)
	}

	switch i.method {
	case Translate:
		start := instructions[i.dependencies[0]].location
		i.location = &Point{
			x: start.x + i.translation.x,
			y: start.y + i.translation.y,
		}
		i.method = Exact

	case Middle:
		start := instructions[i.dependencies[0]].location
		end := instructions[i.dependencies[1]].location
		midpoint := start.Midpoint(end)
		i.location = &Point{
			midpoint.x,
			midpoint.y,
		}
		i.method = Exact
	}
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
				label:    parts[0],
				method:   Exact,
				location: &Point{x, y},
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
				label:        parts[0],
				method:       Translate,
				translation:  &Point{x, y},
				dependencies: []string{parts[4]},
			}

		case 6: // Middle:   KEY is between KEY2 and KEY3
			instructions[i] = &Instruction{
				label:        parts[0],
				method:       Middle,
				dependencies: []string{parts[3], parts[5]},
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

	shovel.Solve(instructionMap)
	return fmt.Sprintf("%d,%d", shovel.location.x, shovel.location.y), nil
}

/// Part 2 \\\

func solvePart2(lines []string) (string, error) {
	return "", nil
}
