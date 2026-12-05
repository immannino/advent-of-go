package day03

import (
	"strings"
	"testing"

	"advent-of-code/internal/aoc"
	"advent-of-code/internal/aoctest"
)

// Expected answers come from the example in the puzzle text
// (stored in examples/2026/day3.txt). Leave a part empty to skip it.
func TestExample(t *testing.T) {
	t.Parallel()
	aoctest.Example(t, 2026, 3, aoc.Answer{Part1: "TODO", Part2: ""})
}

// Checks against your real input's recorded answer (go run . run --accept 2026 3).
// Skips automatically when the input is not downloaded.
func TestReal(t *testing.T) {
	t.Parallel()
	aoctest.Real(t, 2026, 3)
}

// Optional: script your own input here instead of creating a file.
// Skips while the input is blank. Leave a part empty to skip checking it.
func TestInline(t *testing.T) {
	t.Parallel()
	ones := [][]string{
		{
			"#...#",
			".....",
			".....",
			".....",
			"#...#",
		},

		{
			".#..#",
			".....",
			".....",
			".#..#",
			".....",
		},

		{
			".....",
			".....",
			".##..",
			".##..",
			".....",
		},

		{
			"#.###",
			".##.#",
			"##.##",
			".#.#.",
			".##.#",
		},
	}

	twos := [][]string{

		{
			"#..#",
			".##.",
			".##.",
			"#..#",
		},
		{

			"#...#",
			".....",
			"..#.#",
			".....",
			"#.#.#",
		},
		{

			"#...#..",
			".......",
			"..#...#",
			".......",
			"#...#..",
			".......",
			"..#...#",
		},
		{

			".##..",
			".##.#",
			".....",
			"#.##.",
			"..##.",
		},
	}

	fives := [][]string{
		{
			"#.#.#",
			".....",
			"#.#.#",
			".....",
			"#.#.#",
		},
	}

	thirty := [][]string{
		{
			"#####",
			"#####",
			"#####",
			"#####",
			"#####",
		},
	}

	for _, v := range ones {
		aoctest.Inline(t, 2026, 3, strings.Join(v, "\n"), aoc.Answer{Part1: "1", Part2: ""})
	}
	for _, v := range twos {
		aoctest.Inline(t, 2026, 3, strings.Join(v, "\n"), aoc.Answer{Part1: "2", Part2: ""})
	}
	for _, v := range fives {
		aoctest.Inline(t, 2026, 3, strings.Join(v, "\n"), aoc.Answer{Part1: "5", Part2: ""})
	}
	for _, v := range thirty {
		aoctest.Inline(t, 2026, 3, strings.Join(v, "\n"), aoc.Answer{Part1: "30", Part2: ""})
	}
}
