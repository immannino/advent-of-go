package day02

import (
	"testing"

	"advent-of-code/internal/aoc"
	"advent-of-code/internal/aoctest"
)

func TestExample(t *testing.T) {
	t.Parallel()
	// Part 2 is not solved yet, so only part 1 is asserted.
	aoctest.Example(t, 2025, 2, aoc.Answer{Part1: "1227775554"})
}

// Checks the recorded answer for your real input; skips if it is not downloaded.
func TestReal(t *testing.T) {
	t.Parallel()
	aoctest.Real(t, 2025, 2)
}
