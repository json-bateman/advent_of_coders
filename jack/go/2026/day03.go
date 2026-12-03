package aoc2026

import (
	"aoc/lib"
	"math"
	"slices"
)

func Day03() (int, int) {
	input := lib.SplitFileOnNewLines(inputs, "input/2026-03-input.txt")
	// Make a slice of tree locations
	var t []lib.Point
	for y, l := range input {
		for x, r := range l {
			if r == '#' {
				t = append(t, lib.Point{
					X: x,
					Y: y,
				})
			}
		}
	}
	part1 := 0
	part2 := 0
	for x, p := range t {
		for _, q := range t[x+1:] {
			// part 1
			if p.Y == q.Y {
				dx := q.X - p.X // horizontal diff
				check1 := lib.Point{X: p.X, Y: p.Y + dx}
				check2 := lib.Point{X: q.X, Y: q.Y + dx}
				if slices.Contains(t, check1) &&
					slices.Contains(t, check2) {
					part1++
				}
			}
			// part 2
			dx := int(math.Abs(float64(q.X) - float64(p.X))) // horizontal diff
			dy := q.Y - p.Y                                  // vertical diff
			var check1, check2 lib.Point
			if q.X-p.X <= 0 {
				check1 = lib.Point{X: p.X + dy, Y: p.Y + dx}
				check2 = lib.Point{X: q.X + dy, Y: q.Y + dx}
			} else {
				check1 = lib.Point{X: p.X - dy, Y: p.Y + dx}
				check2 = lib.Point{X: q.X - dy, Y: q.Y + dx}
			}

			if slices.Contains(t, check1) &&
				slices.Contains(t, check2) {
				part2++
			}
		}
	}
	return part1, part2 / 2
}
