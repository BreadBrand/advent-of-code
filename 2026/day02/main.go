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

func getLocal(char rune) int {
	switch char {
	case 'r':
		return 0
	case 'o':
		return 1
	case 'y':
		return 2
	case 'g':
		return 3
	case 'b':
		return 4
	case 'v':
		return 5
	default:
		panic(fmt.Sprintf("unknown command %q", char))
	}
}

func part1(lines []string) int {
	position := 0
	count := 0
	for _, line := range lines {
		for _, r := range line {
			i := getLocal(r)
			if i == position {
				count += 6
			}
			if i < position {
				sub := position - i
				count += (6 - sub)
				position = i
			}
			if i > position {
				count += i - position
				position = i
			}
		}
	}
	return count
}

func part2(lines []string) int {
	instructions := [6]int{0, 0, 0, 0, 0, 0}
	loops := 0
	for _, line := range lines {
		for _, r := range line {
			instructions[getLocal(r)]++
			loops++
		}
	}
	count := 0
	position := 0
	for range loops {
		for back := range 6 {
			target := (position - back + 6) % 6
			if instructions[target] > 0 {
				count += 6 - back
				instructions[target]--
				position = target
				break
			}
		}
	}
	return count
}
