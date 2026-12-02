package aoc2026

import (
	"aoc/lib"
	"fmt"
)

var (
	m = map[rune]int{'r': 0, 'o': 1, 'y': 2, 'g': 3, 'b': 4, 'v': 5}
)

func Day02() int {
	input := lib.FileAsString(inputs, "input/2026-02-input.txt")
	curr := 'r' // starts at r
	total := 0
	for _, r := range input {
		move := calcDiff(m[r], m[curr])
		total += move
		curr = r
	}
	return total
}

func Day02Part2() int {
	input := lib.FileAsString(inputs, "input/2026-02-input.txt")
	max := -1
	ind := 0
	curr := 'r' // starts at r
	rInput := []rune(input)
	for j := range rInput {
		for k := j + 1; k < len(rInput); k++ {
			move := calcDiff(m[rune(rInput[k])], m[curr])
			if move > max {
				max = move
				ind = k
			}
		}
		curr = rInput[ind]
		// sort input
		rInput[j], rInput[ind] = rInput[ind], rInput[j]
		max = -1
	}
	sorted := string(rInput)
	fmt.Println(sorted)
	newCurr := 'r'
	total := 0
	for _, r := range sorted {
		move := calcDiff(m[r], m[newCurr])
		total += move
		newCurr = r
	}

	return total
}

// add 6 if negative, probably a more clever solution to this with modulo or something
func calcDiff(next, curr int) int {
	move := 0
	diff := next - curr
	if diff <= 0 {
		move += diff + 6
	} else {
		move += diff
	}

	return move
}
