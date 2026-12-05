package solutions

import (
	"fmt"
	"testing"

	"advent-of-code/internal/aoc"
	"advent-of-code/internal/aoctest"
)

// TestRealInputs checks every registered solution against answers.json using
// your personal inputs. Days without a downloaded input are skipped.
func TestRealInputs(t *testing.T) {
	t.Parallel()
	for _, y := range aoc.Years() {
		for _, s := range aoc.Days(y) {
			t.Run(fmt.Sprintf("%d/day%02d", s.Year, s.Day), func(t *testing.T) {
				t.Parallel()
				aoctest.Real(t, s.Year, s.Day)
			})
		}
	}
}
