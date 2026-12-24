//go:build ignore

package main

import (
	"aoc/utils"
	"strings"
)

const (
	YEAR    = 2026
	DAY     = 2
	LEVEL   = 2
	PATTERN = "roygbv"
)

func distance(from, to int) int {
	d := utils.Pmod(to-from, len(PATTERN))
	if d == 0 {
		return len(PATTERN)
	}
	return d
}

func main() {
	utils.Time(func() {
		input := strings.Split(utils.ReadLines("day02-input.txt")[0], "")
		occurrences := utils.CountOccurrences(input)
		current := 0
		sum := 0
		i := len(occurrences)
		for i > 0 { // while i > 0 (pas de boucle while/until en go... pourtant c'est très pratique !)
			keys := utils.Keys(occurrences)
			color, _ := utils.MaxBy(keys, func(key string) int {
				return distance(current, strings.Index(PATTERN, key))
			})
			cur := strings.Index(PATTERN, color)
			sum += distance(current, cur)
			current = cur
			occurrences[color] -= 1
			if occurrences[color] == 0 {
				delete(occurrences, color)
			}
			i = len(occurrences)
		}
		utils.Puts(sum)
		cookie := utils.GetCookie()
		utils.SubmitAnswer(YEAR, DAY, LEVEL, sum, cookie)
	})
}

// Execution: 0.000239427 secondes
