package day06

import (
	"advent-of-code/internal/aoc"
	"strconv"
	"strings"
)

func init() {
	aoc.Register(2021, 6, "Lanternfish", Solve)
}

func Solve(in string) aoc.Answer {
	data := in
	fishes := make([]int, 9)

	for _, v := range strings.Split(data, ",") {
		n, err := strconv.Atoi(v)
		if err != nil {
			panic(err)
		}

		fishes[n] += 1
	}

	part1 := 0
	for day := 0; day < 256; day++ {
		tempFishes := make([]int, 9)

		if day == 80 {
			for k := range fishes {
				part1 += fishes[k]
			}
		}

		for k, v := range fishes {
			if k == 0 {
				tempFishes[6] += v
				tempFishes[8] += v
			} else {
				tempFishes[k-1] += v
			}
		}

		copy(fishes, tempFishes)
	}

	part2 := 0
	for _, v := range fishes {
		part2 += v
	}

	return aoc.Answer{
		Part1: strconv.Itoa(part1),
		Part2: strconv.Itoa(part2),
	}
}
