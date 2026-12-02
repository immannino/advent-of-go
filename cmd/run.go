package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"advent-of-code/internal/aoc"
	"advent-of-code/internal/input"
	"advent-of-code/internal/report"
	"advent-of-code/internal/ui"

	"github.com/urfave/cli/v3"
)

var runCmd = &cli.Command{
	Name:      "run",
	Usage:     "Run solutions (all, one year, or one day)",
	ArgsUsage: "[year] [day]",
	Flags: append([]cli.Flag{
		&cli.BoolFlag{Name: "example", Aliases: []string{"e"}, Usage: "use examples/ instead of your real input"},
		&cli.IntFlag{Name: "repeat", Aliases: []string{"n"}, Value: 1, Usage: "run N times and report the median time"},
		&cli.BoolFlag{Name: "no-fetch", Usage: "do not download missing inputs"},
		&cli.BoolFlag{Name: "accept", Usage: "record the answers in answers.json (used by tests)"},
		&cli.StringFlag{Name: "json", Usage: "also write results to this file"},
	}, targetFlags()...),
	Action: func(ctx context.Context, c *cli.Command) error {
		t, err := parseTarget(c)
		if err != nil {
			return err
		}
		sols, err := selectSolutions(t)
		if err != nil {
			return err
		}
		answers, err := report.LoadAnswers()
		if err != nil {
			return err
		}
		opts := report.Options{
			Example: c.Bool("example"),
			Repeat:  c.Int("repeat"),
			Answers: answers,
		}
		if !c.Bool("no-fetch") && !opts.Example {
			opts.Fetch = lazyFetcher()
		}

		var all []report.Entry
		failed := false
		for _, y := range groupYears(sols) {
			var entries []report.Entry
			for _, s := range y.sols {
				ui.Debugf("running %d day %d", s.Year, s.Day)
				e := report.Run(s, opts)
				entries = append(entries, e)
				failed = failed || e.Err != ""
				if !opts.Example {
					compare(e, answers, c.Bool("accept"))
				}
			}
			ui.Year(y.year, entries)
			all = append(all, entries...)
		}

		if c.Bool("accept") {
			if err := answers.Save(); err != nil {
				return err
			}
			ui.Successf("recorded answers in answers.json")
		}
		if p := c.String("json"); p != "" {
			b, _ := json.MarshalIndent(all, "", "  ")
			if err := os.WriteFile(p, b, 0o644); err != nil {
				return err
			}
			ui.Infof("wrote %s", p)
		}
		if failed {
			return exitError{}
		}
		return nil
	},
}

// compare warns when a live answer disagrees with answers.json, or records it.
func compare(e report.Entry, answers report.Answers, accept bool) {
	if e.Source != report.SourceLive || e.Err != "" {
		return
	}
	if accept {
		answers.Set(e.Year, e.Day, aoc.Answer{Part1: e.Part1, Part2: e.Part2})
		return
	}
	want, ok := answers.Get(e.Year, e.Day)
	if !ok {
		return
	}
	if want.Part1 != "" && e.Part1 != want.Part1 {
		ui.Warnf("%d day %d part 1 is %q but answers.json has %q", e.Year, e.Day, e.Part1, want.Part1)
	}
	if want.Part2 != "" && e.Part2 != want.Part2 {
		ui.Warnf("%d day %d part 2 is %q but answers.json has %q", e.Year, e.Day, e.Part2, want.Part2)
	}
}

type yearSols struct {
	year int
	sols []aoc.Solution
}

func groupYears(sols []aoc.Solution) []yearSols {
	var out []yearSols
	for _, s := range sols {
		if len(out) == 0 || out[len(out)-1].year != s.Year {
			out = append(out, yearSols{year: s.Year})
		}
		out[len(out)-1].sols = append(out[len(out)-1].sols, s)
	}
	return out
}

// selectSolutions resolves a target against the registry.
func selectSolutions(t target) ([]aoc.Solution, error) {
	var out []aoc.Solution
	for _, y := range aoc.Years() {
		if t.year != 0 && y != t.year {
			continue
		}
		for _, s := range aoc.Days(y) {
			if t.day == 0 || s.Day == t.day {
				out = append(out, s)
			}
		}
	}
	if len(out) == 0 {
		switch {
		case t.day != 0:
			return nil, fmt.Errorf("no solution registered for %d day %d (create it with: go run . new %d %d)", t.year, t.day, t.year, t.day)
		case t.year != 0:
			return nil, fmt.Errorf("no solutions registered for %d (create one with: go run . new %d 1)", t.year, t.year)
		}
		return nil, fmt.Errorf("no solutions registered")
	}
	return out, nil
}

// lazyFetcher builds the AoC client on first use, warning once if there is no
// session cookie, and downloads missing inputs.
func lazyFetcher() report.FetchFunc {
	var client *input.Client
	var clientErr error
	tried := false
	return func(year, day int) error {
		if !tried {
			tried = true
			client, clientErr = input.NewClient()
			if clientErr != nil {
				ui.Warnf("cannot download missing inputs: %v", clientErr)
			}
		}
		if clientErr != nil {
			return clientErr
		}
		if !input.Unlocked(year, day) {
			return fmt.Errorf("not unlocked")
		}
		ui.Infof("downloading input for %d day %d", year, day)
		_, err := client.FetchInput(year, day, false)
		if err != nil {
			ui.Warnf("%d day %d: %v", year, day, err)
		}
		return err
	}
}
