package day01

import (
	"advent-of-code/internal/aoc"
	"advent-of-code/internal/util"
	"strconv"
	"strings"
)

func init() {
	aoc.Register(2025, 1, "Secret Entrance", Solve)
}

type day struct {
	input string
}

func Solve(in string) aoc.Answer {
	w := day{}
	w.input = in

	return aoc.Answer{Part1: strconv.Itoa(w.part1()), Part2: strconv.Itoa(w.part2())}
}

func (w *day) part1() int {
	cmds := strings.Split(w.input, "\n")

	dial := 50
	z := 0
	for _, c := range cmds {
		action := c[0]
		d := util.MustInt(c[1:])
		switch string(action) {
		case "R":
			dial = (dial + d) % 100
		case "L":
			dial = (dial - d) % 100
		}

		if dial == 0 {
			z += 1
		}
	}

	return z
}

func (w *day) part2() int {
	cmds := strings.Split(w.input, "\n")

	dial := 50
	r := 0
	for _, c := range cmds {
		action := c[0]
		d := util.MustInt(c[1:])

		mod := 1
		if string(action) == "L" {
			mod = -1
		}

		// Part 1
		for clicks := 0; clicks < d; clicks++ {
			dial += mod

			if dial == 0 {
				r += 1
			}

			if dial < 0 {
				dial = 99
			}

			if dial > 99 {
				dial = 0
				r += 1
			}
		}

	}

	return r
}
