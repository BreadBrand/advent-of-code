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
	total := 0
	for _, line := range lines {
		unit := smallestUnit(line)
		total += len(unit)
	}

	return total
}

func smallestUnit(line string) string {
	for p := 1; p < len(line); p++ {
		if unit, ok := tryPeriod(line, p); ok {
			return unit
		}
	}
	return line
}

func tryPeriod(line string, p int) (string, bool) {
	unit := make([]byte, p)

	for i := 0; i < len(line); i++ {
		c := line[i]
		if c == '?' {
			continue
		}
		slot := i % p
		switch unit[slot] {
		case 0:
			unit[slot] = c
		case c:
		default:
			return "", false
		}
	}

	for i := range unit {
		if unit[i] == 0 {
			unit[i] = 'r'
		}
	}
	return string(unit), true
}

func part2(lines []string) int {
	line := lines[0]
	unit := smallestUnit(line)
	return len(unit)
}
