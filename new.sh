#!/usr/bin/env bash
# usage: ./new.sh 2026 1
set -euo pipefail
year=$1
day=$(printf "%02d" "$2")
dir="$year/day$day"

if [ -d "$dir" ]; then echo "$dir already exists"; exit 1; fi
mkdir -p "$dir"
touch "$dir/example.txt" "$dir/input.txt"

cat > "$dir/main.go" <<'EOF'
package main

import (
	"aoc/input"
	"fmt"
)

func main() {
	lines := input.Lines()
	fmt.Println("part 1:", part1(lines))
	fmt.Println("part 2:", part2(lines))
}

func part1(lines []string) int {
	return 0
}

func part2(lines []string) int {
	return 0
}
EOF

cat > "$dir/main_test.go" <<'EOF'
package main

import (
	"aoc/input"
	"strings"
	"testing"
)

func example() []string { return strings.Split(input.File("example.txt"), "\n") }

func TestPart1(t *testing.T) {
	if got, want := part1(example()), 0; got != want {
		t.Fatalf("got %d, want %d", got, want)
	}
}

func TestPart2(t *testing.T) {
	if got, want := part2(example()), 0; got != want {
		t.Fatalf("got %d, want %d", got, want)
	}
}
EOF

echo "created $dir"
