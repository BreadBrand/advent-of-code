package main

import (
	"fmt"

	"aoc/input"
)

func main() {
	lines := input.Lines()
	fmt.Println("part 1:", part1(lines))
	fmt.Println("part 2:", part2(lines))
}

func part1(lines []string) int {
	counts := make(map[string]int)
	for _, line := range lines {
		counts[line]++
	}

	var top [3]string
	for k, c := range counts {
		switch {
		case c > counts[top[0]]:
			top[2], top[1], top[0] = top[1], top[0], k
		case c > counts[top[1]]:
			top[2], top[1] = top[1], k
		case c > counts[top[2]]:
			top[2] = k
		}
	}
	fmt.Printf("1: %s, 2: %s, 3: %s\n", top[0], top[1], top[2])
	answer := input.Atoi(top[0]) * input.Atoi(top[1]) * input.Atoi(top[2])

	return answer
}

func part2(lines []string) int {
	counts := make(map[string]int)
	for _, line := range lines {
		if line == "" {
			continue
		}
		counts[line]++
	}

	var bottom [3]string
	beats := func(c int, slot string) bool {
		return slot == "" || c < counts[slot]
	}

	for k, c := range counts {
		switch {
		case beats(c, bottom[0]):
			bottom[2], bottom[1], bottom[0] = bottom[1], bottom[0], k
		case beats(c, bottom[1]):
			bottom[2], bottom[1] = bottom[1], k
		case beats(c, bottom[2]):
			bottom[2] = k
		}
	}
	fmt.Printf("1: %s, 2: %s, 3: %s\n", bottom[0], bottom[1], bottom[2])
	answer := input.Atoi(bottom[0]) * input.Atoi(bottom[1]) * input.Atoi(bottom[2])
	return answer
}
