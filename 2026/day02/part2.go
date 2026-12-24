//go:build ignore

package main

import (
	"aoc/utils"
)

const (
	YEAR  = 2026
	DAY   = 2
	LEVEL = 2
)

func main() {
	utils.Time(func() {
		input := utils.ReadLines("day02-input.txt")
		sum := 0
		_ = input

		utils.Puts(sum)

		// cookie := utils.GetCookie()
		// utils.SubmitAnswer(YEAR, DAY, LEVEL, sum, cookie)
	})
}
