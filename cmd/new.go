package cmd

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"text/template"
	"time"

	"advent-of-code/internal/input"
	"advent-of-code/internal/ui"

	"github.com/urfave/cli/v3"
)

var newCmd = &cli.Command{
	Name:      "new",
	Usage:     "Scaffold a new day: solution, test, input, example, title",
	ArgsUsage: "[year] [day]",
	Description: `Creates the package solutions/y<year>/day<NN>/ (day<NN>.go and day<NN>_test.go),
imports it from solutions/all.go, and (when a session cookie is available and the puzzle
is unlocked) downloads the title, your input and a best-guess example.

With no arguments during December it scaffolds today's puzzle.`,
	Flags: targetFlags(),
	Action: func(ctx context.Context, c *cli.Command) error {
		t, err := parseTarget(c)
		if err != nil {
			return err
		}
		now := time.Now()
		if t.year == 0 && t.day == 0 && now.Month() == time.December && now.Day() <= 25 {
			t.year, t.day = now.Year(), now.Day()
		}
		if t.year == 0 || t.day == 0 {
			return errors.New("usage: aoc new <year> <day>")
		}
		root, err := input.Root()
		if err != nil {
			return err
		}

		title := "TODO"
		client, cerr := input.NewClient()
		if cerr != nil {
			ui.Warnf("%v — scaffolding without title, input or example", cerr)
		} else if input.Unlocked(t.year, t.day) {
			if p, err := client.FetchPuzzle(t.year, t.day); err != nil {
				ui.Warnf("puzzle page: %v", err)
			} else {
				if p.Title != "" {
					title = p.Title
				}
				if path, err := input.PuzzlePath(t.year, t.day); err == nil && p.Markdown != "" {
					if wrote, _ := input.Write(path, p.Markdown, false); wrote {
						ui.Successf("puzzle saved to %s", rel(root, path))
					}
				}
				if path, err := input.ExamplePath(t.year, t.day, 1); err == nil && p.Example != "" {
					if wrote, _ := input.Write(path, p.Example, false); wrote {
						ui.Successf("example saved to %s (best guess — verify it)", rel(root, path))
					}
				}
			}
			if got, err := client.FetchInput(t.year, t.day, false); err != nil {
				ui.Warnf("input: %v", err)
			} else if got {
				ui.Successf("input downloaded")
			}
		} else {
			ui.Warnf("%d day %d is not unlocked yet — scaffolding only", t.year, t.day)
		}

		pkg := fmt.Sprintf("day%02d", t.day)
		data := map[string]any{"Year": t.year, "Day": t.day, "Title": title, "Pkg": pkg}
		dir := filepath.Join(root, "solutions", fmt.Sprintf("y%d", t.year), pkg)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
		files := map[string]*template.Template{
			pkg + ".go":      solutionTmpl,
			pkg + "_test.go": testTmpl,
		}
		for name, tmpl := range files {
			path := filepath.Join(dir, name)
			if _, err := os.Stat(path); err == nil {
				return fmt.Errorf("%s already exists", rel(root, path))
			}
			var b bytes.Buffer
			if err := tmpl.Execute(&b, data); err != nil {
				return err
			}
			if err := os.WriteFile(path, b.Bytes(), 0o644); err != nil {
				return err
			}
			ui.Successf("created %s", rel(root, path))
		}
		if err := ensureImported(root, t.year, t.day); err != nil {
			return err
		}
		ui.Infof("next: edit the solution, fill in the example answers in the test, then `go run . run -e %d %d`", t.year, t.day)
		return nil
	},
}

func rel(root, p string) string {
	if r, err := filepath.Rel(root, p); err == nil {
		return r
	}
	return p
}

var solutionTmpl = template.Must(template.New("sol").Parse(`package {{.Pkg}}

import (
	"advent-of-code/internal/aoc"
	"advent-of-code/internal/util"
)

func init() {
	aoc.Register({{.Year}}, {{.Day}}, {{printf "%q" .Title}}, Solve)
}

// day holds the parsed input so both parts can share it.
type day struct {
	lines []string
}

// Solve solves {{.Year}} day {{.Day}}: {{.Title}}.
// Return "" for a part that is not solved yet; it shows as "–" and is not tested.
func Solve(in string) aoc.Answer {
	d := day{lines: util.Lines(in)}

	return aoc.Answer{Part1: d.part1(), Part2: d.part2()}
}

func (d *day) part1() string { return "" }

func (d *day) part2() string { return "" }
`))

var testTmpl = template.Must(template.New("test").Parse(`package {{.Pkg}}

import (
	"testing"

	"advent-of-code/internal/aoc"
	"advent-of-code/internal/aoctest"
)

// Expected answers come from the example in the puzzle text
// (stored in examples/{{.Year}}/day{{.Day}}.txt). Leave a part empty to skip it.
func TestExample(t *testing.T) {
	t.Parallel()
	aoctest.Example(t, {{.Year}}, {{.Day}}, aoc.Answer{Part1: "TODO", Part2: ""})
}

// Checks against your real input's recorded answer (go run . run --accept {{.Year}} {{.Day}}).
// Skips automatically when the input is not downloaded.
func TestReal(t *testing.T) {
	t.Parallel()
	aoctest.Real(t, {{.Year}}, {{.Day}})
}

// Optional: script your own input here instead of creating a file.
// Skips while the input is blank. Leave a part empty to skip checking it.
func TestInline(t *testing.T) {
	t.Parallel()
	aoctest.Inline(t, {{.Year}}, {{.Day}}, ` + "`" + `
` + "`" + `, aoc.Answer{Part1: "", Part2: ""})
}
`))

// ensureImported adds the day package to solutions/all.go, keeping imports sorted.
func ensureImported(root string, year, day int) error {
	path := filepath.Join(root, "solutions", "all.go")
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	pkg := fmt.Sprintf("advent-of-code/solutions/y%d/day%02d", year, day)
	line := fmt.Sprintf("\t_ %q\n", pkg)
	src := string(b)
	if strings.Contains(src, line) {
		return nil
	}
	lines := strings.SplitAfter(src, "\n")
	insertAt, last := -1, -1
	for i, l := range lines {
		if !strings.HasPrefix(l, "\t_ \"advent-of-code/solutions/") {
			continue
		}
		last = i
		if insertAt < 0 && l > line {
			insertAt = i
		}
	}
	if last < 0 {
		return errors.New("could not find the import block in solutions/all.go")
	}
	if insertAt < 0 {
		insertAt = last + 1
	}
	lines = append(lines[:insertAt], append([]string{line}, lines[insertAt:]...)...)
	if err := os.WriteFile(path, []byte(strings.Join(lines, "")), 0o644); err != nil {
		return err
	}
	ui.Successf("imported %s in solutions/all.go", pkg)
	return nil
}
