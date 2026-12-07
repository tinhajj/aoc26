package main

import (
	"aoc25/scan"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type opperand struct {
	kind  opKind
	value int
	from  int
	to    int
}

type opKind int

const (
	opAppend opKind = iota
	opMultiply
	opDivide
	opConvert
	opOctal
	opBackspace
)

func main() {
	b, err := os.ReadFile("day_5_input.txt")
	if err != nil {
		panic(err)
	}

	input := string(b)
	lines := strings.Split(input, "\n")
	lines = lines[0 : len(lines)-1]

	ops := []opperand{}

	for _, line := range lines {
		parts := scan.Strings(line)
		for _, part := range parts {
			part = part[1 : len(part)-1]
			if part == "oct" {
				ops = append(ops, opperand{kind: opOctal})
				continue
			}
			if part == "bksp" {
				ops = append(ops, opperand{kind: opBackspace})
				continue
			}
			if part[0] == '*' {
				num, err := strconv.Atoi(part[1:])
				if err != nil {
					panic(err)
				}
				ops = append(ops, opperand{kind: opMultiply, value: num})
				continue
			}
			if part[0] == '/' {
				num, err := strconv.Atoi(part[1:])
				if err != nil {
					panic(err)
				}
				ops = append(ops, opperand{kind: opDivide, value: num})
				continue
			}
			if strings.Contains(part, "->") {
				subParts := strings.Split(part, "->")

				num1, err := strconv.Atoi(subParts[0])
				if err != nil {
					panic(err)
				}
				num2, err := strconv.Atoi(subParts[1])
				if err != nil {
					panic(err)
				}
				ops = append(ops, opperand{kind: opConvert, from: num1, to: num2})
				continue
			}

			num, err := strconv.Atoi(part)
			if err != nil {
				panic(err)
			}
			ops = append(ops, opperand{kind: opAppend, value: num})
		}
	}

	numbers := map[int]bool{}

	for _, op := range ops {
		current := 0
		nextValue := calculate(current, op)
		numbers[nextValue] = true

		for _, op := range ops {
			current := nextValue
			nextValue := calculate(current, op)
			numbers[nextValue] = true

			for _, op := range ops {
				current := nextValue
				nextValue := calculate(current, op)
				numbers[nextValue] = true
			}
		}
	}

	sum := 0
	for k := range numbers {
		sum += k
	}
	fmt.Println(sum)
}

func calculate(current int, op opperand) int {
	switch op.kind {
	case opAppend:
		if current == 0 {
			return op.value
		}
		return current*10 + op.value
	case opMultiply:
		return current * op.value
	case opDivide:
		return current / op.value
	case opConvert:
		s := strconv.Itoa(current)
		from := strconv.Itoa(op.from)
		to := strconv.Itoa(op.to)
		s = strings.Replace(s, from, to, -1)
		result, err := strconv.Atoi(s)
		if err != nil {
			panic(err)
		}
		return result
	case opOctal:
		s := strconv.FormatInt(int64(current), 8)
		result, err := strconv.Atoi(s)
		if err != nil {
			panic(err)
		}
		return result
	case opBackspace:
		if current < 10 {
			return 0
		}
		return current / 10
	}
	panic("unknown op")
}
