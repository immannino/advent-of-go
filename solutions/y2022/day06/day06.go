package day06

import (
	"advent-of-code/internal/aoc"
	"strconv"
)

func init() {
	aoc.Register(2022, 6, "Tuning Trouble", Solve)
}

func Solve(in string) aoc.Answer {
	input := in
	part1 := findDay62022(input, 4)
	part2 := findDay62022(input, 14)

	return aoc.Answer{
		Part1: strconv.Itoa(part1),
		Part2: strconv.Itoa(part2),
	}
}

func findDay62022(input string, coef int) int {
	for i := range input {
		next := input[i : i+coef]
		has := make(map[rune]bool)
		fail := false

		for _, v := range next {
			if _, ok := has[v]; ok {
				fail = true
				break
			}

			has[v] = true
		}

		if !fail {
			return i + coef
		}
	}

	return 0
}
