package main

import (
	"fmt"
	"sort"

	"github.com/RyanConnell/adventofcode/pkg/parser"
)

func main() {
	lines := parser.MustReadFile("input/sample3.txt")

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

func solve(lines []string) (int, error) {
	var count int
	for y, line := range lines {
		// Find all treees on line
		var trees []int
		for x, char := range line {
			if char == '#' {
				trees = append(trees, x)
			}
		}
		if len(trees) <= 1 {
			continue
		}

		// For each square, check
		for i, x1 := range trees {
			for _, x2 := range trees[i+1:] {
				distance := x2 - x1
				if y+distance >= len(lines) {
					continue
				}
				if lines[y+distance][x1] == '#' && lines[y+distance][x2] == '#' {
					count++
				}
			}
		}

	}
	return count, nil
}

/// Part 2 \\\

type Point struct {
	X, Y int
}

func checkSquare(p1, p2 Point, lines []string) ([]Point, bool) {
	dx, dy := p2.X-p1.X, p2.Y-p1.Y

	p3 := Point{p1.X - dy, p1.Y + dx}
	p4 := Point{p2.X - dy, p2.Y + dx}

	// Don't check things above as we've already seen them.
	if p2.Y < p1.Y || p3.Y < p1.Y || p4.Y < p1.Y {
		return nil, false
	}

	if p3.Y < 0 || p3.X < 0 || p3.Y >= len(lines) || p3.X >= len(lines[0]) {
		return nil, false
	}
	if lines[p3.Y][p3.X] != '#' {
		return nil, false
	}
	if p4.Y < 0 || p4.X < 0 || p4.Y >= len(lines) || p4.X >= len(lines[0]) {
		return nil, false
	}
	if lines[p4.Y][p4.X] != '#' {
		return nil, false
	}
	return []Point{p1, p2, p3, p4}, true
}

func printSquare(maxX, maxY int, points ...Point) {
	square := make([][]rune, maxY)
	for y := range square {
		square[y] = make([]rune, maxX)
		for x := range square[y] {
			square[y][x] = '.'
		}
	}
	for _, p := range points {
		square[p.Y][p.X] = '#'
	}
	for _, line := range square {
		for _, char := range line {
			fmt.Printf("%c", char)
		}
		fmt.Println()
	}
}

func solvePart2(lines []string) (int, error) {
	var points []Point
	for y, line := range lines {
		for x, char := range line {
			if char == '#' {
				points = append(points, Point{x, y})
			}
		}
	}

	var count int
	seen := make(map[string]struct{})
	for i, p1 := range points {
		for _, p2 := range points[i+1:] {
			ps, ok := checkSquare(p1, p2, lines)
			if !ok {
				continue
			}
			sort.Slice(ps, func(i, j int) bool {
				if ps[i].X < ps[j].X {
					return true
				}
				return ps[i].Y < ps[j].Y
			})
			key := fmt.Sprintf("%d,%d;%d,%d;%d,%d;%d,%d",
				ps[0].X, ps[0].Y, ps[1].X, ps[1].Y,
				ps[2].X, ps[2].Y, ps[3].X, ps[3].Y,
			)
			if _, ok := seen[key]; !ok {
				count++
				seen[key] = struct{}{}
				//printSquare(len(lines[0]), len(lines), ps...)
			}
		}
	}
	return count, nil
}
