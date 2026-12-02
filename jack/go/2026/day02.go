package aoc2026

import (
	"aoc/lib"
)

var (
	m = map[rune]int{'r': 0, 'o': 1, 'y': 2, 'g': 3, 'b': 4, 'v': 5}
)

func Day02() (int, int) {
	input := lib.FileAsString(inputs, "input/2026-02-input.txt")
	curr := 'r' // starts at r
	rInput := []rune(input)
	for j := range rInput {
		best, ind := -1, j
		for k := j; k < len(rInput); k++ {
			move := calcDiff(m[rInput[k]], m[curr])
			if move > best {
				best = move
				ind = k
			}
		}
		// sort input
		rInput[j], rInput[ind] = rInput[ind], rInput[j]
		curr = rInput[j]
	}
	return totalDistance(input), totalDistance(string(rInput))
}

func totalDistance(input string) int {
	curr := 'r' // starts at r
	total := 0
	for _, r := range input {
		total += calcDiff(m[r], m[curr])
		curr = r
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
