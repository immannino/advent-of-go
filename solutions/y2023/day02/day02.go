package day02

import (
	"advent-of-code/internal/aoc"
	"fmt"
	"strconv"
	"strings"
)

func init() {
	aoc.Register(2023, 2, "Cube Conundrum", Solve)
}

type day struct {
	input    []string
	gameMap  map[string]map[string]int
	part1Req map[string]int
}

func Solve(in string) aoc.Answer {
	w := day{}
	input := in
	w.input = strings.Split(input, "\n")
	w.part1Req = map[string]int{
		"red":   12,
		"green": 13,
		"blue":  14,
	}

	w.parseInput()

	part1 := 0
	part2 := 0
	for i := 1; i <= 100; i++ {
		k := fmt.Sprintf("Game %d", i)
		v := w.gameMap[k]

		// Calculate winning hand
		if len(v) == 3 && v["red"] <= w.part1Req["red"] && v["green"] <= w.part1Req["green"] && v["blue"] <= w.part1Req["blue"] {
			gameParts := strings.Split(k, "Game ")
			num, _ := strconv.Atoi(gameParts[1])
			part1 += num
		}

		// Calculate power
		part2 += v["red"] * v["green"] * v["blue"]
	}

	return aoc.Answer{Part1: strconv.Itoa(part1), Part2: strconv.Itoa(part2)}
}

func (w *day) parseInput() {
	w.gameMap = make(map[string]map[string]int)

	for _, v := range w.input {
		game := strings.Split(v, ": ")
		w.gameMap[game[0]] = make(map[string]int)
		pulls := strings.SplitSeq(game[1], "; ")

		for g := range pulls {
			cubes := strings.SplitSeq(g, ", ")

			for c := range cubes {
				cubeParts := strings.Split(c, " ")
				cubeCount, _ := strconv.Atoi(cubeParts[0])
				if _, ok := w.gameMap[game[0]][cubeParts[1]]; !ok {
					w.gameMap[game[0]][cubeParts[1]] = cubeCount
				} else {
					if cubeCount > w.gameMap[game[0]][cubeParts[1]] {
						w.gameMap[game[0]][cubeParts[1]] = cubeCount
					}
				}
			}
		}
	}
}
