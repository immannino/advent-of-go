// Package aoc is the core of the repo: it holds the solution registry and the
// runner that executes a solution with timing and panic protection.
package aoc

import (
	"fmt"
	"sort"
	"time"
)

// Answer is what a solution returns. An empty part means "not solved yet".
type Answer struct {
	Part1 string `json:"part1"`
	Part2 string `json:"part2"`
}

// Func solves one puzzle from its (normalised) input text.
type Func func(input string) Answer

// Solution is a registered puzzle.
type Solution struct {
	Year, Day int
	Title     string
	Run       Func
}

var registry = map[int]map[int]Solution{}

// Register adds a solution. Year packages call it from init().
// It panics on duplicates so copy/paste mistakes are caught at startup.
func Register(year, day int, title string, run Func) {
	if registry[year] == nil {
		registry[year] = map[int]Solution{}
	}
	if _, dup := registry[year][day]; dup {
		panic(fmt.Sprintf("aoc: duplicate solution for %d day %d", year, day))
	}
	registry[year][day] = Solution{Year: year, Day: day, Title: title, Run: run}
}

// Years returns registered years, ascending.
func Years() []int {
	ys := make([]int, 0, len(registry))
	for y := range registry {
		ys = append(ys, y)
	}
	sort.Ints(ys)
	return ys
}

// Days returns the solutions of a year, ordered by day.
func Days(year int) []Solution {
	var out []Solution
	for _, s := range registry[year] {
		out = append(out, s)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Day < out[j].Day })
	return out
}

// Get finds one solution.
func Get(year, day int) (Solution, bool) {
	s, ok := registry[year][day]
	return s, ok
}

// Result is the outcome of running one solution.
type Result struct {
	Year     int           `json:"year"`
	Day      int           `json:"day"`
	Title    string        `json:"title"`
	Part1    string        `json:"part1"`
	Part2    string        `json:"part2"`
	Duration time.Duration `json:"duration_ns"`
	Err      string        `json:"error,omitempty"`
}

// Solved reports whether both parts produced an answer.
func (r Result) Solved() bool { return r.Err == "" && r.Part1 != "" && r.Part2 != "" }

// Execute runs a solution, timing it and turning a panic into an error so a
// single broken day cannot take down a whole run.
func Execute(s Solution, input string) (res Result) {
	res = Result{Year: s.Year, Day: s.Day, Title: s.Title}
	start := time.Now()
	defer func() {
		res.Duration = time.Since(start)
		if r := recover(); r != nil {
			res.Err = fmt.Sprintf("panic: %v", r)
		}
	}()
	a := s.Run(input)
	res.Part1, res.Part2 = a.Part1, a.Part2
	return res
}
