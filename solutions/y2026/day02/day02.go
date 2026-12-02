package day02

import (
	"fmt"
	"strconv"

	"advent-of-code/internal/aoc"
)

func init() {
	aoc.Register(2026, 2, "Fulminating Farmland", Solve)
}

// day holds the parsed input so both parts can share it.
type day struct {
	input string
}

var key = "roygbv"

// Solve solves 2026 day 2: TODO.
// Return "" for a part that is not solved yet; it shows as "–" and is not tested.
func Solve(in string) aoc.Answer {
	d := day{input: in}
	// examples := []string{
	// 	"roygbv", "vbgyor", "vvvvvv",
	// }

	// for _, v := range examples {
	// 	d.input = v
	// 	fmt.Println(v, d.part1())
	// }

	return aoc.Answer{Part1: d.part1(), Part2: d.part2()}
}

// Part 1 is a modulus problem.
// given the sequence "roygbv" and a cursor
// starting on "r", each char of the input string is a modulus
// based on location.
func (d *day) part1() string {
	modulo := len(key)
	cursor := "r"
	steps := 0

	for _, v := range d.input {
		next := moduloKey(string(v))
		curr := moduloKey(cursor)

		if curr < next {
			steps += (next - curr)
		} else if string(v) == cursor {
			steps += modulo
		} else {
			steps += (modulo - curr) + next
		}

		cursor = string(v)
	}

	fmt.Println(steps)

	return strconv.Itoa(steps)
}

func moduloKey(s string) int {
	switch s {

	case "r":
		return 0
	case "o":
		return 1
	case "y":
		return 2
	case "g":
		return 3
	case "b":
		return 4
	case "v":
		return 5
	}
	return -1
}
func (d *day) part2() string { return "" }
