package day08

import (
	"advent-of-code/internal/aoc"
	"fmt"
	"strconv"
)

func init() {
	aoc.Register(2015, 8, "Matchsticks", Solve)
}

func Solve(in string) aoc.Answer {
	data := []byte(in)

	real := 0
	mem := 0
	newEncoding := 0

	var words []string
	currentWord := ""

	for i, c := range data {
		if c == '\n' || i == (len(data)-1) {
			if c != '\n' {
				if c == 0x22 || c == 0x5c {
					newEncoding += 2
				} else {
					newEncoding++
				}

				real++
				currentWord = currentWord + string(c)
			}

			words = append(words, currentWord)

			memRep, err := strconv.Unquote(currentWord)

			if err != nil {
				fmt.Println(err)
			}

			mem += len(memRep)
			currentWord = ""
		} else {

			if c == 0x22 || c == 0x5c {
				newEncoding += 2
			} else {
				newEncoding++
			}

			real++
			currentWord = currentWord + string(c)
		}
	}

	newEncoding = newEncoding + (len(words) * 2)

	return aoc.Answer{
		Part1: strconv.Itoa((real - mem)),
		Part2: strconv.Itoa((newEncoding - real)),
	}
}
