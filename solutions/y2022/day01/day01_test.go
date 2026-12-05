package day01

import (
	"testing"

	"advent-of-code/internal/aoctest"
)

// Checks the recorded answer for your real input; skips if it is not downloaded.
func TestReal(t *testing.T) {
	t.Parallel()
	aoctest.Real(t, 2022, 1)
}
