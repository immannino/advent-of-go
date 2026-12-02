// Package cmd is the `aoc` command line interface.
package cmd

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"advent-of-code/internal/ui"
	_ "advent-of-code/solutions" // registers every puzzle

	"github.com/urfave/cli/v3"
)

// Execute runs the CLI and returns the process exit code.
func Execute(args []string) int {
	app := &cli.Command{
		Name:    "aoc",
		Usage:   "Advent of Code runner: solve, fetch, scaffold and publish",
		Version: "2.0",
		Flags: []cli.Flag{
			&cli.BoolFlag{Name: "verbose", Sources: cli.EnvVars("AOC_VERBOSE"), Usage: "debug logging (before the command: aoc --verbose run)"},
		},
		Before: func(ctx context.Context, c *cli.Command) (context.Context, error) {
			ui.Verbose = c.Bool("verbose")
			return ctx, nil
		},
		Commands: []*cli.Command{runCmd, fetchCmd, puzzleCmd, tmuxCmd, newCmd, listCmd, readmeCmd, siteCmd},
		// Bare `aoc` shows help. (It used to run every solution, which is now `aoc run`.)
		Action: func(ctx context.Context, c *cli.Command) error { return cli.ShowAppHelp(c) },
	}
	if err := app.Run(context.Background(), args); err != nil {
		if _, silent := err.(exitError); !silent {
			ui.Errorf("%v", err)
		}
		return 1
	}
	return 0
}

// exitError signals a non-zero exit whose message was already printed.
type exitError struct{}

func (exitError) Error() string { return "failed" }

// ----------------------------------------------------------------- targets

type target struct {
	year, day int // 0 means "all"
}

// defaultYear is the AoC year in progress: this year from December on,
// otherwise the most recent December.
func defaultYear() int {
	now := time.Now()
	if now.Month() == time.December {
		return now.Year()
	}
	return now.Year() - 1
}

// parseTarget reads `[year] [day]` positionals, with -y/-d as alternatives.
func parseTarget(c *cli.Command) (target, error) {
	var t target
	nums := []int{}
	for _, a := range c.Args().Slice() {
		n, err := strconv.Atoi(a)
		if err != nil {
			return t, fmt.Errorf("expected a year or day number, got %q", a)
		}
		nums = append(nums, n)
	}
	if len(nums) > 2 {
		return t, fmt.Errorf("too many arguments; usage: %s [year] [day]", c.Name)
	}
	if len(nums) >= 1 {
		t.year = nums[0]
	}
	if len(nums) == 2 {
		t.day = nums[1]
	}
	if c.IsSet("year") {
		t.year = c.Int("year")
	}
	if c.IsSet("day") {
		t.day = c.Int("day")
	}
	if t.year != 0 && (t.year < 2015 || t.year > 2100) {
		return t, fmt.Errorf("%d is not a valid Advent of Code year", t.year)
	}
	if t.day < 0 || t.day > 25 {
		return t, fmt.Errorf("day must be 1-25, got %d", t.day)
	}
	if t.day != 0 && t.year == 0 {
		t.year = defaultYear()
	}
	return t, nil
}

// targetFlags returns fresh flag instances; v3 flags carry parse state, so
// they must not be shared between commands.
func targetFlags() []cli.Flag {
	return []cli.Flag{
		&cli.IntFlag{Name: "year", Aliases: []string{"y"}, Usage: "year (or first positional argument)"},
		&cli.IntFlag{Name: "day", Aliases: []string{"d"}, Usage: "day (or second positional argument)"},
	}
}
