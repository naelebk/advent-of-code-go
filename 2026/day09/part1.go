//go:build ignore

package main

import (
	"aoc/utils"
	"slices"
)

const (
	YEAR  = 2026
	DAY   = 9
	LEVEL = 1
)

var TIME = map[byte]int{
	'|': 2,
	'-': 3,
	'F': 5,
	'7': 7,
	'L': 11,
	'J': 13,
}

var SHAPES = map[byte][]utils.Point{
	'|': {{X: 0, Y: -1}, {X: 0, Y: 1}},
	'-': {{X: -1, Y: 0}, {X: 1, Y: 0}},
	'F': {{X: 0, Y: 1}, {X: 1, Y: 0}},
	'7': {{X: 0, Y: 1}, {X: -1, Y: 0}},
	'L': {{X: 0, Y: -1}, {X: 1, Y: 0}},
	'J': {{X: 0, Y: -1}, {X: -1, Y: 0}},
}

var DIRECTIONS = utils.Neighbors4(0, 0)

func subset[T comparable](a, b []T) bool {
	for _, item := range a {
		if !slices.Contains(b, item) {
			return false
		}
	}
	return true
}

func deduceTile(grid [][]byte, x, y, width, height int) byte {
	var possible, forced []utils.Point
	for _, d := range DIRECTIONS {
		nx, ny := x+d.X, y+d.Y
		if !utils.InBounds(nx, ny, width, height) {
			continue
		}
		tile := grid[ny][nx]
		if tile == '#' {
			continue
		}
		back := utils.Point{X: -d.X, Y: -d.Y}
		if tile != '.' && !slices.Contains(SHAPES[tile], back) {
			continue
		}
		possible = append(possible, d)
		if tile != '.' {
			forced = append(forced, d)
		}
	}
	var candidates []byte
	for tile, dirs := range SHAPES {
		if subset(dirs, possible) && subset(forced, dirs) {
			candidates = append(candidates, tile)
		}
	}
	if len(candidates) == 1 {
		return candidates[0]
	}
	return '.'
}

func printTime(grid [][]byte) int {
	total := 0
	for y, row := range grid {
		for x, element := range row {
			if t, ok := TIME[element]; ok {
				total += t * (1 + y + 1000*x)
			}
		}
	}
	return total
}

func main() {
	utils.Time(func() {
		grid := utils.ReadMatrix("day09-input.txt")
		height, width := utils.GridSize(grid)
		for changed := true; changed; {
			changed = false
			for y := range grid {
				for x := range grid[y] {
					if grid[y][x] != '.' {
						continue
					}
					shape := deduceTile(grid, x, y, width, height)
					if shape == '.' {
						continue
					}
					grid[y][x] = shape
					changed = true
				}
			}
		}
		sum := printTime(grid)
		utils.Puts(sum)
		cookie := utils.GetCookie()
		utils.SubmitAnswer(YEAR, DAY, LEVEL, sum, cookie)
	})
}

// Execution: 0.021547054 secondes
