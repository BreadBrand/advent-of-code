package input

import (
	"strconv"
	"strings"
)

// Atoi parses s as an int, ignoring surrounding whitespace.
// It panics if s isn't a valid number.
func Atoi(s string) int {
	n, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil {
		panic(err)
	}
	return n
}

// Ints returns every number in s that's separated by whitespace,
// e.g. "3 4  5" -> [3 4 5].
func Ints(s string) []int {
	fields := strings.Fields(s)
	nums := make([]int, len(fields))
	for i, f := range fields {
		nums[i] = Atoi(f)
	}
	return nums
}
