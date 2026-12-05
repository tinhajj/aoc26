package main

import (
	"fmt"
	"math"
	"os"
	"strings"
)

var debug = false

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

	instructions := 0
	for _, line := range lines {
		if allQuestionMarksOrOneKindOfCharacter(line) {
			instructions += 1
			continue
		}

		pattern := solve("", 0, line)

		instructions += len(pattern)
		if debug {
			fmt.Println(line, ":", pattern, ":", len(pattern))
		}
	}
	fmt.Println(instructions)
}

func solve(pattern string, marker int, barcode string) string {
	for i, r := range barcode {
		if r == '?' {
			patterns := []string{}
			for _, c := range colors {
				selectedBarcode := barcode[:i] + string(c) + barcode[i+1:]
				patterns = append(patterns, solve(pattern, marker, selectedBarcode))
			}

			min := math.MaxInt
			pattern := ""
			for _, p := range patterns {
				if len(p) < min {
					min = len(p)
					pattern = p
				}
			}
			return pattern
		}

		if canPatternMatch(pattern, barcode[:i+1]) {
			continue
		}

		j := marker
		for !canPatternMatch(pattern, barcode[:i+1]) {
			pattern += string(barcode[j])
			j++
		}
		marker = j
	}
	return pattern
}

func canPatternMatch(pattern string, test string) bool {
	if pattern == "" {
		return false
	}

	repeatedPattern := pattern
	i := 1
	for len(repeatedPattern) < len(test) {
		repeatedPattern = strings.Repeat(pattern, i)
		i++
	}

	for i := range test {
		if repeatedPattern[i] != test[i] {
			return false
		}
	}
	return true
}

func allQuestionMarksOrOneKindOfCharacter(barcode string) bool {
	characters := map[rune]int{}

	for _, r := range barcode {
		if r == '?' {
			continue
		}
		characters[r]++
	}

	if len(characters) <= 1 {
		return true
	}
	return false
}
