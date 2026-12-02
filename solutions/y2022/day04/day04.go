package day04

import (
	"advent-of-code/internal/aoc"
	"fmt"
	"strconv"
	"strings"
)

func init() {
	aoc.Register(2022, 4, "Camp Cleanup", Solve)
}

func Solve(in string) aoc.Answer {
	var part1 int
	var part2 int
	input := in
	coords := strings.Split(input, "\n")

	for _, c := range coords {
		parts := strings.Split(c, ",")

		aStart, aEnd := parseDay42022(parts[0])
		bStart, bEnd := parseDay42022(parts[1])

		// Part 1 comparisons
		if bStart >= aStart && bEnd <= aEnd {
			part1 += 1
			continue
		}

		if aStart >= bStart && aEnd <= bEnd {
			part1 += 1
		}
	}

	for _, c := range coords {
		parts := strings.Split(c, ",")
		aStart, aEnd := parseDay42022(parts[0])
		bStart, bEnd := parseDay42022(parts[1])

		m := make(map[int]bool)

		for i := aStart; i <= aEnd; i++ {
			m[i] = true
		}

		for i := bStart; i <= bEnd; i++ {
			if _, exists := m[i]; exists {
				part2 += 1
				break
			}
		}
	}

	return aoc.Answer{
		Part1: strconv.Itoa(part1),
		Part2: strconv.Itoa(part2),
	}

}

func parseDay42022(s string) (int, int) {
	parts := strings.Split(s, "-")
	a, err := strconv.ParseInt(parts[0], 10, 32)
	if err != nil {
		panic(err)
	}

	b, err := strconv.ParseInt(parts[1], 10, 32)
	if err != nil {
		panic(err)
	}

	if s != fmt.Sprintf("%d-%d", a, b) {
		panic("parse error")
	}

	return int(a), int(b)
}
