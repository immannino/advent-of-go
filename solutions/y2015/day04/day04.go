package day04

import (
	"advent-of-code/internal/aoc"
	"crypto/md5"
	"io"
)

func init() {
	aoc.Register(2015, 4, "The Ideal Stocking Stuffer", Solve)
}

func Solve(in string) aoc.Answer {

	h := md5.New()

	io.WriteString(h, "00000")

	return aoc.Answer{}
}
