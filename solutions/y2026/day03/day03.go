package day03

import (
	"advent-of-code/internal/aoc"
	"advent-of-code/internal/util"
)

func init() {
	aoc.Register(2026, 3, "Foggy Forest", Solve)
}

// day holds the parsed input so both parts can share it.
type day struct {
	lines []string
}

// Solve solves 2026 day 3: Foggy Forest.
// Return "" for a part that is not solved yet; it shows as "–" and is not tested.
func Solve(in string) aoc.Answer {
	d := day{lines: util.Lines(in)}

	return aoc.Answer{Part1: d.part1(), Part2: d.part2()}
}

func (d *day) part1() string {
	tree := make(map[[2]int]bool)
	var s int
	// Populate tree
	for r, cStr := range d.lines {
		s = len(cStr)
		for c, cChar := range cStr {
			if string(cChar) == "#" {
				tree[[2]int{r, c}] = true
			}
		}
	}

	for r, cStr := range d.lines {
		for c, _ := range cStr {

		}
	}
	return "TODO"

}

func (d *day) part2() string { return "" }
