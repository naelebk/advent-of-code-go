//go:build ignore

package main

import (
	"aoc/utils"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
)

const (
	YEAR  = 2026
	DAY   = 6
	LEVEL = 2
)

type line struct {
	left  int
	right []int
}

type vec [2]int

func vector(a, b vec) vec {
	return vec{b[0] - a[0], b[1] - a[1]}
}

func main() {
	utils.Time(func() {
		rows := utils.ReadCSV("day06-input.txt", "-")
		input := make([]line, 0, len(rows))
		for _, row := range rows {
			left, _ := strconv.Atoi(row[0])
			input = append(input, line{left, utils.ToInts(strings.Split(row[1], ","))})
		}
		graph := utils.NewGraph[int]()
		for _, node := range input {
			left := node.left
			right := node.right
			for _, n := range right {
				graph.AddEdge(left, n, false)
			}
		}

		corners := utils.Select(slices.Sorted(maps.Keys(graph)), func(node int) bool {
			return len(graph[node]) == 2
		})
		cornerA := corners[0]
		distA := utils.BfsDistances(graph, cornerA)
		cornerB, _ := utils.MinBy(utils.Reject(corners, func(node int) bool { return node == cornerA }), func(node int) int {
			return distA[node]
		})
		distB := utils.BfsDistances(graph, cornerB)
		side := distA[cornerB]

		lights := []int{1, 2, 3, 2026}
		positions := make([]vec, len(lights))
		for i, light := range lights {
			row := (distA[light] + distB[light] - side) >> 1
			col := (distA[light] - distB[light] + side) >> 1
			positions[i] = vec{row, col}
		}

		target1, target2, target3 := vec{47, 30}, vec{29, 59}, vec{56, 35}

		// on essaie les 8 symétries du carré
	search:
		for _, swap := range []bool{false, true} {
			for _, rowSign := range []int{1, -1} {
				for _, colSign := range []int{1, -1} {
					p := make([]vec, len(positions))
					for i, pos := range positions {
						row, col := pos[0], pos[1]
						if swap {
							p[i] = vec{rowSign * col, colSign * row}
						} else {
							p[i] = vec{rowSign * row, colSign * col}
						}
					}
					if vector(p[0], p[1]) != vector(target1, target2) || vector(p[0], p[2]) != vector(target1, target3) {
						continue
					}
					d := vector(p[0], p[3])
					sum := fmt.Sprintf("%d,%d", target1[0]+d[0], target1[1]+d[1])
					utils.Puts(sum)
					cookie := utils.GetCookie()
					utils.SubmitAnswer(YEAR, DAY, LEVEL, sum, cookie)
					break search
				}
			}
		}
	})
}

// Execution: 0.002572511 secondes
