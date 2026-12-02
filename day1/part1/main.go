package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	b, err := os.ReadFile("day_1_input.txt")
	if err != nil {
		panic(err)
	}

	input := string(b)
	lines := strings.Split(input, "\n")
	lines = lines[0 : len(lines)-1]

	ids := []int{}
	largest := []int{}

	for _, line := range lines {
		num, err := strconv.Atoi(line)
		if err != nil {
			panic(err)
		}
		ids = append(ids, num)
	}

	track := map[int]int{}

	for _, id := range ids {
		track[id]++
	}

	result := 1
	i := 0
	for ; i < 3; i++ {
		id := 0
		max := 0
		for k, v := range track {
			if v > max {
				max = v
				id = k
			}
		}
		largest = append(largest, id)
		result *= id
		delete(track, id)
	}
	fmt.Println(result)
}
