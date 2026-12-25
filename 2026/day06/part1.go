//go:build ignore

package main

import (
	"aoc/utils"
	"strconv"
	"strings"
)

const (
	YEAR  = 2026
	DAY   = 6
	LEVEL = 1
)

type line struct {
	left  int
	right []int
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
		hash := map[int]map[int]int{}
		for _, node := range utils.Keys(graph) {
			hash[node] = utils.BfsDistances(graph, node)
		}
		best, _ := utils.MinBy(utils.Keys(hash), func(node int) int {
			total := 0
			for _, d := range hash[node] {
				total += d
			}
			return total
		})
		utils.P(best)
		cookie := utils.GetCookie()
		utils.SubmitAnswer(YEAR, DAY, LEVEL, best, cookie)
	})
}

// Execution: 0.467534081 secondes
