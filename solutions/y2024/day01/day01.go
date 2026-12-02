package day01

import (
	"advent-of-code/internal/aoc"
	"slices"
	"strconv"
	"strings"
)

func init() {
	aoc.Register(2024, 1, "Historian Hysteria", Solve)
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
	rows := strings.Split(w.input, "\n")

	left := make([]int, len(rows))
	right := make([]int, len(rows))

	for i, r := range rows {
		parts := strings.Split(r, "   ")
		left[i], _ = strconv.Atoi(parts[0])
		right[i], _ = strconv.Atoi(parts[1])
	}

	slices.Sort(left)
	slices.Sort(right)

	sum := 0

	for i := 0; i < len(left); i++ {
		if left[i] > right[i] {
			sum += left[i] - right[i]
		} else {
			sum += right[i] - left[i]
		}
	}

	return sum
}

func (w *day) part2() int {
	rows := strings.Split(w.input, "\n")

	left := make([]int, len(rows))
	right := make(map[int]int)

	for i, r := range rows {
		parts := strings.Split(r, "   ")
		left[i], _ = strconv.Atoi(parts[0])
		r, _ := strconv.Atoi(parts[1])
		if _, ok := right[r]; ok {
			right[r] += 1
		} else {
			right[r] = 1
		}
	}

	sum := 0

	for _, v := range left {
		if _, ok := right[v]; ok {
			sum += (v * right[v])
		}
	}

	return sum
}
