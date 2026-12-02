package day02

import (
	"advent-of-code/internal/aoc"
	"strconv"
	"strings"
)

func init() {
	aoc.Register(2024, 2, "Red-Nosed Reports", Solve)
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
	count := 0
	for r := range strings.SplitSeq(w.input, "\n") {
		if isSafe(levels(r)) {
			count++
		}
	}
	return count
}

// part2 also accepts a report that becomes safe after removing one level.
// (The earlier single-pass "fault" approach miscounted cases where the bad
// level was the first or second one; brute-forcing the removal is simple and
// obviously correct for report lengths this small.)
func (w *day) part2() int {
	count := 0
	for r := range strings.SplitSeq(w.input, "\n") {
		lv := levels(r)
		if isSafe(lv) {
			count++
			continue
		}
		for skip := range lv {
			rest := make([]int, 0, len(lv)-1)
			rest = append(rest, lv[:skip]...)
			rest = append(rest, lv[skip+1:]...)
			if isSafe(rest) {
				count++
				break
			}
		}
	}
	return count
}

func levels(row string) []int {
	fields := strings.Fields(row)
	out := make([]int, len(fields))
	for i, f := range fields {
		out[i] = toInt(f)
	}
	return out
}

// isSafe: strictly monotonic with every step between 1 and 3.
func isSafe(lv []int) bool {
	if len(lv) < 2 {
		return true
	}
	increasing := lv[1] > lv[0]
	for i := 1; i < len(lv); i++ {
		d := lv[i] - lv[i-1]
		if !increasing {
			d = -d
		}
		if d < 1 || d > 3 {
			return false
		}
	}
	return true
}

func toInt(e string) int {
	v, _ := strconv.Atoi(e)
	return v
}

func (w *day) isWithinRange(a, b int) bool {
	var s int

	if a > b {
		s = a - b
	} else {
		s = b - a
	}

	if s >= 1 && s <= 3 {
		return true
	}
	return false
}
