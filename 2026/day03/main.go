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

type coords struct {
	X int
	Y int
}

func part1(lines []string) int {
	count := 0
	trees := make(map[coords]bool)
	for i, line := range lines {
		for j, r := range line {
			if r == '#' {
				trees[coords{X: i, Y: j}] = true
			}
		}
	}

	for a := range trees {
		for b := range trees {
			if b.X != a.X || b.Y <= a.Y {
				continue
			}
			side := b.Y - a.Y
			if trees[coords{X: a.X + side, Y: a.Y}] && trees[coords{X: b.X + side, Y: b.Y}] {
				count++
			}
		}
	}

	return count
}

func part2(lines []string) int {
	count := 0
	trees := make(map[coords]bool)
	for i, line := range lines {
		for j, r := range line {
			if r == '#' {
				trees[coords{X: i, Y: j}] = true
			}
		}
	}

	for a := range trees {
		for b := range trees {
			if a == b {
				continue
			}
			dr := b.X - a.X
			dc := b.Y - a.Y
			c := coords{X: a.X + dc, Y: a.Y - dr}
			d := coords{X: b.X + dc, Y: b.Y - dr}
			if trees[c] && trees[d] {
				count++
			}
		}
	}

	return count / 4
}
