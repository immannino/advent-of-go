// Package input locates, normalises, downloads and caches puzzle data.
//
// Layout (relative to the repo root, i.e. the directory holding go.mod):
//
//	inputs/<year>/day<N>.txt          personal puzzle input (gitignored)
//	examples/<year>/day<N>.txt        example from the puzzle text (committed)
//	examples/<year>/day<N>_part2.txt  optional part-2 specific example
//	puzzles/<year>/day<N>.md          puzzle text as Markdown (gitignored)
package input

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// ErrNotFound is returned when a file does not exist.
var ErrNotFound = errors.New("not found")

// Root returns the repo root by walking up from the working directory until
// it finds go.mod. This makes paths work from `go test` (which runs in the
// package directory) as well as from the repo root.
func Root() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", errors.New("go.mod not found in any parent directory")
		}
		dir = parent
	}
}

func under(sub string, year int, name string) (string, error) {
	root, err := Root()
	if err != nil {
		return "", err
	}
	return filepath.Join(root, sub, fmt.Sprint(year), name), nil
}

// InputPath is where the real puzzle input lives.
func InputPath(year, day int) (string, error) {
	return under("inputs", year, fmt.Sprintf("day%d.txt", day))
}

// PuzzlePath is where the puzzle description (Markdown) lives.
func PuzzlePath(year, day int) (string, error) {
	return under("puzzles", year, fmt.Sprintf("day%d.md", day))
}

// ExamplePath is where the example lives. part 0/1 means the shared example.
func ExamplePath(year, day, part int) (string, error) {
	if part == 2 {
		return under("examples", year, fmt.Sprintf("day%d_part2.txt", day))
	}
	return under("examples", year, fmt.Sprintf("day%d.txt", day))
}

// Normalize converts CRLF to LF and strips trailing newlines, so solutions see
// the same text whether the file was downloaded (which ends in "\n") or typed.
func Normalize(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	return strings.TrimRight(s, "\n")
}

func read(path string) (string, error) {
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return "", fmt.Errorf("%w: %s", ErrNotFound, path)
	}
	if err != nil {
		return "", err
	}
	return Normalize(string(b)), nil
}

// Load reads the real input.
func Load(year, day int) (string, error) {
	p, err := InputPath(year, day)
	if err != nil {
		return "", err
	}
	return read(p)
}

// LoadExample reads the example for the part (falling back to the shared one).
func LoadExample(year, day, part int) (string, error) {
	if part == 2 {
		if p, err := ExamplePath(year, day, 2); err == nil {
			if s, err := read(p); err == nil {
				return s, nil
			}
		}
	}
	p, err := ExamplePath(year, day, 1)
	if err != nil {
		return "", err
	}
	return read(p)
}

// Exists reports whether the real input is already on disk.
func Exists(year, day int) bool {
	p, err := InputPath(year, day)
	if err != nil {
		return false
	}
	_, err = os.Stat(p)
	return err == nil
}

// Write stores data, creating directories. It never overwrites unless force.
func Write(path, data string, force bool) (written bool, err error) {
	if _, err := os.Stat(path); err == nil && !force {
		return false, nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return false, err
	}
	return true, os.WriteFile(path, []byte(data), 0o644)
}
