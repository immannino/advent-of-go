package day03

import (
	"advent-of-code/internal/aoc"
	"strconv"
	"strings"
)

func init() {
	aoc.Register(2023, 3, "Gear Ratios", Solve)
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

	adjacentNums := []string{}
	for y, l := range w.input {
		// a map of num chars & isAdjacentToSymbol
		currNumAdjacencies := make(map[string]bool)
		currNum := ""
		for x, c := range l {
			key := strconv.Itoa(x) + string(c)
			if c >= 48 && c <= 57 {
				currNum += string(c)
				if _, ok := currNumAdjacencies[key]; !ok {
					currNumAdjacencies[key] = false
				}

				if w.isAdjacentToSymbol(x, y, len(l)) {
					currNumAdjacencies[key] = true
				}

				continue
			}

			// We only get here at the end of a cycle
			if len(currNum) > 0 {
				if w.hasAdjacenies(currNumAdjacencies) {
					adjacentNums = append(adjacentNums, currNum)
				}

				currNum = ""
				currNumAdjacencies = make(map[string]bool)
			}
		}
	}

	for _, v := range adjacentNums {
		num, _ := strconv.Atoi(v)
		w.part1 += num
	}

	return aoc.Answer{Part1: strconv.Itoa(w.part1)}
}

func (w *day) hasAdjacenies(m map[string]bool) bool {
	for _, v := range m {
		if v {
			return true
		}
	}

	return false
}

func (w *day) isAdjacentToSymbol(x, y, lineLen int) bool {
	// Top
	if y > 0 && w.isSymbol(rune(w.input[y-1][x])) {
		return true
	}

	// Bottom
	if y < (len(w.input)-1) && w.isSymbol(rune(w.input[y+1][x])) {
		return true
	}

	// Left
	if x > 0 && w.isSymbol(rune(w.input[y][x-1])) {
		return true
	}

	// Right
	if x < (lineLen-1) && w.isSymbol(rune(w.input[y][x+1])) {
		return true
	}

	// Top Right
	if (y > 0) && (x < (lineLen - 1)) && w.isSymbol(rune(w.input[y-1][x+1])) {
		return true
	}

	// Top Left
	if (y > 0) && (x > 0) && w.isSymbol(rune(w.input[y-1][x-1])) {
		return true
	}

	if y < (len(w.input)-1) && x < (lineLen-1) && w.isSymbol(rune(w.input[y+1][x+1])) {
		return true
	}

	if y < (len(w.input)-1) && x > 0 && w.isSymbol(rune(w.input[y+1][x-1])) {
		return true
	}

	return false

}

func (w *day) isSymbol(c rune) bool {
	// check . or 0-9
	if c == 46 || (c >= 48 && c <= 57) {
		return false
	}

	return true
}
