package aoc2015

import (
	"fmt"

	"aoc/lib"
)

func Day1() {
	fmt.Println("Running day 1...")
	fileAsString := lib.FileAsString(inputs, "data/day01.txt")
	floor := 0

	for pos, char := range fileAsString {
		if char == '(' {
			floor++
		}
		if char == ')' {
			floor--
		}
		if floor == -1 {
			println("basement!", pos+1)
		}
	}

	println(floor)
}
