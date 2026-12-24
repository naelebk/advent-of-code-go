//go:build ignore

package main

import (
	"aoc/utils"
	"strings"
)

const (
	YEAR  = 2026
	DAY   = 4
	LEVEL = 1
)

func min_instructions(line string) int {
	chars := strings.Split(line, "")
	size := len(chars)
	for i := 1; i <= size; i++ {
		seen := make([]string, size)
		all_true := true
		for key, value := range chars {
			if value == "?" {
				continue
			}
			r := key % i
			if seen[r] == "" {
				seen[r] = value
			}
			if seen[r] != value {
				all_true = false
			}
		}
		if all_true {
			return i
		}
	}
	return 0
}

func main() {
	utils.Time(func() {
		input := utils.ReadLines("day04-input.txt")
		sum := 0
		for _, line := range input {
			sum += min_instructions(line)
		}
		utils.P(sum)
		cookie := utils.GetCookie()
		utils.SubmitAnswer(YEAR, DAY, LEVEL, sum, cookie)
	})
}

// Execution: 0.001827177 secondes
