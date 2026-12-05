// Package aoctest is the test harness for solutions.
//
// In a day package (e.g. solutions/y2025/day03/day03_test.go):
//
//	func TestExample(t *testing.T) {
//		aoctest.Example(t, 2025, 3, aoc.Answer{Part1: "357", Part2: "3121910778619"})
//	}
//
// For ad-hoc cases, pass a literal input (no files needed):
//
//	aoctest.Inline(t, 2025, 3, "987\n123\n", aoc.Answer{Part1: "42"})
//
// Example reads examples/2025/day3.txt (created by `aoc new` / `aoc fetch -e`).
// Real checks the solution against answers.json using the personal input and
// skips cleanly when the input has not been downloaded (e.g. in CI).
package aoctest

import (
	"errors"
	"strings"
	"testing"

	"advent-of-code/internal/aoc"
	"advent-of-code/internal/input"
	"advent-of-code/internal/report"
)

func solution(t testing.TB, year, day int) aoc.Solution {
	t.Helper()
	s, ok := aoc.Get(year, day)
	if !ok {
		t.Fatalf("no solution registered for %d day %d (is the package imported / init registered?)", year, day)
	}
	return s
}

func check(t testing.TB, label string, got, want aoc.Answer) {
	t.Helper()
	// An empty expected part means "don't check this part".
	if want.Part1 != "" && got.Part1 != want.Part1 {
		t.Errorf("%s part 1: got %q, want %q", label, got.Part1, want.Part1)
	}
	if want.Part2 != "" && got.Part2 != want.Part2 {
		t.Errorf("%s part 2: got %q, want %q", label, got.Part2, want.Part2)
	}
}

func run(t testing.TB, s aoc.Solution, in string) aoc.Answer {
	t.Helper()
	res := aoc.Execute(s, in)
	if res.Err != "" {
		t.Fatalf("%d day %d: %s", s.Year, s.Day, res.Err)
	}
	return aoc.Answer{Part1: res.Part1, Part2: res.Part2}
}

// Inline runs a solution against a literal input typed straight into the test,
// handy for scripting quick cases without creating files. It skips when in is
// blank, so an unfilled stub never fails. Leave a want part empty to skip it.
func Inline(t testing.TB, year, day int, in string, want aoc.Answer) {
	t.Helper()
	if strings.TrimSpace(in) == "" {
		t.Skip("no inline input provided")
	}
	check(t, "inline", run(t, solution(t, year, day), input.Normalize(in)), want)
}

// Example runs a solution against examples/<year>/day<N>.txt. If a
// day<N>_part2.txt exists it is used for part 2.
func Example(t testing.TB, year, day int, want aoc.Answer) {
	t.Helper()
	s := solution(t, year, day)
	in, err := input.LoadExample(year, day, 1)
	if err != nil {
		t.Fatalf("%v (create it, or run: go run . fetch -e %d %d)", err, year, day)
	}
	got := run(t, s, in)
	if in2, err := input.LoadExample(year, day, 2); err == nil && in2 != in {
		got.Part2 = run(t, s, in2).Part2
	}
	check(t, "example", got, want)
}

// Real checks the solution against the recorded answer for the real input.
// It skips when the input is missing or no answer has been recorded.
func Real(t testing.TB, year, day int) {
	t.Helper()
	s := solution(t, year, day)
	answers, err := report.LoadAnswers()
	if err != nil {
		t.Fatal(err)
	}
	want, ok := answers.Get(year, day)
	if !ok {
		t.Skipf("no recorded answer in answers.json (run: go run . run --accept %d %d)", year, day)
	}
	in, err := input.Load(year, day)
	if errors.Is(err, input.ErrNotFound) {
		t.Skipf("input not downloaded (run: go run . fetch %d %d)", year, day)
	} else if err != nil {
		t.Fatal(err)
	}
	check(t, "real input", run(t, s, in), want)
}
