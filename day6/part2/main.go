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

	rings := [][]int{}

	lightsWith4Connections := []int{}
	ignoredLights := []int{}
	for light, connectedLights := range adj {
		if len(connectedLights) >= 4 {
			lightsWith4Connections = append(lightsWith4Connections, light)
		}
	}

	rings = append(rings, []int{})
	for light := range adj {
		if slices.Contains(lightsWith4Connections, light) {
			continue
		}
		rings[0] = append(rings[0], light)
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

		rings = append(rings, []int{})
		rings[len(rings)-1] = append(rings[len(rings)-1], newIgnoredLights...)

		ignoredLights = append(ignoredLights, newIgnoredLights...)
		slices.Reverse(invalidLightsIndices)
		for _, invalidLightIndex := range invalidLightsIndices {
			lightsWith4Connections = slices.Delete(lightsWith4Connections, invalidLightIndex, invalidLightIndex+1)
		}
	}

	// 1 and 3 are on the same ring: 4
	// 2 is on ring 7
	// 2026 is on ring 11

	// figure out how much space is between two lights

	lightOneRingLocation := 0
	lightTwoRingLocation := 0
	lightThreeRingLocation := 0
	light2026RingLocation := 0
	_, _, _, _ = lightOneRingLocation, lightTwoRingLocation, lightThreeRingLocation, light2026RingLocation

	for i, ring := range rings {
		for _, id := range ring {
			switch id {
			case 1:
				lightOneRingLocation = i
			case 2:
				lightTwoRingLocation = i
			case 3:
				lightThreeRingLocation = i
			case 2026:
				light2026RingLocation = i
			}
		}
	}

	// fmt.Println(lightThreeRingLocation, lightOneRingLocation)
	// 4 4
	// light 3 and light 1 are on ring 4

	path2026ToRingFour(rings, adj)
	// corners := findCornersOfRingFour(rings, adj)
	// traverseRingFour(corners[0], adj, rings, corners)
}

func traverseRingFour(start int, adj map[int][]int, rings [][]int, corners []int) {
	adjacents := []int{}
	initialRing, _ := getCurrentRing(rings, start)
	for _, l := range adj[start] {
		nextRing, _ := getCurrentRing(rings, l)
		if nextRing == initialRing {
			adjacents = append(adjacents, l)
			break
		}
	}

	nextLight := adjacents[0]
	lastLight := start

	for {
		if slices.Contains(corners, nextLight) {
			fmt.Println(nextLight, "C")
		} else {
			fmt.Println(nextLight)
		}
		if nextLight == start {
			break
		}

		for _, l := range adj[nextLight] {
			nextRing, _ := getCurrentRing(rings, l)
			if nextRing == initialRing && l != lastLight {
				lastLight = nextLight
				nextLight = l
				break
			}
		}
	}
}

func findCornersOfRingFour(rings [][]int, adj map[int][]int) []int {
	ringThree := rings[4]
	corners := []int{}
	for _, l := range ringThree {
		adjacents := adj[l]
		refsToPreviousRing := 0
		for _, adjacent := range adjacents {
			id, _ := getCurrentRing(rings, adjacent)
			if id == 3 {
				refsToPreviousRing++
			}
		}
		if refsToPreviousRing == 2 {
			corners = append(corners, l)
		}
	}
	return corners
}

func getCurrentRing(rings [][]int, light int) (int, []int) {
	for i, ring := range rings {
		for _, otherLight := range ring {
			if light == otherLight {
				return i, ring
			}
		}
	}
	panic("not on a ring")
}

func path2026ToRingFour(rings [][]int, adj map[int][]int) {
	choice := 2026
	currentRingId, _ := getCurrentRing(rings, choice)
	for {
		if currentRingId == 4 {
			panic("found it")
		}
		for _, l := range adj[choice] {
			otherChoiceRingId, _ := getCurrentRing(rings, l)
			if otherChoiceRingId < currentRingId {
				choice = l
				currentRingId, _ = getCurrentRing(rings, choice)
				break
			}
		}
	}
}

// func dfsInRingForCorner(ring []int, adj map[int][]int, visited map[int]bool, choice int) {
// 	adjacents := []int{}
// 	for _, l := range adj[choice] {
// 		if slices.Contains(ring, l) && !visited[l] {
// 			adjacents = append(adjacents, l)
// 		}
// 	}
//
// 	connectionsToSameRing := 0
// }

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
