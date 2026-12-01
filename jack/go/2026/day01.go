package aoc2026

import (
	"sort"
	"strconv"
	"strings"

	"aoc/lib"
)

func Day01() (int, int) {
	input := lib.FileAsString(inputs, "input/2026-01-input.txt")
	lines := strings.Split(input, "\n")

	m := make(map[string]int)
	for _, l := range lines {
		m[l]++
	}
	s := make([]string, 0, len(m))
	for k := range m {
		s = append(s, k)
	}
	// Greatest to Least
	sort.Slice(s, func(i, j int) bool {
		return m[s[i]] > m[s[j]]
	})
	// part 1
	id1, _ := strconv.Atoi(s[0])
	id2, _ := strconv.Atoi(s[1])
	id3, _ := strconv.Atoi(s[2])
	part1 := id1 * id2 * id3

	n := len(s)
	id4, _ := strconv.Atoi(s[n-3])
	id5, _ := strconv.Atoi(s[n-2])
	id6, _ := strconv.Atoi(s[n-1])
	part2 := id4 * id5 * id6

	return part1, part2
}
