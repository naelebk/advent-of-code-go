//go:build ignore

package main

import (
	"aoc/utils"
)

const (
	YEAR  = 2026
	DAY   = 1
	LEVEL = 1
)

func main() {
	utils.Time(func() {
		input := utils.ToInts(utils.ReadLines("day01-input.txt"))
		occurrences := utils.CountOccurrences(input)
		sorted := utils.SortMap(occurrences, func(a, b utils.Entry[int, int]) bool {
			return a.Value > b.Value
		})
		product := 1
		for i := range 3 {
			product *= sorted[i].Key
		}
		utils.Puts(product)
		cookie := utils.GetCookie()
		utils.SubmitAnswer(YEAR, DAY, LEVEL, product, cookie)
	})
}

// Execution: 0.000452989 secondes
