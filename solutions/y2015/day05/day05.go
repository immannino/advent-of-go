package day05

import (
	"advent-of-code/internal/aoc"
	"strconv"
	"strings"
)

func init() {
	aoc.Register(2015, 5, "Doesn't He Have Intern-Elves For This?", Solve)
}

func Solve(in string) aoc.Answer {
	data := in
	list := strings.Split(data, "\n")
	count := 0
	count2 := 0

	for _, c := range list {
		// part 1
		if hasThreeVowel(c) && hasRepeatingChar(c) && doesNotHaveSpecificStrings(c) {
			count++
		}

		if hasOverlappingPairs(c) && ovo(c) {
			count2++
		}
	}

	return aoc.Answer{
		Part1: strconv.Itoa(count),
		Part2: strconv.Itoa(count2),
	}

}

// ---- Part 1

// Checks for the presence of at least 3 vowels
// Supported: 'aeiou'
func hasThreeVowel(word string) bool {
	vowels := []rune{'a', 'e', 'i', 'o', 'u'}
	count := 0

	for _, c := range word {
		if contains(&vowels, c) {
			count++
		}
	}

	if count >= 3 {
		return true
	}

	return false
}

func contains(valid *[]rune, letter rune) bool {
	for _, c := range *valid {
		if letter == c {
			return true
		}
	}

	return false
}

func hasRepeatingChar(word string) bool {
	currentChar := rune(word[0])

	for i := 1; i < len(word); i++ {
		tempChar := rune(word[i])

		if tempChar == currentChar {
			return true
		}

		currentChar = tempChar
	}

	return false
}

// Checks for the absence of specific strings:
// Strings: [ ab, cd, pq, or xy ]
func doesNotHaveSpecificStrings(word string) bool {
	current := rune(word[0])
	badVals := []string{"ab", "cd", "pq", "xy"}

	for i := 1; i < len(word); i++ {
		temp := rune(word[i])

		str := string([]rune{current, temp})

		if isBadString(&badVals, str) {
			return false
		}

		current = temp
	}

	return true
}

func isBadString(bad *[]string, word string) bool {
	for _, c := range *bad {
		if c == word {
			return true
		}
	}

	return false
}

// -- Part 2

// Create a map that keeps count of pairs. Return true if any keys have count 2+
func hasOverlappingPairs(word string) bool {
	for i := 0; i < (len(word) - 1); i++ {
		substr := word[i:(i + 2)]

		parts := strings.Split(word, substr)

		if len(parts) >= 3 {
			return true
		}
	}

	return false
}

// Returns true if any 3 chars follow the OvO pattern
func ovo(word string) bool {
	for i := 0; i < (len(word) - 2); i++ {
		first := word[i]
		last := word[i+2]

		if first == last {
			return true
		}
	}

	return false
}
