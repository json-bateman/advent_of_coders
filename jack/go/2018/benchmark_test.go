package aoc2018

import (
	"testing"
)

func BenchmarkDay01(b *testing.B) {
	input, err := inputs.ReadFile("input/2018-01-input.txt")
	if err != nil {
		return
	}
	for b.Loop() {
		Day01(input)
	}
}
func BenchmarkDay01AtoI(b *testing.B) {
	f, _ := inputs.Open("input/2018-01-input.txt")
	defer f.Close()
	for b.Loop() {
		Day01AtoI(f)
	}
}
