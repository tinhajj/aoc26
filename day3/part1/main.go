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

	trees := map[point]bool{}
	corner := point{}

	for i, line := range lines {
		x = 0
		for _, rune := range line {
			if rune == '#' {
				trees[point{x, y}] = true
			}
			x++
		}

		// record corner / last point
		if i == len(lines)-1 {
			corner = point{x - 1, y}
		}

		y++
		x = 0
	}

	found := 0
	for squareSize := 1; squareSize <= corner.y && squareSize <= corner.x; squareSize++ {
		start := point{0, 0}

		for y := 0; y < corner.y; y++ {
			for x := 0; x < corner.x; x++ {
				start = point{x, y}
				if start.x+squareSize <= corner.x && start.y+squareSize <= corner.y {
					corners := []point{
						start,
						point{start.x + squareSize, start.y},
						point{start.x + squareSize, start.y + squareSize},
						point{start.x, start.y + squareSize},
					}

					matches := 0
					for _, corner := range corners {
						if trees[corner] {
							matches++
						}
					}

					if matches == 4 {
						found++
					}
				}
			}
		}

	}
	fmt.Println(found)
}
