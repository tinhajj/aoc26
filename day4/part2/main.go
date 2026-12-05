package main

import (
	"fmt"
	"os"
	"strings"
)

var debug = true

var colors = []rune{
	'r',
	'o',
	'y',
	'g',
	'b',
	'v',
}

func main() {
	b, err := os.ReadFile("day_4_input.txt")
	if err != nil {
		panic(err)
	}

	input := string(b)
	lines := strings.Split(input, "\n")
	lines = lines[0 : len(lines)-1]

	barcode := strings.Join(lines, "")

	patternLength := solve(barcode)

	fmt.Println(patternLength)
}

func solve(barcode string) int {
	patternLength := 1

	found := false
	for !found {
		spots := map[int]string{}
		found = true
		for i, r := range barcode {
			if r == '?' {
				continue
			}
			location := i % patternLength
			char, ok := spots[location]
			if !ok {
				spots[location] = string(r)
				continue
			}
			if char != string(r) {
				// invalid patternLength
				patternLength += 1
				found = false
				break
			}
		}
	}
	return patternLength
}
