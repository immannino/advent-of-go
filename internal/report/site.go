package report

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"html/template"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"advent-of-code/internal/aoc"
)

//go:embed site.html.tmpl
var siteTemplate string

// Commit is one line of solution history.
type Commit struct {
	Hash    string `json:"hash"`
	Date    string `json:"date"`
	Subject string `json:"subject"`
}

// History returns recent commits that touched solutions, newest first.
// It returns nil when git (or history) is unavailable.
func History(root string, limit int) []Commit {
	out, err := exec.Command("git", "-C", root, "log", "-n", "200", "--date=short",
		"--pretty=format:%h\x1f%ad\x1f%s", "--", "solutions", "cmd", "internal").Output()
	if err != nil {
		return nil
	}
	var cs []Commit
	for l := range strings.SplitSeq(strings.TrimSpace(string(out)), "\n") {
		p := strings.SplitN(l, "\x1f", 3)
		if len(p) == 3 {
			cs = append(cs, Commit{p[0], p[1], p[2]})
		}
		if len(cs) == limit {
			break
		}
	}
	return cs
}

type siteYear struct {
	Year    int
	Stars   int
	Max     int
	Total   string
	Entries []siteEntry
}

type siteEntry struct {
	Entry
	P1, P2, Time string
}

// Site writes index.html, results.json, CNAME and .nojekyll into dir.
func Site(dir, domain string, es []Entry, history []Commit) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	groups := GroupByYear(es)
	var years []siteYear
	for _, g := range groups {
		sy := siteYear{Year: g.Year, Stars: Stars(g.Entries), Max: MaxStars(g.Year), Total: FormatTotal(g.Entries)}
		for _, e := range g.Entries {
			sy.Entries = append(sy.Entries, siteEntry{Entry: e, P1: cell(e.Part1), P2: cell(e.Part2),
				Time: FormatDuration(e)})
		}
		years = append(years, sy)
	}
	t, err := template.New("site").Parse(siteTemplate)
	if err != nil {
		return err
	}
	var b bytes.Buffer
	err = t.Execute(&b, map[string]any{
		"Years": years, "Stars": Stars(es), "MaxStars": maxStars(groups), "Highlights": highlights(groups), "History": history,
		"Domain": domain, "Generated": time.Now().UTC().Format("2006-01-02 15:04 UTC"),
	})
	if err != nil {
		return err
	}
	files := map[string][]byte{"index.html": b.Bytes(), ".nojekyll": nil}
	if domain != "" {
		files["CNAME"] = []byte(domain + "\n")
	}
	js, err := json.MarshalIndent(es, "", "  ")
	if err != nil {
		return err
	}
	files["results.json"] = js
	for name, data := range files {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o644); err != nil {
			return err
		}
	}
	return nil
}

func maxStars(gs []YearEntries) int {
	n := 0
	for _, g := range gs {
		n += MaxStars(g.Year)
	}
	return n
}

// Highlight is one secondary stat on the site.
type Highlight struct{ Label, Value, Note string }

// highlights are intentionally modest: the puzzles are the point.
func highlights(gs []YearEntries) []Highlight {
	var out []Highlight
	var all []Entry
	full, days := 0, 0
	bestYear, bestPct := 0, -1.0
	for _, g := range gs {
		all = append(all, g.Entries...)
		for _, e := range g.Entries {
			days++
			if e.Status() == StatusSolved {
				full++
			}
		}
		if pct := float64(Stars(g.Entries)) / float64(MaxStars(g.Year)); pct > bestPct {
			bestYear, bestPct = g.Year, pct
		}
	}
	out = append(out, Highlight{"Stars", fmt.Sprintf("%d", Stars(all)), fmt.Sprintf("of %d available", maxStars(gs))})
	out = append(out, Highlight{"Days finished", fmt.Sprintf("%d", full), fmt.Sprintf("of %d attempted", days)})
	if bestYear != 0 {
		out = append(out, Highlight{"Most complete year", fmt.Sprintf("%d", bestYear), fmt.Sprintf("%.0f%% of its stars", bestPct*100)})
	}
	var fast, slow *Entry
	for i := range all {
		e := &all[i]
		if e.Source != SourceLive || e.Duration <= 0 || e.Status() == StatusTodo {
			continue
		}
		if fast == nil || e.Duration < fast.Duration {
			fast = e
		}
		if slow == nil || e.Duration > slow.Duration {
			slow = e
		}
	}
	if fast != nil {
		out = append(out, Highlight{"Fastest", FormatDuration(*fast), fmt.Sprintf("%d day %d", fast.Year, fast.Day)})
		out = append(out, Highlight{"Slowest", FormatDuration(*slow), fmt.Sprintf("%d day %d", slow.Year, slow.Day)})
	}
	return out
}

// FormatTotal is the summed live runtime of entries, or "–".
func FormatTotal(es []Entry) string {
	d := Totals(es)
	if d == 0 {
		return "–"
	}
	return FormatDuration(Entry{Result: resultWith(d), Source: SourceLive})
}

func resultWith(d time.Duration) aoc.Result { return aoc.Result{Duration: d} }
