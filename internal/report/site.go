package report

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"html/template"
	"math"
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
	Total   string
	Entries []siteEntry
}

type siteEntry struct {
	Entry
	P1, P2, Time string
	Bar          int // 0-100, log-scaled relative runtime
	Status       Status
}

// Site writes index.html, results.json, CNAME and .nojekyll into dir.
func Site(dir, domain string, es []Entry, history []Commit) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	groups := GroupByYear(es)
	var years []siteYear
	for _, g := range groups {
		sy := siteYear{Year: g.Year, Stars: Stars(g.Entries), Total: FormatTotal(g.Entries)}
		for _, e := range g.Entries {
			sy.Entries = append(sy.Entries, siteEntry{Entry: e, P1: cell(e.Part1), P2: cell(e.Part2),
				Time: FormatDuration(e), Bar: bar(e), Status: e.Status()})
		}
		years = append(years, sy)
	}
	t, err := template.New("site").Parse(siteTemplate)
	if err != nil {
		return err
	}
	var b bytes.Buffer
	err = t.Execute(&b, map[string]any{
		"Years": years, "Stars": Stars(es), "MaxStars": maxStars(es), "History": history,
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

func maxStars(es []Entry) int { return len(es) * 2 }

// FormatTotal is the summed live runtime of entries, or "–".
func FormatTotal(es []Entry) string {
	d := Totals(es)
	if d == 0 {
		return "–"
	}
	return FormatDuration(Entry{Result: resultWith(d), Source: SourceLive})
}

func bar(e Entry) int {
	if e.Source != SourceLive || e.Duration <= 0 {
		return 0
	}
	// log scale: 1µs -> ~5%, 1s -> 100%
	us := float64(e.Duration) / float64(time.Microsecond)
	v := 100 * (log10(us) + 0.5) / 6.5
	switch {
	case v < 3:
		return 3
	case v > 100:
		return 100
	}
	return int(v)
}

func log10(f float64) float64 { return math.Log10(f) }

func resultWith(d time.Duration) aoc.Result { return aoc.Result{Duration: d} }
