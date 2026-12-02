package cmd

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"time"

	"advent-of-code/internal/aoc"
	"advent-of-code/internal/input"
	"advent-of-code/internal/ui"

	"github.com/urfave/cli/v3"
)

var puzzleCmd = &cli.Command{
	Name:      "puzzle",
	Usage:     "Show a day's puzzle text, rendered with mdpp",
	ArgsUsage: "[year] [day]",
	Description: `Prints puzzles/<year>/day<N>.md through mdpp (github.com/immannino/mdpp),
downloading it first if it is not on disk yet. Without mdpp on PATH the raw Markdown is printed.

With no arguments: today's puzzle during December, otherwise the latest registered day.
Part two only shows up after you solve part one; use --refresh to re-download.`,
	Flags: append([]cli.Flag{
		&cli.BoolFlag{Name: "refresh", Aliases: []string{"r"}, Usage: "re-download the puzzle text first (to pick up part two)"},
		&cli.BoolFlag{Name: "raw", Usage: "print the Markdown instead of rendering it with mdpp"},
		&cli.BoolFlag{Name: "pager", Aliases: []string{"p"}, Usage: "view in a pager (mdpp -p)"},
	}, targetFlags()...),
	Action: func(ctx context.Context, c *cli.Command) error {
		t, err := parseTarget(c)
		if err != nil {
			return err
		}
		y, d, err := resolveDay(t)
		if err != nil {
			return err
		}
		path, err := ensurePuzzle(y, d, c.Bool("refresh"))
		if err != nil {
			return err
		}
		return render(path, c.Bool("raw"), c.Bool("pager"))
	},
}

// resolveDay turns a target into one concrete (year, day).
func resolveDay(t target) (year, day int, err error) {
	if t.day != 0 {
		return t.year, t.day, nil
	}
	now := time.Now()
	if t.year == 0 && now.Month() == time.December && now.Day() <= 25 {
		return now.Year(), now.Day(), nil
	}
	year = t.year
	if year == 0 {
		ys := aoc.Years()
		if len(ys) == 0 {
			return 0, 0, errors.New("nothing registered; pass a year and day")
		}
		year = ys[len(ys)-1]
	}
	days := aoc.Days(year)
	if len(days) == 0 {
		return 0, 0, fmt.Errorf("no registered days for %d; pass a day too", year)
	}
	return year, days[len(days)-1].Day, nil
}

// ensurePuzzle returns the path of the puzzle Markdown, downloading it when
// it is missing (or refresh is set).
func ensurePuzzle(year, day int, refresh bool) (string, error) {
	path, err := input.PuzzlePath(year, day)
	if err != nil {
		return "", err
	}
	if _, err := os.Stat(path); err == nil && !refresh {
		return path, nil
	}
	client, err := input.NewClient()
	if err != nil {
		return "", fmt.Errorf("puzzle not downloaded yet: %w", err)
	}
	p, err := client.FetchPuzzle(year, day)
	if err != nil {
		return "", err
	}
	if p.Markdown == "" {
		return "", fmt.Errorf("no puzzle text found for %d day %d", year, day)
	}
	if _, err := input.Write(path, p.Markdown, true); err != nil {
		return "", err
	}
	ui.Debugf("saved %s", path)
	return path, nil
}

// render pipes the Markdown file through mdpp, or prints it raw.
func render(path string, raw, pager bool) error {
	bin, err := exec.LookPath("mdpp")
	if raw || err != nil {
		if !raw {
			ui.Warnf("mdpp not found on PATH (git clone https://github.com/immannino/mdpp && go install .); printing raw Markdown")
		}
		b, rerr := os.ReadFile(path)
		if rerr != nil {
			return rerr
		}
		_, werr := os.Stdout.Write(b)
		return werr
	}
	args := []string{}
	if pager {
		args = append(args, "-p")
	}
	cmd := exec.Command(bin, append(args, path)...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	return cmd.Run()
}
