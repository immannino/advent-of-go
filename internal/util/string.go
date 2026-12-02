package util

import "strings"

// Reverse reverses s by runes.
func Reverse(s string) string {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

// Lines splits on "\n", dropping a trailing empty line and any "\r".
func Lines(s string) []string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.TrimRight(s, "\n")
	if s == "" {
		return nil
	}
	return strings.Split(s, "\n")
}

// Paragraphs splits on blank lines (e.g. grouped puzzle input).
func Paragraphs(s string) []string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	return strings.Split(strings.TrimRight(s, "\n"), "\n\n")
}

// Grid splits input into rows of runes.
func Grid(s string) [][]rune {
	lines := Lines(s)
	g := make([][]rune, len(lines))
	for i, l := range lines {
		g[i] = []rune(l)
	}
	return g
}
