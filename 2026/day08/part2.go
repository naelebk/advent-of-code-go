//go:build ignore

package main

import (
	"aoc/utils"
	"math"
	"strconv"
	"strings"
)

func letterAt(seed []byte, index int) byte {
	if index < len(seed) {
		return seed[index]
	}
	m := index - len(seed) + 1
	n := int((math.Sqrt(float64(8*m+1)) - 1) / 2)
	for n*(n+1)/2 < m {
		n++
	}
	k := index - len(seed) - n*(n-1)/2
	return letterAt(seed, 2*n-2-k)
}

const (
	YEAR  = 2026
	DAY   = 8
	LEVEL = 1
)

func main() {
	utils.Time(func() {
		input := utils.ReadCSV("day08-input.txt", ":")
		seed := []byte(strings.TrimSpace(input[0][1]))
		start, _ := strconv.Atoi(strings.TrimSpace(input[1][1]))
		start += 100_000_000_000_000
		length, _ := strconv.Atoi(strings.TrimSpace(input[2][1]))

		sum := make([]byte, 0, length)
		for index := start - 1; index < start-1+length; index++ {
			sum = append(sum, letterAt(seed, index))
		}
		utils.Puts(string(sum))
		cookie := utils.GetCookie()
		utils.SubmitAnswer(YEAR, DAY, LEVEL, string(sum), cookie)
	})
}

// Execution: 0.000415960 secondes
