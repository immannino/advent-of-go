package day01

import (
	"advent-of-code/internal/aoc"
	"strconv"
)

func init() {
	aoc.Register(2015, 1, "Not Quite Lisp", Solve)
}

func Solve(in string) aoc.Answer {
	data := in

	floor := 0
	input := []rune(data)
	position := 1
	hasMatch := false

	for _, e := range input {
		if e == '(' {
			floor += 1
		} else {
			floor -= 1
		}

		if !hasMatch && floor == -1 {
			hasMatch = true
		}

		if !hasMatch {
			position += 1
		}
	}

	return aoc.Answer{
		Part1: strconv.Itoa(floor),
		Part2: strconv.Itoa(position),
	}
}
