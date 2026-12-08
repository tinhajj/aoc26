package main

import (
	"os"
	"strconv"
	"strings"
)

type connection struct {
	from int
	to   int
}

func main() {
	b, err := os.ReadFile("day_6_sample_input.txt")
	if err != nil {
		panic(err)
	}

	input := string(b)
	lines := strings.Split(input, "\n")
	lines = lines[0 : len(lines)-1]

	connections := parse(lines)
	adj := map[int][]int{}
	for _, connection := range connections {
		add(adj, connection)
	}
}

func add(adj map[int][]int, c connection) {
	from := c.from
	to := c.to

	fromAdjacents, ok := adj[from]
	if !ok {
		fromAdjacents = []int{}
	}
	toAdjacents, ok := adj[to]
	if !ok {
		toAdjacents = []int{}
	}
}

func parse(lines []string) []connection {
	connections := []connection{}
	for _, line := range lines {
		parts := strings.Split(line, "-")
		initialPart := parts[0]
		othersPart := strings.Split(parts[1], ",")

		initial, err := strconv.Atoi(initialPart)
		if err != nil {
			panic(err)
		}

		for _, otherPart := range othersPart {
			other, err := strconv.Atoi(otherPart)
			if err != nil {
				panic(err)
			}
			connections = append(connections, connection{
				from: initial,
				to:   other,
			})
		}
	}
}
