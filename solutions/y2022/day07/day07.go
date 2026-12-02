package day07

import (
	"advent-of-code/internal/aoc"
	"fmt"
	"strconv"
	"strings"
)

func init() {
	aoc.Register(2022, 7, "No Space Left on Device", Solve)
}

const (
	PART_1_THRESHOLD = 100000
)

type File struct {
	name     string
	fileType string
	size     int
	children []*File
	parent   *File
	depth    int
}

func FindBFS(name string, depth int, node *File) *File {
	queue := []*File{node}

	for len(queue) > 0 {
		current := queue[0] // Fetch
		queue = queue[1:]   // Pop

		if current.name == name && current.depth == depth {
			return current
		}

		queue = append(queue, current.children...)
	}

	return nil
}

func Sum(sum uint64, node *File) uint64 {
	if node.fileType == "file" {
		return uint64(node.size)
	}

	if node.fileType == "dir" && len(node.children) == 0 {
		return 0
	}

	for _, c := range node.children {
		sum += Sum(sum, c)
	}

	return sum
}

func Solve(in string) aoc.Answer {
	input := in
	part1 := 0
	part2 := 0
	cmds := strings.Split(input, "\n")
	root := &File{
		name:     "root",
		fileType: "dir",
		children: []*File{},
		depth:    0,
		parent:   nil,
	}

	// Build tree
	var curr *File

	for _, line := range cmds {
		if curr != nil {

			if curr.name != "root" {
			}
		}
		if strings.Contains(line, "$ cd") {
			path := strings.Replace(line, "$ cd ", "", 1)

			if path == ".." {
				// traverse up
				if curr.name != "root" {
					curr = curr.parent
				}
			} else if path == "/" {
				curr = root
			} else {
				// Switch to previously declared node
				curr = FindBFS(path, curr.depth+1, root)
				if path != curr.name {
					panic(fmt.Sprintf("Found wrong node. Expected %s, got %s", path, curr.name))
				}
			}

			continue
		}

		if strings.Contains(line, "$ ls") {
			// Not implemented
			continue
		}

		if strings.Contains(line, "dir ") {
			path := strings.Replace(line, "dir ", "", 1)
			// Append new dir to current children
			curr.children = append(curr.children, &File{
				name:     path,
				fileType: "dir",
				children: []*File{},
				size:     0,
				parent:   curr,
				depth:    curr.depth + 1,
			})
			continue
		}

		// Add child to tree
		parts := strings.Split(line, " ")
		size, _ := strconv.ParseInt(parts[0], 10, 32)
		curr.children = append(curr.children, &File{
			name:     parts[1],
			fileType: "file",
			size:     int(size),
			depth:    curr.depth + 1,
			parent:   curr,
		})
	}

	// Part1 Answer
	queue := []*File{root}
	sums := []uint64{}
	names := []string{}

	c := 0
	for len(queue) > 0 {
		current := queue[0] // Fetch
		queue = queue[1:]   // Pop

		if current.fileType == "dir" {
			s := Sum(0, current)
			sums = append(sums, s)
			names = append(names, current.name)
		}

		queue = append(queue, current.children...)
		c += 1
	}

	for _, v := range sums {
		if v <= PART_1_THRESHOLD {
			part1 += int(v)
		}
	}

	return aoc.Answer{
		Part1: strconv.Itoa(part1),
		Part2: strconv.Itoa(part2),
	}
}
