package cmd

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"advent-of-code/internal/aoc"
	"advent-of-code/internal/input"
	"advent-of-code/internal/ui"

	"github.com/urfave/cli/v3"
)

var fetchCmd = &cli.Command{
	Name:      "fetch",
	Usage:     "Download puzzle inputs, puzzle text (Markdown) and optional examples from adventofcode.com",
	ArgsUsage: "[year] [day]",
	Description: `Needs your session cookie in AOC_SESSION, ./.aoc_session or ~/.config/aoc/session
(copy the "session" cookie from your browser while logged in to adventofcode.com).

With no arguments: today's puzzle during December, otherwise every registered day of
the latest year. Existing files are never overwritten unless --force.

The puzzle text is saved to puzzles/<year>/day<N>.md (gitignored) and refreshed on
every fetch, so after solving part one just run "aoc fetch" again to pick up part
two (inputs are not re-downloaded). Read it with "aoc puzzle".`,
	Flags: append([]cli.Flag{
		&cli.BoolFlag{Name: "examples", Aliases: []string{"e"}, Usage: "also scrape the first example from the puzzle page into examples/ (check it by eye!)"},
		&cli.BoolFlag{Name: "force", Aliases: []string{"f"}, Usage: "overwrite files that already exist"},
	}, targetFlags()...),
	Action: func(ctx context.Context, c *cli.Command) error {
		t, err := parseTarget(c)
		if err != nil {
			return err
		}
		days, err := fetchDays(t)
		if err != nil {
			return err
		}
		client, err := input.NewClient()
		if err != nil {
			return err
		}
		bad := 0
		for i, d := range days {
			if i > 0 {
				time.Sleep(500 * time.Millisecond) // be polite to adventofcode.com
			}
			if !input.Unlocked(d.year, d.day) {
				ui.Warnf("%d day %d is not unlocked yet", d.year, d.day)
				continue
			}
			got, err := client.FetchInput(d.year, d.day, c.Bool("force"))
			switch {
			case err != nil:
				ui.Errorf("%d day %d: %v", d.year, d.day, err)
				bad++
			case got:
				ui.Successf("%d day %d: input downloaded", d.year, d.day)
			default:
				ui.Infof("%d day %d: input already present (use --force to re-download)", d.year, d.day)
			}
			if err := fetchPuzzleFiles(client, d.year, d.day, c.Bool("force"), c.Bool("examples")); err != nil {
				ui.Errorf("%d day %d puzzle: %v", d.year, d.day, err)
				bad++
			}
		}
		if bad > 0 {
			return exitError{}
		}
		return nil
	},
}

type yearDay struct{ year, day int }

// fetchDays resolves the target to concrete (year, day) pairs.
func fetchDays(t target) ([]yearDay, error) {
	switch {
	case t.day != 0:
		return []yearDay{{t.year, t.day}}, nil
	case t.year == 0 && time.Now().Month() == time.December && time.Now().Day() <= 25:
		return []yearDay{{time.Now().Year(), time.Now().Day()}}, nil
	}
	year := t.year
	if year == 0 {
		ys := aoc.Years()
		if len(ys) == 0 {
			return nil, errors.New("nothing registered; pass a year and day")
		}
		year = ys[len(ys)-1]
	}
	var out []yearDay
	for d := 1; d <= 25; d++ {
		if _, ok := aoc.Get(year, d); ok {
			out = append(out, yearDay{year, d})
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no registered days for %d; pass a day too", year)
	}
	return out, nil
}

// fetchPuzzleFiles downloads the puzzle page once and refreshes the saved
// Markdown text (it is a cache of a page that changes as you solve it, so it
// is always rewritten) and, when examples is set, saves a best-guess example.
func fetchPuzzleFiles(c *input.Client, year, day int, force, examples bool) error {
	mdPath, err := input.PuzzlePath(year, day)
	if err != nil {
		return err
	}
	p, err := c.FetchPuzzle(year, day)
	if err != nil {
		return err
	}
	if p.Markdown == "" {
		ui.Warnf("%d day %d: no puzzle text found on the page", year, day)
	} else {
		old, _ := os.ReadFile(mdPath)
		switch {
		case string(old) == p.Markdown:
			ui.Debugf("%d day %d: puzzle text unchanged", year, day)
		default:
			if _, err := input.Write(mdPath, p.Markdown, true); err != nil {
				return err
			}
			verb := "saved"
			if len(old) > 0 {
				verb = "updated"
			}
			ui.Successf("%d day %d: puzzle text %s (puzzles/%d/day%d.md)", year, day, verb, year, day)
		}
	}
	if !examples {
		return nil
	}
	if p.Example == "" {
		ui.Warnf("%d day %d: no example block found on the puzzle page", year, day)
		return nil
	}
	path, err := input.ExamplePath(year, day, 1)
	if err != nil {
		return err
	}
	wrote, err := input.Write(path, p.Example, force)
	if wrote {
		ui.Successf("%d day %d: example saved to %s (best guess — verify it)", year, day, path)
	}
	return err
}
