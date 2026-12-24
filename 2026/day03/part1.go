//go:build ignore

package main

import (
	"aoc/utils"
)

const (
	YEAR  = 2026
	DAY   = 3
	LEVEL = 1
)

func count_squares(grid [][]byte, char byte) int {
	heigth, width := utils.GridSize(grid)
	count := 0
	for y := range heigth {
		for x := range width {
			if grid[y][x] != char {
				continue
			}
			r := min(heigth-y, width-x)
			for s := 1; s < r; s++ {
				if grid[y][x+s] == char && grid[y+s][x] == char && grid[y+s][x+s] == char {
					count += 1
				}
			}
		}
	}
	return count
}

func main() {
	utils.Time(func() {
		grid := utils.ReadMatrix("day03-input.txt")
		sum := count_squares(grid, '#')
		utils.P(sum)
		cookie := utils.GetCookie()
		utils.SubmitAnswer(YEAR, DAY, LEVEL, sum, cookie)
	})
}

// Execution: 0.000508382 secondes
