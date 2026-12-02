package day02

import (
	"advent-of-code/internal/aoc"
	"advent-of-code/internal/util"
	"strconv"
	"strings"
)

func init() {
	aoc.Register(2025, 2, "Gift Shop", Solve)
}

type day struct {
	input string
}

func Solve(in string) aoc.Answer {
	w := day{}
	w.input = in

	return aoc.Answer{Part1: strconv.Itoa(w.part1()), Part2: strconv.Itoa(w.part2())}
}

func (d *day) part1() int {
	ids := strings.Split(d.input, ",")
	sum := 0

	for _, v := range ids {
		parts := strings.Split(v, "-")
		min := util.MustInt(parts[0])
		max := util.MustInt(parts[1])

		for i := min; i < max+1; i++ {
			if util.Mod(iLen(i), 2) != 0 {
				continue
			}

			iStr := strconv.Itoa(i)
			if iStr[:len(iStr)/2] == iStr[len(iStr)/2:] {
				sum += i
			}
		}
	}

	return sum
}

func (d *day) part2() int { return 0 }

func iLen(i int) int {
	if i == 0 {
		return 1
	}
	count := 0
	for i != 0 {
		i /= 10
		count++
	}
	return count
}
