//go:build ignore

package main

import (
	"aoc/utils"
	"fmt"
	"math/big"
	"strings"
)

type constraint struct {
	kind    int // 0 = position absolue ; 1 = décalage ;  2 = milieu
	a, b, c string
	vals    [2]int
}

func solveAxis(cs []constraint, axis int) map[string]*big.Rat {
	val := map[string]*big.Rat{}
	for changed := true; changed; {
		changed = false
		set := func(name string, v *big.Rat) {
			if _, ok := val[name]; !ok {
				val[name] = v
				changed = true
			}
		}
		for _, c := range cs {
			d := big.NewRat(int64(c.vals[axis]), 1)
			switch c.kind {
			case 0:
				set(c.a, d)
			case 1: // a = b + d
				if vb, ok := val[c.b]; ok {
					set(c.a, new(big.Rat).Add(vb, d))
				}
				if va, ok := val[c.a]; ok {
					set(c.b, new(big.Rat).Sub(va, d))
				}
			case 2: // 2a = b + c
				va, okA := val[c.a]
				vb, okB := val[c.b]
				vc, okC := val[c.c]
				two := big.NewRat(2, 1)
				switch {
				case okB && okC:
					set(c.a, new(big.Rat).Quo(new(big.Rat).Add(vb, vc), two))
				case okA && okB:
					set(c.c, new(big.Rat).Sub(new(big.Rat).Mul(va, two), vb))
				case okA && okC:
					set(c.b, new(big.Rat).Sub(new(big.Rat).Mul(va, two), vc))
				}
			}
		}
	}
	return val
}

const (
	YEAR  = 2026
	DAY   = 7
	LEVEL = 1
)

func main() {
	utils.Time(func() {
		var cs []constraint
		for _, line := range utils.ReadLines("day07-input.txt") {
			if line == "" {
				continue
			}
			p := strings.Fields(line)
			switch {
			case p[2] == "at":
				v := utils.ParseInts(p[3])
				cs = append(cs, constraint{kind: 0, a: p[0], vals: [2]int{v[0], v[1]}})
			case p[3] == "from":
				v := utils.ParseInts(p[2])
				cs = append(cs, constraint{kind: 1, a: p[0], b: p[4], vals: [2]int{v[0], v[1]}})
			default:
				cs = append(cs, constraint{kind: 2, a: p[0], b: p[3], c: p[5]})
			}
		}
		xs, ys := solveAxis(cs, 0), solveAxis(cs, 1)
		x, okX := xs["SHOVEL"]
		y, okY := ys["SHOVEL"]
		if !okX || !okY {
			utils.Die("SHOVEL n'est pas déterminé")
		}
		sum := fmt.Sprintf("%s,%s", x.RatString(), y.RatString())
		utils.Puts(sum)
		cookie := utils.GetCookie()
		utils.SubmitAnswer(YEAR, DAY, LEVEL, sum, cookie)
	})
}

// Execution: 0.006917504 secondes
