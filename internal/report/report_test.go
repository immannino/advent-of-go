package report

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"advent-of-code/internal/aoc"
)

func entry(year, day int, p1, p2 string) Entry {
	return Entry{Result: aoc.Result{Year: year, Day: day, Title: "T|" + p1, Part1: p1, Part2: p2, Duration: 1500 * time.Microsecond}, Source: SourceLive}
}

func TestStatusAndStars(t *testing.T) {
	t.Parallel()
	cases := []struct {
		e     Entry
		st    Status
		stars int
	}{
		{entry(2025, 1, "1", "2"), StatusSolved, 2},
		{entry(2025, 2, "1", "0"), StatusPartial, 1}, // "0" counts as unsolved
		{entry(2025, 3, "", ""), StatusTodo, 0},
	}
	for _, c := range cases {
		if c.e.Status() != c.st || Stars([]Entry{c.e}) != c.stars {
			t.Errorf("%+v: status=%s stars=%d", c.e.Result, c.e.Status(), Stars([]Entry{c.e}))
		}
	}
	bad := entry(2025, 4, "1", "2")
	bad.Err = "panic"
	if bad.Status() != StatusError || Stars([]Entry{bad}) != 0 {
		t.Error("errored entry should be StatusError with no stars")
	}
}

func TestAnswersSet(t *testing.T) {
	t.Parallel()
	a := Answers{}
	a.Set(2025, 1, aoc.Answer{Part1: "5", Part2: "0"})
	a.Set(2025, 1, aoc.Answer{Part1: "", Part2: "7"})
	got, _ := a.Get(2025, 1)
	if got.Part1 != "5" || got.Part2 != "7" {
		t.Errorf("got %+v", got)
	}
}

func TestReadmeEscapesPipes(t *testing.T) {
	t.Parallel()
	md, err := Readme([]Entry{entry(2025, 1, "a|b", "2")})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(md, `a\|b`) || !strings.Contains(md, "2025") {
		t.Errorf("unexpected readme:\n%s", md)
	}
}

func TestSiteWritesFiles(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	es := []Entry{entry(2025, 1, "1", "2"), {Result: aoc.Result{Year: 2024, Day: 1, Title: "Old"}, Source: SourceMissing}}
	if err := Site(dir, "aoc.example.dev", es, []Commit{{"abc123", "2025-12-01", "Day 1"}}); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"index.html", "results.json", "CNAME", ".nojekyll"} {
		if _, err := os.Stat(filepath.Join(dir, f)); err != nil {
			t.Errorf("missing %s", f)
		}
	}
	b, _ := os.ReadFile(filepath.Join(dir, "index.html"))
	if !strings.Contains(string(b), "Advent of Go") || !strings.Contains(string(b), "Day 1") {
		t.Error("index.html missing expected content")
	}
}
