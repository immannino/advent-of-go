// Package report turns solution results into the things people read: console
// output (via ui), the README and the static GitHub Pages site.
package report

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"time"

	"advent-of-code/internal/aoc"
	"advent-of-code/internal/input"
)

// Source says where an entry's numbers came from.
type Source string

const (
	SourceLive    Source = "live"    // computed just now from a real input
	SourceSaved   Source = "saved"   // read from answers.json (no input available)
	SourceMissing Source = "missing" // no input and no saved answer
)

type Status string

const (
	StatusSolved  Status = "solved"
	StatusPartial Status = "partial"
	StatusTodo    Status = "todo"
	StatusError   Status = "error"
)

// Entry is one puzzle row.
type Entry struct {
	aoc.Result
	Source Source `json:"source"`
}

// Status classifies the entry. An answer of "0" is treated as "not solved":
// several unfinished parts in this repo return 0.
func (e Entry) Status() Status {
	if e.Err != "" {
		return StatusError
	}
	n := Stars([]Entry{e})
	switch n {
	case 2:
		return StatusSolved
	case 1:
		return StatusPartial
	}
	return StatusTodo
}

// Answered reports whether a part holds a real answer ("" and "0" mean unsolved).
func Answered(s string) bool { return s != "" && s != "0" }

// Stars counts earned stars (answered parts) across entries.
func Stars(es []Entry) int {
	n := 0
	for _, e := range es {
		if e.Err != "" {
			continue
		}
		if Answered(e.Part1) {
			n++
		}
		if Answered(e.Part2) {
			n++
		}
	}
	return n
}

// MaxStars is the number of stars available in a year: 50 (25 days x 2) through
// 2024; from 2025 the event runs 12 days, so 24.
func MaxStars(year int) int {
	if year >= 2025 {
		return 24
	}
	return 50
}

// Totals sums live durations.
func Totals(es []Entry) time.Duration {
	var d time.Duration
	for _, e := range es {
		if e.Source == SourceLive {
			d += e.Duration
		}
	}
	return d
}

// ---------------------------------------------------------------- answers.json

// Answers maps year -> day -> known-good answers. It doubles as the regression
// oracle for tests and as the fallback when a real input is not available.
type Answers map[string]map[string]aoc.Answer

const answersFile = "answers.json"

func answersPath() (string, error) {
	root, err := input.Root()
	if err != nil {
		return "", err
	}
	return filepath.Join(root, answersFile), nil
}

// LoadAnswers reads answers.json (an absent file is an empty set).
func LoadAnswers() (Answers, error) {
	p, err := answersPath()
	if err != nil {
		return nil, err
	}
	b, err := os.ReadFile(p)
	if errors.Is(err, os.ErrNotExist) {
		return Answers{}, nil
	}
	if err != nil {
		return nil, err
	}
	a := Answers{}
	if err := json.Unmarshal(b, &a); err != nil {
		return nil, fmt.Errorf("%s: %w", p, err)
	}
	return a, nil
}

// Get returns the stored answer for a puzzle.
func (a Answers) Get(year, day int) (aoc.Answer, bool) {
	ans, ok := a[fmt.Sprint(year)][fmt.Sprint(day)]
	return ans, ok
}

// Set stores answered (non-empty, non-zero) parts, keeping old values for
// parts that are not answered now.
func (a Answers) Set(year, day int, n aoc.Answer) {
	y, d := fmt.Sprint(year), fmt.Sprint(day)
	if a[y] == nil {
		a[y] = map[string]aoc.Answer{}
	}
	cur := a[y][d]
	if Answered(n.Part1) {
		cur.Part1 = n.Part1
	}
	if Answered(n.Part2) {
		cur.Part2 = n.Part2
	}
	a[y][d] = cur
}

// Save writes answers.json with stable ordering (encoding/json sorts keys).
func (a Answers) Save() error {
	p, err := answersPath()
	if err != nil {
		return err
	}
	b, err := json.MarshalIndent(a, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(p, append(b, '\n'), 0o644)
}

// ---------------------------------------------------------------- running

// Options controls Run.
type Options struct {
	Example bool      // run against examples/ instead of inputs/
	Repeat  int       // run each solution N times, report the median time
	Fetch   FetchFunc // optional: called when a real input is missing
	Answers Answers   // fallback for days without input
}

// FetchFunc tries to obtain a missing input.
type FetchFunc func(year, day int) error

// Run executes one solution according to opts.
func Run(s aoc.Solution, opts Options) Entry {
	var in string
	var err error
	if opts.Example {
		in, err = input.LoadExample(s.Year, s.Day, 1)
	} else {
		in, err = input.Load(s.Year, s.Day)
		if errors.Is(err, input.ErrNotFound) && opts.Fetch != nil {
			if ferr := opts.Fetch(s.Year, s.Day); ferr == nil {
				in, err = input.Load(s.Year, s.Day)
			}
		}
	}
	if err != nil {
		e := Entry{Result: aoc.Result{Year: s.Year, Day: s.Day, Title: s.Title}, Source: SourceMissing}
		if !errors.Is(err, input.ErrNotFound) {
			e.Err = err.Error()
		} else if saved, ok := opts.Answers.Get(s.Year, s.Day); ok && !opts.Example {
			e.Part1, e.Part2, e.Source = saved.Part1, saved.Part2, SourceSaved
		}
		return e
	}

	res := aoc.Execute(s, in)
	if res.Err == "" && opts.Example {
		// A part-2 specific example gets its own run for part 2.
		if p2, perr := input.LoadExample(s.Year, s.Day, 2); perr == nil && p2 != in {
			r2 := aoc.Execute(s, p2)
			res.Part2, res.Duration = r2.Part2, res.Duration+r2.Duration
			if r2.Err != "" {
				res.Err = r2.Err
			}
		}
	}
	if opts.Repeat > 1 && res.Err == "" {
		ds := []time.Duration{res.Duration}
		for i := 1; i < opts.Repeat; i++ {
			ds = append(ds, aoc.Execute(s, in).Duration)
		}
		slices.Sort(ds)
		res.Duration = ds[len(ds)/2]
	}
	return Entry{Result: res, Source: SourceLive}
}
