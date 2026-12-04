package main

import (
	"fmt"
	"os"
	"strings"
)

type point struct {
	x int
	y int
}

var debug = false

func main() {
	b, err := os.ReadFile("day_3_input.txt")
	if err != nil {
		panic(err)
	}

	input := string(b)
	lines := strings.Split(input, "\n")
	lines = lines[0 : len(lines)-1]

	x := 0
	y := 0

	trees := []point{}
	treesMap := map[point]bool{}

	for _, line := range lines {
		x = 0
		for _, rune := range line {
			if rune == '#' {
				trees = append(trees, point{x, y})
				treesMap[point{x, y}] = true
			}
			x++
		}

		y++
		x = 0
	}

	result := 0

	for i, currentTree := range trees {
		followingTrees := trees[i+1:]
		treesToTheLeftAndBelow := []point{}
		for _, followingTree := range followingTrees {
			if followingTree.x <= currentTree.x && followingTree.y > currentTree.y {
				treesToTheLeftAndBelow = append(treesToTheLeftAndBelow, followingTree)
			}
		}

		for _, treeToTheLeftAndBelow := range treesToTheLeftAndBelow {
			yDistance := treeToTheLeftAndBelow.y - currentTree.y
			xDistance := currentTree.x - treeToTheLeftAndBelow.x

			var potentialCorner1, potentialCorner2 point

			if xDistance == 0 {
				potentialCorner1 = point{treeToTheLeftAndBelow.x + yDistance, treeToTheLeftAndBelow.y}
				potentialCorner2 = point{currentTree.x + yDistance, currentTree.y}
			} else {
				potentialCorner1 = point{treeToTheLeftAndBelow.x + yDistance, treeToTheLeftAndBelow.y + xDistance}
				potentialCorner2 = point{potentialCorner1.x + xDistance, potentialCorner1.y - yDistance}
			}

			if isValidSquare(treesMap, currentTree, treeToTheLeftAndBelow, potentialCorner1, potentialCorner2) {
				result++
			}

			if debug {
				fmt.Println("for current tree", currentTree, "the corners are", currentTree, treeToTheLeftAndBelow, potentialCorner1, potentialCorner2)
			}
		}
	}

	fmt.Println(len(trees), "trees")
	fmt.Println(result, "square trees")
}

func isValidSquare(trees map[point]bool, p1, p2, p3, p4 point) bool {
	if trees[p1] && trees[p2] && trees[p3] && trees[p4] {
		return true
	}
	return false
}
