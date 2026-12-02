// Package ui is the console presentation layer: leveled log lines, durations
// and the per-year results table. It uses only the standard library; colour is
// enabled automatically for terminals and disabled by NO_COLOR or pipes.
package ui

import (
	"fmt"
	"io"
	"os"
	"strings"
	"time"
	"unicode/utf8"

	"advent-of-code/internal/report"
)

var (
	// Out receives results, Err receives log lines.
	Out io.Writer = os.Stdout
	Err io.Writer = os.Stderr

	Verbose bool
)

// ---------------------------------------------------------------- colour

type style string

// Christmas palette (256-colour): holly green, candy-cane red, gold and snow.
const (
	reset = "\x1b[0m"
	snow  = style("\x1b[38;5;255m")
	frost = style("\x1b[2;38;5;153m")
	holly = style("\x1b[38;5;34m")
	red   = style("\x1b[1;38;5;196m")
	cane  = style("\x1b[4;1;38;5;160m")
	gold  = style("\x1b[1;38;5;220m")
)

// colorOn reports whether w is a terminal and colour has not been disabled.
func colorOn(w io.Writer) bool {
	if os.Getenv("NO_COLOR") != "" || os.Getenv("TERM") == "dumb" {
		return false
	}
	f, ok := w.(*os.File)
	if !ok {
		return false
	}
	fi, err := f.Stat()
	return err == nil && fi.Mode()&os.ModeCharDevice != 0
}

func paint(w io.Writer, s style, text string) string {
	if text == "" || !colorOn(w) {
		return text
	}
	return string(s) + text + reset
}

func line(c style, tag, format string, a ...any) {
	fmt.Fprintf(Err, "%s %s\n", paint(Err, c, tag), fmt.Sprintf(format, a...))
}

func Infof(format string, a ...any)    { line(snow, "❄", format, a...) }
func Successf(format string, a ...any) { line(holly, "✓", format, a...) }
func Warnf(format string, a ...any)    { line(gold, "★", format, a...) }
func Errorf(format string, a ...any)   { line(red, "✗", format, a...) }

// Debugf only prints with --verbose.
func Debugf(format string, a ...any) {
	if Verbose {
		line(frost, "·", format, a...)
	}
}

// ---------------------------------------------------------------- formatting

// Duration formats with a sensible unit: 1.23ms, 45.6µs, 2.10s.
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

// ---------------------------------------------------------------- table

type cell struct {
	text  string
	style style
}

// printTable pads on plain text (so colour codes never break alignment) and
// colours afterwards. Columns listed in right are right-aligned.
func printTable(w io.Writer, header []string, rows [][]cell, right map[int]bool) {
	widths := make([]int, len(header))
	for i, h := range header {
		widths[i] = utf8.RuneCountInString(h)
	}
	for _, r := range rows {
		for i, c := range r {
			widths[i] = max(widths[i], utf8.RuneCountInString(c.text))
		}
	}
	emit := func(cells []cell) {
		var b strings.Builder
		for i, c := range cells {
			pad := strings.Repeat(" ", widths[i]-utf8.RuneCountInString(c.text))
			text := paint(w, c.style, c.text)
			if right[i] {
				b.WriteString(pad + text)
			} else {
				b.WriteString(text + pad)
			}
			if i < len(cells)-1 {
				b.WriteString("  ")
			}
		}
		fmt.Fprintln(w, strings.TrimRight(b.String(), " "))
	}
	hc := make([]cell, len(header))
	for i, h := range header {
		hc[i] = cell{h, cane}
	}
	emit(hc)
	for _, r := range rows {
		emit(r)
	}
}

// Year prints one year's results as a table.
func Year(year int, entries []report.Entry) {
	fmt.Fprintf(Out, "\n%s  %s\n", paint(Out, red, "🎄 Advent of Code "+fmt.Sprint(year)),
		paint(Out, gold, fmt.Sprintf("%d/%d★", report.Stars(entries), report.MaxStars(year))))

	var total time.Duration
	var rows [][]cell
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
		rows = append(rows, []cell{
			{symbol(e), gold}, {fmt.Sprint(e.Day), holly}, {e.Title, snow},
			{orDash(e.Part1), snow}, {orDash(e.Part2), snow}, {t, frost},
		})
	}
	rows = append(rows, []cell{{"", ""}, {"", ""}, {"Total", gold}, {"", ""}, {"", ""}, {Duration(total), gold}})
	printTable(Out, []string{"", "Day", "Puzzle", "Part 1", "Part 2", "Time"}, rows, map[int]bool{1: true, 3: true, 4: true, 5: true})

	for _, e := range entries {
		if e.Err != "" {
			Errorf("%d day %d: %s", e.Year, e.Day, strings.SplitN(e.Err, "\n", 2)[0])
		}
	}
}
