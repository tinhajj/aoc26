package main

import (
	"fmt"
	"os"
	"strings"
)

var PatternLength = 0

func main() {
	b, err := os.ReadFile("day_2_input.txt")
	if err != nil {
		panic(err)
	}

	input := string(b)
	lines := strings.Split(input, "\n")
	lines = lines[0 : len(lines)-1]

	translation := map[rune]int{
		'r': 0,
		'o': 1,
		'y': 2,
		'g': 3,
		'b': 4,
		'v': 5,
	}
	translationInvert := map[int]rune{
		0: 'r',
		1: 'o',
		2: 'y',
		3: 'g',
		4: 'b',
		5: 'v',
	}
	_ = translationInvert

	PatternLength = len(translation)

	traveled := 0
	current := 0

	commands := map[int]int{}
	commandTotal := 0

	for _, r := range lines[0] {
		i := translation[r]
		commands[i]++
		commandTotal++
	}

	current = 0
	for commandTotal > 0 {
		potentialNext := current
		for commands[potentialNext] <= 0 {
			potentialNext--
			if potentialNext < 0 {
				potentialNext = PatternLength - 1
			}
		}

		next := potentialNext

		traveled += calculate(current, next)
		commands[next]--
		commandTotal--
		current = next
	}

	fmt.Println(traveled)
}

func calculate(current, next int) int {
	if current < next {
		return next - current
	} else if current == next {
		return PatternLength
	} else if current > next {
		return (PatternLength - current) + (next)
	}
	return 0
}
