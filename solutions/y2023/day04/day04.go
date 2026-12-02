package day04

import (
	"advent-of-code/internal/aoc"
	"math"
	"strconv"
	"strings"
)

func init() {
	aoc.Register(2023, 4, "Scratchcards", Solve)
}

type day struct {
	input []string
	part1 int
	part2 int
}

func Solve(in string) aoc.Answer {
	w := day{}
	input := in
	w.input = strings.Split(input, "\n")
	w.part1 = 0
	w.part2 = 0

	gameCount := make(map[string]int)

	for i, line := range w.input {
		gameParts := strings.Split(line, ": ")
		if _, ok := gameCount[strconv.Itoa(i)]; !ok {
			// first game starts as 1
			gameCount[strconv.Itoa(i)] = 1
		} else {
			// additional games append
			gameCount[strconv.Itoa(i)] += 1
		}

		numberParts := strings.Split(gameParts[1], " | ")
		winning := strings.Split(numberParts[0], " ")
		elfNumbers := strings.Split(numberParts[1], " ")
		winCount := 0
		for _, g := range winning {
			if g == "" || g == " " {
				continue
			}
			for _, e := range elfNumbers {
				if e == "" || e == " " {
					continue
				}
				if g == e {
					if winCount == 0 {
						winCount = 1
					} else {
						winCount += 1
					}
				}
			}
		}

		if winCount > 0 {
			w.part1 += int(math.Exp2(float64(winCount) - 1))
		}

		for g := 1; g <= winCount; g++ {
			if _, ok := gameCount[strconv.Itoa(g+i)]; !ok {
				gameCount[strconv.Itoa(g+i)] = (1 * gameCount[strconv.Itoa(i)])
			} else {
				gameCount[strconv.Itoa(g+i)] += (1 * gameCount[strconv.Itoa(i)])
			}
		}
	}

	for _, g := range gameCount {
		w.part2 += g
	}

	return aoc.Answer{Part1: strconv.Itoa(w.part1), Part2: strconv.Itoa(w.part2)}
}
