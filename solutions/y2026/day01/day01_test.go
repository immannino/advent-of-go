package day01

import (
	"testing"

	"advent-of-code/internal/aoc"
	"advent-of-code/internal/aoctest"
)

// Expected answers come from the example in the puzzle text
// (stored in examples/2026/day1.txt). Leave a part empty to skip it.
func TestExample(t *testing.T) {
	t.Parallel()
	aoctest.Example(t, 2026, 1, aoc.Answer{Part1: "186276", Part2: ""})
}

// Checks against your real input's recorded answer (go run . run --accept 2026 1).
// Skips automatically when the input is not downloaded.
func TestReal(t *testing.T) {
	t.Parallel()
	aoctest.Real(t, 2026, 1)
}
