// Package input loads Advent of Code puzzle input for the calling solution.
//
// Files are found relative to the source file that calls into this package,
// so each day's data lives alongside its code:
//
//	2026/day01/
//	├── main.go
//	├── example.txt
//	└── input.txt
//
// Read and Lines load input.txt by default. Pass -ex on the command line to
// load example.txt instead:
//
//	go run ./2026/day01       # real input
//	go run ./2026/day01 -ex   # example input
//
// File loads any named file next to the caller, which is useful for tests
// and for puzzles that give a separate example for part 2:
//
//	lines := strings.Split(input.File("example2.txt"), "\n")
//
// Trailing newlines are trimmed. Every function panics if the file can't be
// read, since a missing input is never recoverable in a puzzle solution.
//
// Paths are resolved with runtime.Caller, which records the source path at
// compile time. This works with go run and go test, but not with a compiled
// binary moved to another machine.
package input

import (
	"flag"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

var useExample = flag.Bool("ex", false, "use example.txt instead of input.txt")

func Read() string {
	if !flag.Parsed() {
		flag.Parse()
	}
	name := "input.txt"
	if *useExample {
		name = "example.txt"
	}
	return readFrom(2, name)
}

func Lines() []string {
	if !flag.Parsed() {
		flag.Parse()
	}
	name := "input.txt"
	if *useExample {
		name = "example.txt"
	}
	return strings.Split(readFrom(2, name), "\n")
}

func File(name string) string { return readFrom(2, name) }

func readFrom(skip int, name string) string {
	_, caller, _, ok := runtime.Caller(skip)
	if !ok {
		panic("input: can't determine caller")
	}
	b, err := os.ReadFile(filepath.Join(filepath.Dir(caller), name))
	if err != nil {
		panic(err)
	}
	return strings.TrimRight(string(b), "\n")
}
