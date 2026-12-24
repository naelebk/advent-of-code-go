//go:build ignore

package main

import (
	"aoc/utils"
	"strings"
)

const (
	YEAR    = 2026
	DAY     = 2
	LEVEL   = 1
	PATTERN = "roygbv"
)

func main() {
	utils.Time(func() {
		input := strings.Split(utils.ReadLines("day02-input.txt")[0], "")
		current := 0
		sum := 0
		for _, ch := range input {
			target := strings.Index(PATTERN, ch)
			distance := utils.Pmod(target-current, len(PATTERN))
			if distance == 0 {
				distance = 6
			}
			sum += distance
			current = target
		}
		utils.Puts(sum)
		cookie := utils.GetCookie()
		utils.SubmitAnswer(YEAR, DAY, LEVEL, sum, cookie)
	})
}

// Execution: 0.000066186 secondes
