package day03

import (
	"advent-of-code/internal/aoc"
	"strconv"
	"strings"
)

func init() {
	aoc.Register(2021, 3, "Binary Diagnostic", Solve)
}

func Solve(in string) aoc.Answer {
	data := in
	rows := strings.Split(data, "\n")
	var gammaStr strings.Builder   // Most common bit
	var epsilonStr strings.Builder // Inverse of Gamma
	counts := make([]int, len(rows[0]))

	for _, v := range rows {
		bits := strings.Split(v, "")

		for i, b := range bits {
			val, err := strconv.Atoi(b)
			if err != nil {
				panic(err)
			}
			counts[i] += val
		}
	}

	for _, v := range counts {
		if v >= (len(rows) / 2) {
			gammaStr.WriteString("1")
			epsilonStr.WriteString("0")
		} else {
			gammaStr.WriteString("0")
			epsilonStr.WriteString("1")
		}
	}

	gamma, _ := strconv.ParseInt(gammaStr.String(), 2, 64)
	epsilon, _ := strconv.ParseInt(epsilonStr.String(), 2, 64)
	part1 := gamma * epsilon

	oxyStr := filter(rows, "", true, 0, len(rows[0]))
	co2Str := filter(rows, "", false, 0, len(rows[0]))

	oxy, _ := strconv.ParseInt(oxyStr, 2, 64)
	co2, _ := strconv.ParseInt(co2Str, 2, 64)
	part2 := co2 * oxy

	return aoc.Answer{
		Part1: strconv.Itoa(int(part1)),
		Part2: strconv.Itoa(int(part2)),
	}
}

func filter(rows []string, str string, common bool, col int, rowSize int) string {
	nextRows := []string{}
	nextStr := str
	commonChar := ""
	charCount := 0
	size := len(rows)

	if size == 0 || col == rowSize {
		return str
	}

	if size == 1 && col < rowSize {
		return rows[0]
	}

	for _, v := range rows {
		val, _ := strconv.Atoi(string(v[col]))
		charCount += val
	}

	if charCount > (size/2) || charCount == (size/2) && size%2 == 0 {
		commonChar = "1"
	} else {
		commonChar = "0"
	}

	if commonChar == "1" {
		if common {
			nextStr += "1"
		} else {
			nextStr += "0"
		}
	} else {
		if common {
			nextStr += "0"
		} else {
			nextStr += "1"
		}
	}

	for _, v := range rows {
		if common {
			if commonChar == string(v[col]) {
				nextRows = append(nextRows, v)
			}
		} else {
			if commonChar != string(v[col]) {
				nextRows = append(nextRows, v)
			}
		}
	}

	return filter(nextRows, nextStr, common, col+1, rowSize)
}
