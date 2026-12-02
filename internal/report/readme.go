package report

import (
	"bytes"
	"fmt"
	"sort"
	"strings"
	"text/template"
	"time"
)

// YearEntries groups entries by year, newest year first.
type YearEntries struct {
	Year    int
	Entries []Entry
}

func GroupByYear(es []Entry) []YearEntries {
	m := map[int][]Entry{}
	for _, e := range es {
		m[e.Year] = append(m[e.Year], e)
	}
	var out []YearEntries
	for y, list := range m {
		sort.Slice(list, func(i, j int) bool { return list[i].Day < list[j].Day })
		out = append(out, YearEntries{y, list})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Year > out[j].Year })
	return out
}

func cell(s string) string {
	if s == "" || s == "0" {
		return "–"
	}
	return strings.ReplaceAll(s, "|", `\|`)
}

func FormatDuration(e Entry) string {
	if e.Source != SourceLive || e.Duration <= 0 {
		return "–"
	}
	d := e.Duration
	switch {
	case d < time.Millisecond:
		return fmt.Sprintf("%.0fµs", float64(d)/float64(time.Microsecond))
	case d < time.Second:
		return fmt.Sprintf("%.1fms", float64(d)/float64(time.Millisecond))
	}
	return fmt.Sprintf("%.2fs", d.Seconds())
}

// yearMarkdown renders one year's markdown table.
func yearMarkdown(y YearEntries) string {
	var b strings.Builder
	fmt.Fprintf(&b, "### %d — %d/%d★\n\n", y.Year, Stars(y.Entries), MaxStars(y.Year))
	b.WriteString("| Day | Puzzle | Part 1 | Part 2 | Time |\n|----:|--------|-------:|-------:|-----:|\n")
	for _, e := range y.Entries {
		fmt.Fprintf(&b, "| %d | [%s](https://adventofcode.com/%d/day/%d) | %s | %s | %s |\n",
			e.Day, strings.ReplaceAll(e.Title, "|", `\|`), e.Year, e.Day, cell(e.Part1), cell(e.Part2), FormatDuration(e))
	}
	return b.String()
}

const readmeTemplate = `# Advent of Go

> Golang solutions to [Advent of Code](https://adventofcode.com), with a CLI runner, a test harness and a results site at **[aoc.mannino.dev](https://aoc.mannino.dev)**.

**{{.Stars}}/{{.Max}}★** across {{len .Years}} years.

## Usage

` + "```" + `sh
export AOC_SESSION=<your adventofcode.com session cookie>

go run . new 2025 4        # scaffold solutions/y2025/day04/ (+ test), fetch title, input, example
go run . fetch 2025        # download every unlocked input (and puzzle text) for a year
go run . puzzle 2025 4     # read the puzzle in the terminal (rendered with mdpp)
go run . tmux 2025 4       # tmux layout: puzzle | editor over shell
go run . run 2025 4        # run one day        (-e for the example, -n 20 to benchmark)
go run . run               # run everything     (--accept records answers in answers.json)
go run . list              # what is registered
go test ./...              # example tests + regression against answers.json
go run . readme            # regenerate this file
go run . site              # build the results site into ./site
` + "```" + `

Puzzle inputs are never committed (see ` + "`inputs/`" + ` in .gitignore); they are downloaded on demand.

## Solutions

{{range .Years}}
{{ markdown . }}
{{end}}
## Past AoC Projects

[aoc.spaghet.me](https://aoc.spaghet.me) - 2022 Solutions using Web Workers [github](https://github.com/immannino/aoc-2020)

[Original attempts 2017-2018](https://github.com/immannino/AdventOfCode)
`

// Readme renders README.md.
func Readme(es []Entry) (string, error) {
	t, err := template.New("readme").Funcs(template.FuncMap{"markdown": yearMarkdown}).Parse(readmeTemplate)
	if err != nil {
		return "", err
	}
	var b bytes.Buffer
	err = t.Execute(&b, map[string]any{"Stars": Stars(es), "Max": maxStars(GroupByYear(es)), "Years": GroupByYear(es)})
	return b.String(), err
}
