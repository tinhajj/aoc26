package main

import (
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
)

var DEBUG = true
var HINTS = []*LocationHint{}

type Point struct {
	X int
	Y int
}

var UnknownPoint Point = Point{X: -1e9, Y: -1e9}

type LocationHint struct {
	ID    string
	Point Point
	Kind  HintKind

	Between  [2]string
	Relative RelativeTo
}

type RelativeTo struct {
	Delta Point
	To    string
}

type HintKind int

const (
	HintKindExact HintKind = iota
	HintKindRelative
	HintKindBetween
)

func main() {
	b, err := os.ReadFile("day_7_input.txt")
	if err != nil {
		panic(err)
	}

	input := string(b)
	lines := strings.Split(input, "\n")
	lines = lines[0 : len(lines)-1]

	HINTS = Parse(lines)

	if DEBUG {
		for _, hint := range HINTS {
			fmt.Printf("%+v\n", hint)
		}
	}
	p := Find("SHOVEL")
	fmt.Println("SHOVEL is at", p)
}

func Find(target string) *LocationHint {
	return FindExplicit(target)
}

// func FindImplicit(locations []*LocationHint, target string) Point {
// 	for _, location := range locations {
// 		if location.ID == target && location.Kind == HintKindExact {
// 			return location.Point
// 		}
// 		if location.ID == target {
// 			continue
// 		}
// 		switch location.Kind {
// 		case HintKindBetween:
// 			first := location.Between[0]
// 			second := location.Between[1]
// 			if first == target {
// 				// figure out this location's coordinates and second
// 				locationCord := FindImplicit(locations, location.ID)
// 				secondCord := Find(locations, second)
// 				deltaX := secondCord.X - locationCord.X
// 				deltaY := secondCord.Y - locationCord.Y
// 				p := Point{
// 					X: locationCord.X + deltaX,
// 					Y: locationCord.Y + deltaY,
// 				}
// 				return p
// 			} else if second == target {
// 				// figure out this location's coordinates and second
// 				locationCord := FindImplicit(locations, location.ID)
// 				firstCord := Find(locations, first)
// 				deltaX := locationCord.X - firstCord.X
// 				deltaY := locationCord.Y - firstCord.Y
// 				p := Point{
// 					X: locationCord.X + deltaX,
// 					Y: locationCord.Y + deltaY,
// 				}
// 				return p
// 			}
// 		case HintKindRelative:
// 			relative := location.Relative
// 			if relative.To == target {
// 				cords := FindImplicit(locations, location.ID)
// 				p := Point{
// 					X: cords.X + (relative.Delta.X * -1),
// 					Y: cords.Y + (relative.Delta.Y * -1),
// 				}
// 				return p
// 			}
// 		}
// 	}
// 	panic("no way to get location at all")
// }

func FindExplicit(target string) *LocationHint {
	relevantHints := FindHintsForLocation(target)

	for _, hint := range relevantHints {
		if hint.Kind == HintKindExact {
			return hint
		}
	}

	for _, hint := range relevantHints {
		switch hint.Kind {
		case HintKindExact:
			return hint
		case HintKindBetween:
			first := FindHintsForLocation(hint.Between[0])[0]
			second := FindHintsForLocation(hint.Between[1])[0]
			if first.Point == UnknownPoint {
				first = FindExplicit(first.ID)
			}
			if second.Point == UnknownPoint {
				second = FindExplicit(second.ID)
			}
			x := first.Point.X + ((second.Point.X - first.Point.X) / 2)
			y := first.Point.Y + ((second.Point.Y - first.Point.Y) / 2)

			exactHint := &LocationHint{
				ID:    target,
				Kind:  HintKindExact,
				Point: Point{x, y},
			}
			HINTS = append(HINTS, exactHint)
			return exactHint
		case HintKindRelative:
			other := FindHintsForLocation(hint.Relative.To)[0]
			if other.Point == UnknownPoint {
				FindExplicit(other.ID)
			}

			exactHint := &LocationHint{
				ID:    target,
				Kind:  HintKindExact,
				Point: Point{other.Point.X + hint.Relative.Delta.X, other.Point.Y + hint.Relative.Delta.Y},
			}
			HINTS = append(HINTS, exactHint)
			return exactHint
		}
	}
	panic("unknown location kind")
}

func FindHintsForLocation(target string) []*LocationHint {
	finds := []*LocationHint{}
	for _, hint := range HINTS {
		if hint.ID == target {
			finds = append(finds, hint)
		}
	}
	return finds
}

func Parse(lines []string) []*LocationHint {
	hints := []*LocationHint{}
	for _, line := range lines {
		if strings.Contains(line, "is at") {
			re := regexp.MustCompile(`(\w*) is at (.*\d),(.*\d)`)
			matches := re.FindStringSubmatch(line)[1:]
			id := matches[0]
			x, _ := strconv.Atoi(matches[1])
			y, _ := strconv.Atoi(matches[2])
			hint := LocationHint{
				ID:    id,
				Point: Point{x, y},
				Kind:  HintKindExact,
			}
			hints = append(hints, &hint)
		} else if strings.Contains(line, "+") || strings.Contains(line, "-") {
			re := regexp.MustCompile(`(\w*) is ([+-])(.*\d),([+-])(.*\d) from (\w*)`)
			matches := re.FindStringSubmatch(line)[1:]
			id := matches[0]
			xSign := matches[1]
			x, _ := strconv.Atoi(matches[2])
			if xSign == "-" {
				x *= -1
			}
			ySign := matches[3]
			y, _ := strconv.Atoi(matches[4])
			if ySign == "-" {
				y *= -1
			}
			to := matches[5]

			hint := LocationHint{
				ID:    id,
				Point: UnknownPoint,
				Kind:  HintKindRelative,
				Relative: RelativeTo{
					Delta: Point{x, y},
					To:    to,
				},
			}
			hints = append(hints, &hint)
		} else if strings.Contains(line, "between") {
			re := regexp.MustCompile(`(\w*) is between (\w*) and (\w*)`)
			matches := re.FindStringSubmatch(line)[1:]
			id := matches[0]
			first := matches[1]
			second := matches[2]
			hint := LocationHint{
				ID:      id,
				Point:   UnknownPoint,
				Kind:    HintKindBetween,
				Between: [2]string{first, second},
			}
			hints = append(hints, &hint)
		}
	}
	return hints
}
