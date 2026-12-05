package solutions

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"testing"

	"advent-of-code/internal/aoc"
)

var dayDir = regexp.MustCompile(`^y(\d{4})[/\\]day(\d{2})$`)

// TestLayout keeps the repo consistent: every solutions/yYYYY/dayNN package is
// registered (so a forgotten import in all.go fails loudly), every registered
// puzzle lives where the layout says it should, and has a title and a test.
func TestLayout(t *testing.T) {
	t.Parallel()
	onDisk := map[string]bool{}
	dirs, _ := filepath.Glob("y*/day*")
	for _, d := range dirs {
		m := dayDir.FindStringSubmatch(d)
		if m == nil {
			t.Errorf("%s does not match yYYYY/dayNN", d)
			continue
		}
		year, _ := strconv.Atoi(m[1])
		day, _ := strconv.Atoi(m[2])
		onDisk[fmt.Sprintf("%d/%d", year, day)] = true
		if _, ok := aoc.Get(year, day); !ok {
			t.Errorf("%s exists but is not registered: add it to solutions/all.go (or run `go run . new %d %d`)", d, year, day)
		}
		if _, err := os.Stat(filepath.Join(d, filepath.Base(d)+"_test.go")); err != nil {
			t.Errorf("%s has no %s_test.go", d, filepath.Base(d))
		}
	}
	for _, y := range aoc.Years() {
		for _, s := range aoc.Days(y) {
			if !onDisk[fmt.Sprintf("%d/%d", s.Year, s.Day)] {
				t.Errorf("%d day %d is registered but has no solutions/y%d/day%02d package", s.Year, s.Day, s.Year, s.Day)
			}
			if s.Title == "" || s.Title == "TODO" {
				t.Errorf("%d day %d has no title", s.Year, s.Day)
			}
		}
	}
}
