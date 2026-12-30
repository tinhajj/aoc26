package main

import (
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
)

var DEBUG = false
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
	b, err := os.ReadFile("day_7_sample_input.txt")
	if err != nil {
		panic(err)
	}

	input := string(b)
	lines := strings.Split(input, "\n")
	lines = lines[0 : len(lines)-1]

	HINTS = Parse(lines)

	betweenHints := []*LocationHint{}
	relativeHints := []*LocationHint{}

	for _, hint := range HINTS {
		switch hint.Kind {
		case HintKindBetween:
			betweenHints = append(betweenHints, hint)
		case HintKindRelative:
			relativeHints = append(relativeHints, hint)
		}
	}

	if DEBUG {
		for _, hint := range HINTS {
			fmt.Printf("%+v\n", hint)
		}
	}

	locations := map[string]Point{}
	for _, hint := range HINTS {
		if hint.Kind == HintKindExact {
			locations[hint.ID] = hint.Point
		}
	}

	locationNames := map[string]bool{}

	for _, hint := range HINTS {
		switch hint.Kind {
		case HintKindExact:
			locationNames[hint.ID] = true
		case HintKindBetween:
			locationNames[hint.ID] = true
			locationNames[hint.Between[0]] = true
			locationNames[hint.Between[1]] = true
		case HintKindRelative:
			locationNames[hint.ID] = true
			locationNames[hint.Relative.To] = true
		}
	}

	solved := len(locations)
	for solved > 0 {
		solved = 0
		for _, hint := range HINTS {
			if hint.Kind == HintKindExact {
				continue
			}

			switch hint.Kind {
			case HintKindBetween:
				totalKnown := 0
				centerLocation, centerKnown := locations[hint.ID]
				leftLocation, leftKnown := locations[hint.Between[0]]
				rightLocation, rightKnown := locations[hint.Between[1]]
				if centerKnown {
					totalKnown++
				}
				if leftKnown {
					totalKnown++
				}
				if rightKnown {
					totalKnown++
				}
				if totalKnown == 1 || totalKnown == 3 {
					continue
				}
				if totalKnown == 2 {
					solved++
				}
				if leftKnown && rightKnown {
					locations[hint.ID] = Point{
						X: leftLocation.X + ((rightLocation.X - leftLocation.X) / 2),
						Y: leftLocation.Y + ((rightLocation.Y - leftLocation.Y) / 2),
					}
				}
				if leftKnown && centerKnown {
					deltaX := centerLocation.X - leftLocation.X
					deltaY := centerLocation.Y - leftLocation.Y

					locations[hint.Between[1]] = Point{
						X: centerLocation.X + deltaX,
						Y: centerLocation.Y + deltaY,
					}
				}
				if rightKnown && centerKnown {
					deltaX := rightLocation.X - centerLocation.X
					deltaY := rightLocation.Y - centerLocation.Y

					locations[hint.Between[0]] = Point{
						X: centerLocation.X - deltaX,
						Y: centerLocation.Y - deltaY,
					}
				}
			case HintKindRelative:
				hintLocation, hintKnown := locations[hint.ID]
				relativeLocation, relativeKnown := locations[hint.Relative.To]

				if hintKnown && relativeKnown {
					continue
				}

				if relativeKnown {
					solved++
					locations[hint.ID] = Point{
						X: relativeLocation.X + hint.Relative.Delta.X,
						Y: relativeLocation.Y + hint.Relative.Delta.Y,
					}
				}

				if hintKnown {
					solved++
					locations[hint.Relative.To] = Point{
						X: hintLocation.X - hint.Relative.Delta.X,
						Y: hintLocation.Y - hint.Relative.Delta.Y,
					}
				}
			}
		}

		// advanced solves
		// known between value, that is between locations that have a relative hint
		if solved == 0 {
			betweenHintsWithKnownCenter := []*LocationHint{}
			for _, bh := range betweenHints {
				if _, ok := locations[bh.ID]; ok {
					betweenHintsWithKnownCenter = append(betweenHintsWithKnownCenter, bh)
				}
			}
			for name := range locationNames {
				if _, ok := locations[name]; ok {
					continue
				}
				missingLocation := name

				betweeners := []*LocationHint{}
				for _, bh := range betweenHintsWithKnownCenter {
					if bh.Between[0] == missingLocation || bh.Between[1] == missingLocation {
						betweeners = append(betweeners, bh)
					}
				}

				relatives := []*LocationHint{}
				for _, rh := range relativeHints {
					if rh.Relative.To == missingLocation || rh.ID == missingLocation {
						relatives = append(relatives, rh)
					}
				}

				for _, bh := range betweeners {
					for _, rh := range relatives {
						if bh.Between[0] == rh.ID || bh.Between[1] == rh.ID {
							var deltaToOther Point
							if rh.ID == missingLocation {
								deltaToOther = rh.Relative.Delta
							} else {
								deltaToOther = Point{
									X: rh.Relative.Delta.X * -1,
									Y: rh.Relative.Delta.Y * -1,
								}
							}

							deltaHalf := Point{
								X: deltaToOther.X / 2,
								Y: deltaToOther.Y / 2,
							}
							if bh.Between[0] == missingLocation {
								solved = 1
								known := locations[bh.ID]
								locations[missingLocation] = Point{
									X: known.X - deltaHalf.X,
									Y: known.Y - deltaHalf.Y,
								}
								locations[bh.Between[1]] = Point{
									X: known.X + deltaHalf.X,
									Y: known.Y + deltaHalf.Y,
								}
							} else {
								solved = 1
								known := locations[bh.ID]
								locations[missingLocation] = Point{
									X: known.X + deltaHalf.X,
									Y: known.Y + deltaHalf.Y,
								}
								locations[bh.Between[1]] = Point{
									X: known.X - deltaHalf.X,
									Y: known.Y - deltaHalf.Y,
								}
							}
						}
					}
				}
			}
		}

		if solved == 0 {
		}
	}

	fmt.Println(len(locationNames), "locations")
	fmt.Println(len(locations), "found locations")
	exactHints := 0
	for _, hint := range HINTS {
		if hint.Kind == HintKindExact {
			exactHints++
		}
	}
	fmt.Println(exactHints, "exact hints")
	fmt.Println(locations["X"])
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
