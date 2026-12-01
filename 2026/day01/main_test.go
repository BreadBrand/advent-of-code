package main

import (
	"aoc/input"
	"strings"
	"testing"
)

func example() []string { return strings.Split(input.File("example.txt"), "\n") }

func TestPart1(t *testing.T) {
	if got, want := part1(example()), 186276; got != want {
		t.Fatalf("got %d, want %d", got, want)
	}
}

func TestPart2(t *testing.T) {
	if got, want := part2(example()), 193050; got != want {
		t.Fatalf("got %d, want %d", got, want)
	}
}
