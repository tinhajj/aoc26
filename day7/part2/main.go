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
	p := Find(locations, "X")
	fmt.Println("SHOVEL is at", p)
}

func Find(locations map[string]*Location, target string) Point {
	if _, ok := locations[target]; ok {
		fmt.Printf("doing an explicit search for %s\n", target)
		return FindExplicit(locations, target)
	} else {
		fmt.Printf("doing an implicit search for %s\n", target)
		return FindImplicit(locations, target)
	}
}

func FindImplicit(locations map[string]*Location, target string) Point {
	for _, location := range locations {
		if location.ID == target && location.Kind == LocationKindExact {
			return location.Point
		}
		if location.ID == target {
			continue
		}
		switch location.Kind {
		case LocationKindBetween:
			first := location.Between[0]
			second := location.Between[1]
			if first == target {
				// figure out this location's coordinates and second
				locationCord := FindImplicit(locations, location.ID)
				secondCord := Find(locations, second)
				deltaX := secondCord.X - locationCord.X
				deltaY := secondCord.Y - locationCord.Y
				p := Point{
					X: locationCord.X + deltaX,
					Y: locationCord.Y + deltaY,
				}
				return p
			} else if second == target {
				// figure out this location's coordinates and second
				locationCord := FindImplicit(locations, location.ID)
				firstCord := Find(locations, first)
				deltaX := locationCord.X - firstCord.X
				deltaY := locationCord.Y - firstCord.Y
				p := Point{
					X: locationCord.X + deltaX,
					Y: locationCord.Y + deltaY,
				}
				return p
			}
		case LocationKindRelative:
			relative := location.Relative
			if relative.To == target {
				cords := FindImplicit(locations, location.ID)
				p := Point{
					X: cords.X + (relative.Delta.X * -1),
					Y: cords.Y + (relative.Delta.Y * -1),
				}
				return p
			}
		}
	}
	panic("no way to get location at all")
}

func FindExplicit(locations map[string]*Location, target string) Point {
	l := locations[target]
	switch l.Kind {
	case LocationKindExact:
		return l.Point
	case LocationKindBetween:
		first := locations[l.Between[0]]
		second := locations[l.Between[1]]
		if first.Point == UnknownPoint {
			Find(locations, first.ID)
		}
		if second.Point == UnknownPoint {
			Find(locations, second.ID)
		}
		x := first.Point.X + ((second.Point.X - first.Point.X) / 2)
		y := first.Point.Y + ((second.Point.Y - first.Point.Y) / 2)

		l.Kind = LocationKindExact
		l.Point = Point{x, y}
		return l.Point
	case LocationKindRelative:
		other := locations[l.Relative.To]
		if other.Point == UnknownPoint {
			Find(locations, other.ID)
		}

		l.Kind = LocationKindExact
		l.Point = Point{other.Point.X + l.Relative.Delta.X, other.Point.Y + l.Relative.Delta.Y}
		return l.Point
	}
	panic("unknown location kind")
}
