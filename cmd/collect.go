package cmd

import (
	"context"
	"os"
	"path/filepath"

	"advent-of-code/internal/aoc"
	"advent-of-code/internal/input"
	"advent-of-code/internal/report"
	"advent-of-code/internal/ui"

	"github.com/urfave/cli/v3"
)

// collectAll runs every solution that has an input and falls back to the
// recorded answers for the rest, so README and site builds work on machines
// (like CI) that only have some or none of the inputs.
func collectAll(live bool) ([]report.Entry, error) {
	answers, err := report.LoadAnswers()
	if err != nil {
		return nil, err
	}
	var out []report.Entry
	for _, y := range aoc.Years() {
		for _, s := range aoc.Days(y) {
			if !live || !input.Exists(s.Year, s.Day) {
				out = append(out, savedEntry(s, answers))
				continue
			}
			out = append(out, report.Run(s, report.Options{Answers: answers, Repeat: 3}))
		}
	}
	return out, nil
}

func savedEntry(s aoc.Solution, answers report.Answers) report.Entry {
	e := report.Entry{Result: aoc.Result{Year: s.Year, Day: s.Day, Title: s.Title}, Source: report.SourceMissing}
	if a, ok := answers.Get(s.Year, s.Day); ok {
		e.Part1, e.Part2, e.Source = a.Part1, a.Part2, report.SourceSaved
	}
	return e
}

var readmeCmd = &cli.Command{
	Name:  "readme",
	Usage: "Regenerate README.md with the results tables",
	Flags: []cli.Flag{&cli.BoolFlag{Name: "no-run", Usage: "do not run solutions; use answers.json only"}},
	Action: func(ctx context.Context, c *cli.Command) error {
		es, err := collectAll(!c.Bool("no-run"))
		if err != nil {
			return err
		}
		md, err := report.Readme(es)
		if err != nil {
			return err
		}
		root, err := input.Root()
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(root, "README.md"), []byte(md), 0o644); err != nil {
			return err
		}
		ui.Successf("README.md written (%d★)", report.Stars(es))
		return nil
	},
}

var siteCmd = &cli.Command{
	Name:  "site",
	Usage: "Build the static results site (GitHub Pages) into ./site",
	Flags: []cli.Flag{
		&cli.StringFlag{Name: "out", Value: "site", Usage: "output directory"},
		&cli.StringFlag{Name: "domain", Value: "aoc.mannino.dev", Usage: "custom domain written to CNAME ('' to skip)"},
		&cli.BoolFlag{Name: "no-run", Usage: "do not run solutions; use answers.json only"},
	},
	Action: func(ctx context.Context, c *cli.Command) error {
		es, err := collectAll(!c.Bool("no-run"))
		if err != nil {
			return err
		}
		root, err := input.Root()
		if err != nil {
			return err
		}
		out := c.String("out")
		if !filepath.IsAbs(out) {
			out = filepath.Join(root, out)
		}
		if err := report.Site(out, c.String("domain"), es, report.History(root, 40)); err != nil {
			return err
		}
		live := 0
		for _, e := range es {
			if e.Source == report.SourceLive {
				live++
			}
		}
		ui.Successf("site written to %s (%d★, %d/%d days run live)", out, report.Stars(es), live, len(es))
		return nil
	},
}

var listCmd = &cli.Command{
	Name:      "list",
	Usage:     "List registered puzzles and which inputs/examples are on disk",
	ArgsUsage: "[year]",
	Flags:     targetFlags(),
	Action: func(ctx context.Context, c *cli.Command) error {
		t, err := parseTarget(c)
		if err != nil {
			return err
		}
		sols, err := selectSolutions(t)
		if err != nil {
			return err
		}
		answers, _ := report.LoadAnswers()
		mark := func(b bool) string {
			if b {
				return "✓"
			}
			return "·"
		}
		for _, y := range groupYears(sols) {
			ui.Infof("%d", y.year)
			for _, s := range y.sols {
				ex := false
				if p, err := input.ExamplePath(s.Year, s.Day, 1); err == nil {
					_, serr := os.Stat(p)
					ex = serr == nil
				}
				_, rec := answers.Get(s.Year, s.Day)
				ui.Infof("  day %-2d input %s  example %s  answer %s  %s", s.Day, mark(input.Exists(s.Year, s.Day)), mark(ex), mark(rec), s.Title)
			}
		}
		return nil
	},
}
