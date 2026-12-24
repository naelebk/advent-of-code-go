//go:build ignore

package main

import (
	"aoc/utils"
)

const (
	YEAR  = 2026
	DAY   = 8
	LEVEL = 1
)

func main() {
	utils.Time(func() {
		input := utils.ReadLines("day08-input.txt")
		sum := 0
		_ = input

		utils.Puts(sum)

		// cookie := utils.GetCookie()
		// utils.SubmitAnswer(YEAR, DAY, LEVEL, sum, cookie)
	})
}
