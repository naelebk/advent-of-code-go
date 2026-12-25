//go:build ignore

package main

import (
	"aoc/utils"
	"math/bits"
	"slices"
)

const (
	YEAR  = 2026
	DAY   = 9
	LEVEL = 2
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
var NAMES = []byte("|-F7LJ")

// CONN[s] : masque des 4 directions où la forme s se connecte
var CONN [6]uint8
var OPPOSITE [4]int

// TABLE[d][m] : formes compatibles avec la direction d quand le voisin dans
// cette direction a le masque de candidats m. m = 64 veut dire "pas de voisin"
// (mur ou bord), dans ce cas la forme ne doit pas se connecter dans cette direction
var TABLE [4][65]uint8

func init() {
	for s, name := range NAMES {
		for _, p := range SHAPES[name] {
			CONN[s] |= 1 << slices.Index(DIRECTIONS, p)
		}
	}
	for d, p := range DIRECTIONS {
		OPPOSITE[d] = slices.Index(DIRECTIONS, utils.Point{X: -p.X, Y: -p.Y})
	}
	for d := 0; d < 4; d++ {
		for s := 0; s < 6; s++ {
			connects := CONN[s] >> d & 1
			if connects == 0 {
				TABLE[d][64] |= 1 << s
			}
			for m := 0; m < 64; m++ {
				for o := 0; o < 6; o++ {
					if m>>o&1 == 1 && CONN[o]>>OPPOSITE[d]&1 == connects {
						TABLE[d][m] |= 1 << s
						break
					}
				}
			}
		}
	}
}

type Solver struct {
	walls     []bool
	neighbors [][4]int32 // -1 s'il n'y a pas de voisin
	total     int
	queue     []int32
	queued    []bool
	seen      []int32
	stamp     int32
}

func NewSolver(grid [][]byte, width, height int) *Solver {
	n := width * height
	s := &Solver{
		walls:     make([]bool, n),
		neighbors: make([][4]int32, n),
		queued:    make([]bool, n),
		seen:      make([]int32, n),
	}
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			s.walls[y*width+x] = grid[y][x] == '#'
		}
	}
	for i := 0; i < n; i++ {
		y, x := i/width, i%width
		for d, p := range DIRECTIONS {
			nx, ny := x+p.X, y+p.Y
			s.neighbors[i][d] = -1
			if utils.InBounds(nx, ny, width, height) && !s.walls[ny*width+nx] {
				s.neighbors[i][d] = int32(ny*width + nx)
			}
		}
		if !s.walls[i] {
			s.total++
		}
	}
	return s
}

// propagate vide s.queue et retire des candidats les formes incompatibles
// avec leurs voisins, jusqu'à un point fixe
// false si une case n'a plus de candidat
func (s *Solver) propagate(cands []uint8) bool {
	for len(s.queue) > 0 {
		i := s.queue[len(s.queue)-1]
		s.queue = s.queue[:len(s.queue)-1]
		s.queued[i] = false
		if s.walls[i] {
			continue
		}
		kept := cands[i]
		for d := 0; d < 4; d++ {
			m := 64
			if o := s.neighbors[i][d]; o >= 0 {
				m = int(cands[o])
			}
			kept &= TABLE[d][m]
		}
		if kept == cands[i] {
			continue
		}
		if kept == 0 {
			for _, j := range s.queue {
				s.queued[j] = false
			}
			s.queue = s.queue[:0]
			return false
		}
		cands[i] = kept
		for _, o := range s.neighbors[i] {
			if o >= 0 && !s.queued[o] {
				s.queued[o] = true
				s.queue = append(s.queue, o)
			}
		}
	}
	return true
}

func (s *Solver) push(i int32) {
	if !s.queued[i] {
		s.queued[i] = true
		s.queue = append(s.queue, i)
	}
}

// shortLoop cherche une boucle déjà fermée qui ne couvre pas toutes les cases
func (s *Solver) shortLoop(cands []uint8) bool {
	s.stamp++
	for start, c := range cands {
		if s.seen[start] == s.stamp || s.walls[start] || bits.OnesCount8(c) != 1 {
			continue
		}
		s.seen[start] = s.stamp
		size := 1
		closed := false
		conn := CONN[bits.TrailingZeros8(c)]
		k := 0
		for first := 0; first < 4; first++ {
			if conn>>first&1 == 0 {
				continue
			}
			cur, dir := int32(start), first
			for {
				nxt := s.neighbors[cur][dir]
				if nxt < 0 || bits.OnesCount8(cands[nxt]) != 1 {
					break
				}
				if int(nxt) == start {
					if k == 0 {
						closed = true
					}
					break
				}
				if s.seen[nxt] == s.stamp {
					break
				}
				s.seen[nxt] = s.stamp
				size++
				shape := bits.TrailingZeros8(cands[nxt])
				dir = bits.TrailingZeros8(CONN[shape] &^ (1 << OPPOSITE[dir]))
				cur = nxt
			}
			k++
		}
		if closed && size < s.total {
			return true
		}
	}
	return false
}

func (s *Solver) Solve(cands []uint8) []uint8 {
	if s.shortLoop(cands) {
		return nil
	}
	best, bestBits := -1, 7
	for i, c := range cands {
		if s.walls[i] {
			continue
		}
		if b := bits.OnesCount8(c); b > 1 && b < bestBits {
			best, bestBits = i, b
		}
	}
	if best < 0 {
		return cands
	}
	for shape := 0; shape < 6; shape++ {
		if cands[best]>>shape&1 == 0 {
			continue
		}
		attempt := slices.Clone(cands)
		attempt[best] = 1 << shape
		s.push(int32(best))
		for _, o := range s.neighbors[best] {
			if o >= 0 {
				s.push(o)
			}
		}
		if !s.propagate(attempt) {
			continue
		}
		if result := s.Solve(attempt); result != nil {
			return result
		}
	}
	return nil
}

func printTime(cells []uint8, width int) int {
	total := 0
	for i, c := range cells {
		if c == 0 {
			continue
		}
		y, x := i/width, i%width
		total += TIME[NAMES[bits.TrailingZeros8(c)]] * (1 + y + 1000*x)
	}
	return total
}

func main() {
	utils.Time(func() {
		grid := utils.ReadMatrix("day09-input.txt")
		height, width := utils.GridSize(grid)
		s := NewSolver(grid, width, height)

		cands := make([]uint8, width*height)
		for y := 0; y < height; y++ {
			for x := 0; x < width; x++ {
				switch tile := grid[y][x]; tile {
				case '#':
					cands[y*width+x] = 0
				case '.':
					cands[y*width+x] = 63
				default:
					cands[y*width+x] = 1 << slices.Index(NAMES, tile)
				}
			}
		}
		for i := range cands {
			s.push(int32(i))
		}
		s.propagate(cands)
		cells := s.Solve(cands)
		sum := printTime(cells, width)
		utils.Puts(sum)
		cookie := utils.GetCookie()
		utils.SubmitAnswer(YEAR, DAY, LEVEL, sum, cookie)
	})
}

// Execution: 0.187992730 secondes
