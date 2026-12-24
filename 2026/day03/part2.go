//go:build ignore

package main

import (
	"aoc/utils"
)

const (
	YEAR  = 2026
	DAY   = 3
	LEVEL = 2
)

func count_squares(grid [][]byte, char byte) int {
	height, width := utils.GridSize(grid)
	count := 0
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			if grid[y][x] != char {
				continue
			}
			for dx := 1; dx <= min(width-1-x, height-1-y); dx++ {
				for dy := 0; dy <= min(x, height-1-y-dx); dy++ {
					if grid[y+dy][x+dx] == char && grid[y+dy+dx][x+dx-dy] == char && grid[y+dx][x-dy] == char {
						count++
					}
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

// Execution: 0.007576401 secondes
