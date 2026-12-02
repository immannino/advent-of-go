package day01

import (
	"advent-of-code/internal/aoc"
	"advent-of-code/internal/util"
	"cmp"
	"fmt"
	"slices"
)

func init() {
	aoc.Register(2026, 1, "Dusty Shed", Solve)
}

// day holds the parsed input so both parts can share it.
type day struct {
	lines []string
}

// Solve solves 2026 day 1: TODO.
// Return "" for a part that is not solved yet; it shows as "–" and is not tested.
func Solve(in string) aoc.Answer {
	d := day{lines: util.Lines(in)}

	return aoc.Answer{Part1: d.part1(), Part2: d.part2()}
}

func (d *day) part1() string {
	o := map[string]int{}
	for _, l := range d.lines {
		if _, ok := o[l]; ok {
			o[l] += 1
		} else {
			o[l] = 1
		}
	}

	type part struct {
		k string
		c int
	}

	p := []part{}

	for k, v := range o {
		p = append(p, part{k: k, c: v})
	}

	slices.SortFunc(p, func(a, b part) int {
		return cmp.Compare(b.c, a.c)
	})

	return fmt.Sprintf("%d", util.MustInt(p[0].k)*util.MustInt(p[1].k)*util.MustInt(p[2].k))
}

func (d *day) part2() string {

	o := map[string]int{}
	for _, l := range d.lines {
		if _, ok := o[l]; ok {
			o[l] += 1
		} else {
			o[l] = 1
		}
	}

	type part struct {
		k string
		c int
	}

	p := []part{}

	for k, v := range o {
		p = append(p, part{k: k, c: v})
	}

	slices.SortFunc(p, func(a, b part) int {
		return cmp.Compare(a.c, b.c)
	})

	return fmt.Sprintf("%d", util.MustInt(p[0].k)*util.MustInt(p[1].k)*util.MustInt(p[2].k))
}
