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
	LEVEL = 2
)

type line struct {
	left  int
	right []int
}

func vector(from, to []int) []int {
	result := make([]int, 2)
	result = append(result, to[0]-from[0])
	result = append(result, to[1]-from[1])
	return result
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

		// cookie := utils.GetCookie()
		// utils.SubmitAnswer(YEAR, DAY, LEVEL, best, cookie)
	})
}

//
