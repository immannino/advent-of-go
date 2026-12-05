package day01

import (
	"testing"

	"advent-of-code/internal/aoc"
	"advent-of-code/internal/aoctest"
)

func TestExample(t *testing.T) {
	t.Parallel()
	aoctest.Example(t, 2023, 1, aoc.Answer{Part1: "142", Part2: "281"})
}

// Checks the recorded answer for your real input; skips if it is not downloaded.
func TestReal(t *testing.T) {
	t.Parallel()
	aoctest.Real(t, 2023, 1)
}
