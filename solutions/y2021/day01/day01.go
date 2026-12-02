package day01

import (
	"advent-of-code/internal/aoc"
	"strconv"
	"strings"
)

func init() {
	aoc.Register(2021, 1, "Sonar Sweep", Solve)
}

func Solve(in string) aoc.Answer {
	data := in
	rows := strings.Split(data, "\n")
	part1 := -1
	previous := 0

	// part 1
	for _, v := range rows {
		i, err := strconv.Atoi(v)

		if err != nil {
			panic(err)
		}

		if i > previous {
			part1 += 1
		}

		previous = i
	}

	part2 := -1
	previous = 0

	for i := 0; i < len(rows)-2; i++ {
		m := getTMSWSum(i, rows)

		if m > previous {
			part2 += 1
		}

		previous = m
	}

	return aoc.Answer{
		Part1: strconv.Itoa(part1),
		Part2: strconv.Itoa(part2),
	}
}

func getTMSWSum(start int, rows []string) int {
	sum := 0

	for i := start; i < start+3; i++ {
		num, err := strconv.Atoi(rows[i])

		if err != nil {
			panic(err)
		}

		sum += num
	}

	return sum
}
