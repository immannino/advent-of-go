package day02

import (
	"advent-of-code/internal/aoc"
	"sort"
	"strconv"
	"strings"
)

func init() {
	aoc.Register(2015, 2, "I Was Told There Would Be No Math", Solve)
}

func Solve(in string) aoc.Answer {
	data := in
	boxes := strings.Split(data, "\n")

	totalArea := 0
	totalRibbon := 0

	for _, b := range boxes {
		// Part 1
		l, w, h := parseDay2(b)
		area, small := getCubeArea(l, w, h)

		totalArea += area
		totalArea += small

		// Part 2
		ribbon := getBoxRibbonLength([]int{l, w, h})
		bowLength := getCubeVolume(l, w, h)

		totalRibbon += ribbon
		totalRibbon += bowLength
	}

	return aoc.Answer{
		Part1: strconv.Itoa(totalArea),
		Part2: strconv.Itoa(totalRibbon),
	}
}

func parseDay2(dimensions string) (int, int, int) {
	parts := strings.Split(dimensions, "x")

	l, _ := strconv.Atoi(parts[0])
	w, _ := strconv.Atoi(parts[1])
	h, _ := strconv.Atoi(parts[2])

	return l, w, h
}

// 2*l*w + 2*w*h + 2*h*l
func getCubeArea(l int, w int, h int) (int, int) {
	area := (2 * l * w) + (2 * w * h) + (2 * h * l)

	nums := []int{l, w, h}
	sort.Ints(nums)

	smallest := nums[0] * nums[1]

	return area, smallest
}

func getBoxRibbonLength(dimensions []int) int {
	sort.Ints(dimensions)
	return (dimensions[0] * 2) + (dimensions[1] * 2)
}

func getCubeVolume(l int, w int, h int) int {
	return l * w * h
}
