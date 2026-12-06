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

type Light struct {
	id          string
	connections map[*Light]struct{}
}

func (l *Light) connect(to ...*Light) {
	for _, c := range to {
		l.connections[c] = struct{}{}
		c.connections[l] = struct{}{}
	}
}

func (l *Light) prune() {
	for c := range l.connections {
		delete(c.connections, l)
	}
}

func solve(lines []string) (int, error) {
	lights := make(map[string]*Light)
	for _, line := range lines {
		connectionInfo := strings.Split(line, "-")
		lightID := connectionInfo[0]
		connectionIDs := strings.Split(connectionInfo[1], ",")
		if _, ok := lights[lightID]; !ok {
			lights[lightID] = &Light{id: lightID, connections: make(map[*Light]struct{})}
		}
		for _, cID := range connectionIDs {
			if _, ok := lights[cID]; !ok {
				lights[cID] = &Light{id: cID, connections: make(map[*Light]struct{})}
			}
			lights[lightID].connect(lights[cID])
		}
	}

	str := pruneSolve(lights)
	return strconv.Atoi(str)
}

func pruneSolve(lights map[string]*Light) string {
	var i int
	for {
		var toPrune []*Light
		for _, light := range lights {
			if len(light.connections) == 0 {
				return light.id
			}
			if len(light.connections) != 4 {
				toPrune = append(toPrune, light)
			}
		}
		for _, light := range toPrune {
			light.prune()
			delete(lights, light.id)
		}
		i++
	}
}

func solvePart2(lines []string) (int, error) {
	return 0, nil
}
