// Package ui is the console presentation layer: leveled log lines, durations
// and the per-year results table. Colour is automatic (fatih/color disables it
// when stdout is not a terminal or NO_COLOR is set).
package ui

import (
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"advent-of-code/internal/report"

	"github.com/fatih/color"
	"github.com/rodaine/table"
)

var (
	// Out receives results, Err receives log lines.
	Out io.Writer = os.Stdout
	Err io.Writer = os.Stderr

	Verbose bool

	cInfo  = color.New(color.FgCyan)
	cOK    = color.New(color.FgGreen)
	cWarn  = color.New(color.FgYellow)
	cErr   = color.New(color.FgRed, color.Bold)
	cDim   = color.New(color.Faint)
	cHead  = color.New(color.FgHiMagenta, color.Underline)
	cYear  = color.New(color.FgHiYellow, color.Bold)
	cFirst = color.New(color.FgCyan)
)

func line(c *color.Color, tag, format string, a ...any) {
	fmt.Fprintf(Err, "%s %s\n", c.Sprint(tag), fmt.Sprintf(format, a...))
}

func Infof(format string, a ...any)    { line(cInfo, "•", format, a...) }
func Successf(format string, a ...any) { line(cOK, "✓", format, a...) }
func Warnf(format string, a ...any)    { line(cWarn, "!", format, a...) }
func Errorf(format string, a ...any)   { line(cErr, "✗", format, a...) }

// Debugf only prints with --verbose.
func Debugf(format string, a ...any) {
	if Verbose {
		line(cDim, "·", format, a...)
	}
}

// Duration formats with 3 significant-ish digits: 1.23ms, 45.6µs, 2.10s.
func Duration(d time.Duration) string {
	switch {
	case d <= 0:
		return "–"
	case d < time.Microsecond:
		return fmt.Sprintf("%dns", d.Nanoseconds())
	case d < time.Millisecond:
		return fmt.Sprintf("%.1fµs", float64(d)/float64(time.Microsecond))
	case d < time.Second:
		return fmt.Sprintf("%.2fms", float64(d)/float64(time.Millisecond))
	default:
		return fmt.Sprintf("%.2fs", d.Seconds())
	}
}

func orDash(s string) string {
	if !report.Answered(s) {
		return "–"
	}
	return s
}

func symbol(e report.Entry) string {
	switch e.Status() {
	case report.StatusSolved:
		return "★★"
	case report.StatusPartial:
		return "★ "
	case report.StatusError:
		return "✗ "
	default:
		return "  "
	}
}

// Year prints one year's results as a table.
func Year(year int, entries []report.Entry) {
	fmt.Fprintf(Out, "\n%s  %s\n", cYear.Sprintf("Advent of Code %d", year), cDim.Sprintf("%d★", report.Stars(entries)))

	tbl := table.New("", "Day", "Puzzle", "Part 1", "Part 2", "Time")
	tbl.WithWriter(Out)
	tbl.WithHeaderFormatter(cHead.SprintfFunc()).WithFirstColumnFormatter(cFirst.SprintfFunc())

	var total time.Duration
	for _, e := range entries {
		t := "–"
		switch {
		case e.Err != "":
			t = "error"
		case e.Source == report.SourceLive:
			t = Duration(e.Duration)
			total += e.Duration
		case e.Source == report.SourceSaved:
			t = "saved"
		case e.Source == report.SourceMissing:
			t = "no input"
		}
		tbl.AddRow(symbol(e), e.Day, e.Title, orDash(e.Part1), orDash(e.Part2), t)
	}
	tbl.AddRow("", "", "Total", "", "", Duration(total))
	tbl.Print()

	for _, e := range entries {
		if e.Err != "" {
			Errorf("%d day %d: %s", e.Year, e.Day, strings.SplitN(e.Err, "\n", 2)[0])
		}
	}
}
