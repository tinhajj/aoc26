package main

import (
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

type connection struct {
	from int
	to   int
}

func main() {
	b, err := os.ReadFile("day_6_input.txt")
	if err != nil {
		panic(err)
	}

	input := string(b)
	lines := strings.Split(input, "\n")
	lines = lines[0 : len(lines)-1]

	connections := parse(lines)
	adj := map[int][]int{}
	for _, connection := range connections {
		adjAdd(adj, connection)
	}

	lightsWith4Connections := []int{}
	ignoredLights := []int{}
	for light, connectedLights := range adj {
		if len(connectedLights) >= 4 {
			lightsWith4Connections = append(lightsWith4Connections, light)
		}
	}
	for {
		if len(lightsWith4Connections) <= 1 {
			break
		}
		invalidLightsIndices := []int{}
		newIgnoredLights := []int{}
		for i, light := range lightsWith4Connections {
			if !isConnectedToLightsWith4ConnectionsNotIncludingIgnoredLights(adj, ignoredLights, light) {
				newIgnoredLights = append(newIgnoredLights, light)
				invalidLightsIndices = append(invalidLightsIndices, i)
			}
		}

		ignoredLights = append(ignoredLights, newIgnoredLights...)
		slices.Reverse(invalidLightsIndices)
		for _, invalidLightIndex := range invalidLightsIndices {
			lightsWith4Connections = slices.Delete(lightsWith4Connections, invalidLightIndex, invalidLightIndex+1)
		}
	}

	fmt.Println(lightsWith4Connections[0])
}

func isConnectedToLightsWith4ConnectionsNotIncludingIgnoredLights(adj map[int][]int, ignoredLights []int, light int) bool {
	otherLights := adj[light]
	for _, otherLight := range otherLights {
		if len(adj[otherLight]) < 4 || containsIgnoredLight(ignoredLights, otherLights) {
			return false
		}
	}
	return true
}

func containsIgnoredLight(ignored []int, lights []int) bool {
	for _, l := range lights {
		if slices.Contains(ignored, l) {
			return true
		}
	}
	return false
}

func adjAdd(adj map[int][]int, c connection) {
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

	adj[from] = sliceAdd(fromAdjacents, to)
	adj[to] = sliceAdd(toAdjacents, from)
}

func sliceAdd(s []int, v int) []int {
	for _, other := range s {
		if other == v {
			return s
		}
	}
	return append(s, v)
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
	return connections
}
