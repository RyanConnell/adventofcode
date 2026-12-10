package main

import (
	"fmt"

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

type Direction int

const (
	NORTH Direction = iota
	EAST
	SOUTH
	WEST
)

type ConnectivityState int

const (
	UNKNOWN ConnectivityState = iota
	CONNECTS
	BLOCKED
	EDGE
)

var connectivity = map[rune][]ConnectivityState{
	//   []bool{NORTH, EAST, SOUTH, WEST}
	'#': []ConnectivityState{BLOCKED, BLOCKED, BLOCKED, BLOCKED},
	'|': []ConnectivityState{CONNECTS, BLOCKED, CONNECTS, BLOCKED},
	'-': []ConnectivityState{BLOCKED, CONNECTS, BLOCKED, CONNECTS},
	'F': []ConnectivityState{BLOCKED, CONNECTS, CONNECTS, BLOCKED},
	'7': []ConnectivityState{BLOCKED, BLOCKED, CONNECTS, CONNECTS},
	'L': []ConnectivityState{CONNECTS, CONNECTS, BLOCKED, BLOCKED},
	'J': []ConnectivityState{CONNECTS, BLOCKED, BLOCKED, CONNECTS},
	'X': []ConnectivityState{EDGE, EDGE, EDGE, EDGE},
	'.': []ConnectivityState{UNKNOWN, UNKNOWN, UNKNOWN, UNKNOWN},
}

func connects(d Direction, char rune) ConnectivityState {
	return connectivity[char][d]
}

type Piece struct {
	char          rune
	possibilities map[rune]struct{}
}

func NewPiece(c rune) *Piece {
	return &Piece{char: c, possibilities: map[rune]struct{}{
		'|': struct{}{}, '-': struct{}{}, 'F': struct{}{},
		'J': struct{}{}, 'L': struct{}{}, '7': struct{}{},
	}}
}

type Point struct {
	x, y int
}

type Board struct {
	grid [][]*Piece
}

func (b *Board) Solve() {
	// Check every piece to see if we can fill in any details.
	// If we come across pieces we can change then add all adjacent points
	// For the next pass

	// Do an initial scan
	var pointsToCheck []*Point
	for y := range b.grid {
		for x := range b.grid[y] {
			if b.grid[y][x].char != '.' {
				continue
			}
			pointsToCheck = append(pointsToCheck, &Point{x, y})
		}
	}

	maybeAppend := func(points []*Point, x, y int) []*Point {
		if x < 0 || y < 0 || x >= len(b.grid[0]) || y >= len(b.grid) {
			return points
		}
		if b.grid[y][x].char != '.' {
			return points
		}
		return append(points, &Point{x, y})
	}

	for {
		//b.Print()
		//fmt.Println("Points to check:", len(pointsToCheck))
		var newPoints []*Point
		for _, p := range pointsToCheck {
			if b.solvePoint(p) {
				newPoints = maybeAppend(newPoints, p.x-1, p.y)
				newPoints = maybeAppend(newPoints, p.x+1, p.y)
				newPoints = maybeAppend(newPoints, p.x, p.y-1)
				newPoints = maybeAppend(newPoints, p.x, p.y+1)
			}
		}
		//fmt.Println("New points:", len(newPoints))
		if len(newPoints) == 0 {
			break
		}
		pointsToCheck, newPoints = newPoints, nil
	}
}

func (b *Board) solvePoint(p *Point) bool {
	piece := b.grid[p.y][p.x]

	// Can we attach NORTH?
	if tile := b.GetTile(p.x, p.y-1); connects(SOUTH, tile) == BLOCKED {
		delete(piece.possibilities, '|')
		delete(piece.possibilities, 'L')
		delete(piece.possibilities, 'J')
	} else if connects(SOUTH, tile) == CONNECTS {
		delete(piece.possibilities, 'F')
		delete(piece.possibilities, '7')
		delete(piece.possibilities, '-')
	}

	// Can we attach SOUTH?
	if tile := b.GetTile(p.x, p.y+1); connects(NORTH, tile) == BLOCKED {
		delete(piece.possibilities, '|')
		delete(piece.possibilities, 'F')
		delete(piece.possibilities, '7')
	} else if connects(NORTH, tile) == CONNECTS {
		delete(piece.possibilities, 'L')
		delete(piece.possibilities, 'J')
		delete(piece.possibilities, '-')
	}

	// Can we attach EAST?
	if tile := b.GetTile(p.x+1, p.y); connects(WEST, tile) == BLOCKED {
		delete(piece.possibilities, '-')
		delete(piece.possibilities, 'F')
		delete(piece.possibilities, 'L')
	} else if connects(WEST, tile) == CONNECTS {
		delete(piece.possibilities, 'J')
		delete(piece.possibilities, '7')
		delete(piece.possibilities, '|')
	}

	// Can we attach WEST?
	if tile := b.GetTile(p.x-1, p.y); connects(EAST, tile) == BLOCKED {
		delete(piece.possibilities, '-')
		delete(piece.possibilities, 'J')
		delete(piece.possibilities, '7')
	} else if connects(EAST, tile) == CONNECTS {
		delete(piece.possibilities, 'F')
		delete(piece.possibilities, 'L')
		delete(piece.possibilities, '|')
	}

	//fmt.Println(p.x, p.y, "=>", printPossibilities(piece.possibilities))
	if len(piece.possibilities) == 1 {
		for label := range piece.possibilities {
			piece.char = label
			return true
		}
	}
	return false
}

func (b *Board) Print() {
	for y := range b.grid {
		for x := range b.grid[y] {
			fmt.Printf("%s", string(b.grid[y][x].char))
		}
		fmt.Println("")
	}
}

func printPossibilities(ps map[rune]struct{}) string {
	var s string
	for k := range ps {
		s += string(k) + " "
	}
	return s
}

// Count all the pieces
func (b *Board) Count() int {
	baseCost := map[rune]int{
		'|': 2,
		'-': 3,
		'F': 5,
		'7': 7,
		'L': 11,
		'J': 13,
	}
	var totalCost int
	for y := range b.grid {
		for x := range b.grid[y] {
			bc, ok := baseCost[b.grid[y][x].char]
			if !ok {
				continue
			}
			totalCost += bc * (1 + y + (x * 1000))
		}
	}
	return totalCost
}

func (b *Board) GetTile(x, y int) rune {
	if x < 0 || y < 0 || x >= len(b.grid[0]) || y >= len(b.grid) {
		return '#'
	}
	return b.grid[y][x].char
}

func parseBoard(lines []string) *Board {
	board := &Board{
		grid: make([][]*Piece, len(lines)),
	}
	for y, line := range lines {
		board.grid[y] = make([]*Piece, len(line))
		for x, char := range line {
			board.grid[y][x] = NewPiece(char)
		}
	}
	return board
}

func solve(lines []string) (int, error) {
	board := parseBoard(lines)
	board.Solve()
	//board.Print()
	return board.Count(), nil
}

/// Part 2 \\\

func solvePart2(lines []string) (int, error) {
	return 0, nil
}
