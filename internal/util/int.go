package util

import (
	"fmt"
	"strconv"
	"strings"
)

// Abs returns |i|.
func Abs(i int) int {
	if i < 0 {
		return -i
	}
	return i
}

// Mod is a modulo that always returns a value in [0, m), unlike Go's %,
// which keeps the sign of the dividend (-1 % 5 == -1).
func Mod(n, m int) int {
	return ((n % m) + m) % m
}

// Digits returns the number of base-10 digits of |i| (Digits(0) == 1).
func Digits(i int) int {
	return len(strconv.Itoa(Abs(i)))
}

// MustInt parses s as an int, ignoring surrounding whitespace. It panics on
// failure; the runner recovers panics and reports them per-puzzle, so one bad
// parse does not kill an entire run (the old log.Fatalf did).
func MustInt(s string) int {
	i, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil {
		panic(fmt.Sprintf("MustInt: parsing %q: %v", s, err))
	}
	return i
}

// Ints parses every whitespace/comma-separated integer in s.
func Ints(s string) []int {
	fields := strings.FieldsFunc(s, func(r rune) bool { return r == ',' || r == ' ' || r == '\n' || r == '\t' || r == '\r' })
	out := make([]int, len(fields))
	for i, f := range fields {
		out[i] = MustInt(f)
	}
	return out
}
