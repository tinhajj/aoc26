package main

import (
	"fmt"
	"os"
	"strings"
)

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
	patternLength := len(translation)

	traveled := 0
	current := 0

	program := []int{}
	for _, r := range lines[0] {
		i := translation[r]
		program = append(program, i)
	}

	for _, next := range program {
		if current < next {
			traveled += next - current
		} else if current == next {
			traveled += patternLength
		} else if current > next {
			traveled += (patternLength - current) + (next)
		}
		current = next
	}
	fmt.Println(traveled)
}
