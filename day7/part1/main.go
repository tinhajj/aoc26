package main

import (
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
)

var DEBUG = true

type Point struct {
	X int
	Y int
}

var UnknownPoint Point = Point{X: -1e9, Y: -1e9}

type Location struct {
	ID    string
	Point Point
	Kind  LocationKind

	Between  [2]string
	Relative RelativeTo
}

type RelativeTo struct {
	Delta Point
	To    string
}

type LocationKind int

const (
	LocationKindExact LocationKind = iota
	LocationKindRelative
	LocationKindBetween
)

func main() {
	b, err := os.ReadFile("day_7_input.txt")
	if err != nil {
		panic(err)
	}

	input := string(b)
	lines := strings.Split(input, "\n")
	lines = lines[0 : len(lines)-1]

	locations := map[string]*Location{}

	for _, line := range lines {
		if strings.Contains(line, "is at") {
			re := regexp.MustCompile(`(\w*) is at (.*\d),(.*\d)`)
			matches := re.FindStringSubmatch(line)[1:]
			id := matches[0]
			x, _ := strconv.Atoi(matches[1])
			y, _ := strconv.Atoi(matches[2])
			location := Location{
				ID:    id,
				Point: Point{x, y},
				Kind:  LocationKindExact,
			}
			locations[id] = &location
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

			location := Location{
				ID:    id,
				Point: UnknownPoint,
				Kind:  LocationKindRelative,
				Relative: RelativeTo{
					Delta: Point{x, y},
					To:    to,
				},
			}
			locations[id] = &location
		} else if strings.Contains(line, "between") {
			re := regexp.MustCompile(`(\w*) is between (\w*) and (\w*)`)
			matches := re.FindStringSubmatch(line)[1:]
			id := matches[0]
			first := matches[1]
			second := matches[2]
			location := Location{
				ID:      id,
				Point:   UnknownPoint,
				Kind:    LocationKindBetween,
				Between: [2]string{first, second},
			}
			locations[id] = &location
		}
	}

	if DEBUG {
		for _, location := range locations {
			fmt.Printf("%+v\n", location)
		}
	}
	fmt.Println(locations["SHOVEL"])
	point := solve(locations["SHOVEL"], locations)
	fmt.Printf("SHOVEL is at %d,%d", point.X, point.Y)
}

func solve(l *Location, locations map[string]*Location) Point {
	switch l.Kind {
	case LocationKindExact:
		return l.Point
	case LocationKindBetween:
		first := locations[l.Between[0]]
		second := locations[l.Between[1]]
		if first.Point == UnknownPoint {
			solve(first, locations)
		}
		if second.Point == UnknownPoint {
			solve(second, locations)
		}
		x := first.Point.X + ((second.Point.X - first.Point.X) / 2)
		y := first.Point.Y + ((second.Point.Y - first.Point.Y) / 2)

		l.Kind = LocationKindExact
		l.Point = Point{x, y}
		return l.Point
	case LocationKindRelative:
		other := locations[l.Relative.To]
		if other.Point == UnknownPoint {
			solve(other, locations)
		}

		l.Kind = LocationKindExact
		l.Point = Point{other.Point.X + l.Relative.Delta.X, other.Point.Y + l.Relative.Delta.Y}
		return l.Point
	}
	panic("unknown location kind")
	return UnknownPoint
}
