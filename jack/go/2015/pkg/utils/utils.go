package utils

import (
	"strconv"
)

func StrArr2IntArr(strArr []string) []int {
	var t2 []int
	for _, i := range strArr {
		j, err := strconv.Atoi(i)
		if err != nil {
			panic(err)
		}
		t2 = append(t2, j)
	}
	return t2
}

func IsUint(s string) bool {
	_, err := strconv.ParseUint(s, 10, 16)
	if err != nil {
		return false
	}
	return true
}
