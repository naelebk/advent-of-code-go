//go:build ignore

package main

import (
	"aoc/utils"
	"regexp"
	"strconv"
	"strings"
)

const (
	YEAR  = 2026
	DAY   = 5
	LEVEL = 2
)

var (
	reMultiply = regexp.MustCompile(`^\*(\d+)$`)
	reNumber   = regexp.MustCompile(`^(\d+)$`)
	reDivision = regexp.MustCompile(`^\/(\d+)$`)
	rePressed  = regexp.MustCompile(`^(\d+)->(\d+)$`)
)

func match(re *regexp.Regexp, s string) ([]string, bool) {
	m := re.FindStringSubmatch(s)
	return m, m != nil
}

func make_operation(line string, current_value int) (int, error) {
	newLine := strings.ReplaceAll(strings.ReplaceAll(line, "[", ""), "]", "")
	if newLine == "oct" {
		val, _ := strconv.Atoi(strconv.FormatInt(int64(current_value), 8))
		return val, nil
	}
	if newLine == "bksp" {
		str := strconv.Itoa(current_value)
		if len(str) <= 1 {
			return 0, nil
		}
		return strconv.Atoi(str[:len(str)-1])
	}
	m, err := match(reMultiply, newLine)
	if err && m != nil {
		val, _ := strconv.Atoi(m[1])
		return current_value * val, nil
	}
	m, err = match(reNumber, newLine)
	if err && m != nil {
		val, _ := strconv.Atoi(m[1])
		if current_value == 0 {
			return val, nil
		}
		total := []string{strconv.Itoa(current_value), strconv.Itoa(val)}
		return strconv.Atoi(strings.Join(total, ""))
	}
	m, err = match(reDivision, newLine)
	if err && m != nil {
		val, _ := strconv.Atoi(m[1])
		return current_value / val, nil
	}
	m, err = match(rePressed, newLine)
	if err {
		str := strings.ReplaceAll(strconv.Itoa(current_value), m[1], m[2])
		return strconv.Atoi(str)
	}
	return 0, nil
}

func sum(tab map[int]struct{}) int {
	sum := 0
	for value := range tab {
		sum += value
	}
	return sum
}

func main() {
	utils.Time(func() {
		input := strings.Split(utils.ReadLines("day05-input.txt")[0], " ")
		reached := map[int]struct{}{0: {}}
		frontier := map[int]struct{}{0: {}}
		for len(frontier) > 0 {
			nextFrontier := make(map[int]struct{})
			for value := range frontier {
				for _, op := range input {
					res, _ := make_operation(op, value)
					if res > 9999 {
						res = value
					}
					if _, seen := reached[res]; !seen {
						nextFrontier[res] = struct{}{}
					}
				}
			}
			for value := range nextFrontier {
				reached[value] = struct{}{}
			}
			frontier = nextFrontier
		}
		sum := sum(reached)
		utils.P(sum)
		cookie := utils.GetCookie()
		utils.SubmitAnswer(YEAR, DAY, LEVEL, sum, cookie)
	})
}

// Execution: 0.022337877 secondes
