package cmd

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"advent-of-code/internal/input"

	"github.com/urfave/cli/v3"
)

var tmuxCmd = &cli.Command{
	Name:      "tmux",
	Usage:     "Open a tmux workspace: puzzle on the left, editor top right, shell bottom right",
	ArgsUsage: "[year] [day]",
	Description: `Creates a tmux window (or a session, when run outside tmux) laid out as

    +----------------+----------------+
    |                |  $EDITOR       |
    |  aoc puzzle    |  solution file |
    |                +----------------+
    |                |  shell         |
    +----------------+----------------+

Scaffold the day first with "aoc new" if the solution does not exist yet.`,
	Flags: append([]cli.Flag{
		&cli.StringFlag{Name: "editor", Sources: cli.EnvVars("EDITOR"), Value: "vi", Usage: "editor to open the solution with"},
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
		root, err := input.Root()
		if err != nil {
			return err
		}
		if _, err := exec.LookPath("tmux"); err != nil {
			return fmt.Errorf("tmux not found on PATH")
		}
		pkg := fmt.Sprintf("day%02d", d)
		solution := filepath.Join("solutions", fmt.Sprintf("y%d", y), pkg, pkg+".go")
		if _, err := os.Stat(filepath.Join(root, solution)); err != nil {
			return fmt.Errorf("%s does not exist; run `aoc new %d %d` first", solution, y, d)
		}
		// Fetch up front so the left pane is not racing the network.
		if _, err := ensurePuzzle(y, d, false); err != nil {
			return err
		}

		// Panes start after this process exits, so a `go run` temp binary would
		// be gone by then; fall back to go run in that case.
		runner := "go run ."
		if self, err := os.Executable(); err == nil && !strings.Contains(self, "go-build") {
			runner = fmt.Sprintf("%q", self)
		}
		name := fmt.Sprintf("aoc-%d-%02d", y, d)
		puzzle := fmt.Sprintf("%s puzzle %d %d; exec $SHELL", runner, y, d)
		editor := fmt.Sprintf("%s %s", c.String("editor"), solution)

		tm := func(args ...string) (string, error) {
			cmd := exec.Command("tmux", args...)
			cmd.Stderr = os.Stderr
			out, err := cmd.Output()
			return string(out), err
		}
		inTmux := os.Getenv("TMUX") != ""
		var target string
		if inTmux {
			out, err := tm("new-window", "-P", "-F", "#{window_id}", "-n", name, "-c", root, puzzle)
			if err != nil {
				return err
			}
			target = trimNL(out)
		} else {
			if _, err := tm("has-session", "-t", name); err == nil {
				return attach(name)
			}
			if _, err := tm("new-session", "-d", "-s", name, "-c", root, puzzle); err != nil {
				return err
			}
			target = name
		}
		right, err := tm("split-window", "-h", "-P", "-F", "#{pane_id}", "-t", target, "-c", root, "-l", "65%", editor)
		if err != nil {
			return err
		}
		if _, err := tm("split-window", "-v", "-t", trimNL(right), "-c", root, "-l", "30%"); err != nil {
			return err
		}
		if _, err := tm("select-pane", "-t", trimNL(right)); err != nil {
			return err
		}
		if inTmux {
			return nil
		}
		return attach(name)
	},
}

func trimNL(s string) string {
	for len(s) > 0 && (s[len(s)-1] == '\n' || s[len(s)-1] == '\r') {
		s = s[:len(s)-1]
	}
	return s
}

func attach(session string) error {
	cmd := exec.Command("tmux", "attach-session", "-t", session)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	return cmd.Run()
}
