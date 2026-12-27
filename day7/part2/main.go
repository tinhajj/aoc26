package main

import (
	"fmt"
	"maps"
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
	return FindExplicit(target, make(map[*LocationHint]bool))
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

func FindExplicit(target string, visited map[*LocationHint]bool) *LocationHint {
	hints := FindAllHintsForLocation(target, visited)

	for _, hint := range hints {
		if hint.Kind == HintKindExact {
			return hint
		}
	}

	for _, hint := range hints {
		visited = maps.Clone(visited)
		visited[hint] = true

		if hint.ID == target {
			switch hint.Kind {
			case HintKindBetween:
				var firsts = []*LocationHint{}
				var first *LocationHint = nil

				firsts = FindAllHintsForLocation(hint.Between[0], visited)

				for _, f := range firsts {
					if f.Kind == HintKindExact {
						first = f
						break
					}
				}

				if first == nil {
					for _, f := range firsts {
						result := FindExplicit(f.ID, visited)
						if result != nil {
							first = result
							break
						}
					}
				}

				var seconds = []*LocationHint{}
				var second *LocationHint = nil

				seconds = FindAllHintsForLocation(hint.Between[1], visited)

				for _, f := range seconds {
					if f.Kind == HintKindExact {
						second = f
						break
					}
				}

				if second == nil {
					for _, f := range seconds {
						result := FindExplicit(f.ID, visited)
						if result != nil {
							second = result
							break
						}
					}
				}

				if first == nil || second == nil {
					return nil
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
				var others = []*LocationHint{}
				var other *LocationHint = nil

				others = FindAllHintsForLocation(hint.Relative.To, visited)

				for _, o := range others {
					if o.Kind == HintKindExact {
						other = o
						break
					}
				}

				if other == nil {
					for _, o := range others {
						result := FindExplicit(o.ID, visited)
						if result != nil {
							other = result
							break
						}
					}
				}

				if other == nil {
					return nil
				}

				exactHint := &LocationHint{
					ID:    target,
					Kind:  HintKindExact,
					Point: Point{other.Point.X + hint.Relative.Delta.X, other.Point.Y + hint.Relative.Delta.Y},
				}
				HINTS = append(HINTS, exactHint)
				return exactHint
			}
		} else {
			switch hint.Kind {
			case HintKindBetween:
				first := hint.Between[0]
				second := hint.Between[1]
				if first == target {
					// figure out this location's coordinates and second
					targetLocation := FindExplicit(target, visited)
					secondLocation := FindExplicit(target, visited)
					if targetLocation == nil || secondLocation == nil {
						continue
					}
					deltaX := secondLocation.Point.X - targetLocation.Point.X
					deltaY := secondLocation.Point.Y - targetLocation.Point.Y

					exactHint := &LocationHint{
						ID:   target,
						Kind: HintKindExact,
						Point: Point{
							X: targetLocation.Point.X + deltaX,
							Y: targetLocation.Point.Y + deltaY,
						},
					}
					HINTS = append(HINTS, exactHint)
					return exactHint
				} else if second == target {
					// figure out this location's coordinates and second
					targetLocation := FindExplicit(target, visited)
					firstLocation := FindExplicit(first, visited)
					if targetLocation == nil || firstLocation == nil {
						continue
					}
					deltaX := targetLocation.Point.X - firstLocation.Point.X
					deltaY := targetLocation.Point.Y - firstLocation.Point.Y
					exactHint := &LocationHint{
						ID:   target,
						Kind: HintKindExact,
						Point: Point{
							X: targetLocation.Point.X + deltaX,
							Y: targetLocation.Point.Y + deltaY,
						},
					}
					return exactHint
				}
			case HintKindRelative:
				if hint.Relative.To == target {
					h := FindExplicit(target, visited)
					if h == nil {
						continue
					}
					exactHint := &LocationHint{
						ID:   target,
						Kind: HintKindExact,
						Point: Point{
							X: h.Point.X + (hint.Relative.Delta.X * -1),
							Y: h.Point.Y + (hint.Relative.Delta.Y * -1),
						},
					}
					return exactHint
				}
			}
		}
	}
	return nil
}

func FindAllHintsForLocation(target string, exclude map[*LocationHint]bool) []*LocationHint {
	finds := []*LocationHint{}
	for _, hint := range HINTS {
		if exclude[hint] == true {
			continue
		}

		if hint.ID == target {
			finds = append(finds, hint)
			continue
		}
		switch hint.Kind {
		case HintKindBetween:
			if hint.Between[0] == target || hint.Between[1] == target {
				finds = append(finds, hint)
			}
		case HintKindRelative:
			if hint.Relative.To == target {
				finds = append(finds, hint)
			}
		}
	}
	return finds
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

func FindHintsMentioningLocation(target string) []*LocationHint {
	hints := []*LocationHint{}
	for _, hint := range HINTS {
		switch hint.Kind {
		case HintKindBetween:
			if hint.Between[0] == target || hint.Between[1] == target {
				hints = append(hints, hint)
			}
		case HintKindRelative:
			if hint.Relative.To == target {
				hints = append(hints, hint)
			}
		}
	}
	return hints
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
