package main

import (
	"bufio"
	"fmt"
	"math/bits"
	"os"
)

const (
	Up uint8 = 1 << iota
	Down
	Left
	Right
	AllDirs = Up | Down | Left | Right
)

var tileMask = map[byte]uint8{
	'|': Up | Down,
	'-': Left | Right,
	'F': Down | Right,
	'7': Down | Left,
	'L': Up | Right,
	'J': Up | Left,
}

var maskTile = map[uint8]byte{
	Up | Down:    '|',
	Left | Right: '-',
	Down | Right: 'F',
	Down | Left:  '7',
	Up | Right:   'L',
	Up | Left:    'J',
}

var baseTime = map[byte]int{
	'|': 2,
	'-': 3,
	'F': 5,
	'7': 7,
	'L': 11,
	'J': 13,
}

type dirInfo struct {
	dr, dc   int
	bit, opp uint8
}

var dirs = [4]dirInfo{
	{-1, 0, Up, Down},
	{1, 0, Down, Up},
	{0, -1, Left, Right},
	{0, 1, Right, Left},
}

type solver struct {
	rows, cols int
	totalValid int
	obs        []bool
	parent     []int
	compSize   []int
}

func (s *solver) find(x int) int {
	for s.parent[x] != x {
		s.parent[x] = s.parent[s.parent[x]]
		x = s.parent[x]
	}
	return x
}

func (s *solver) union(a, b int) bool {
	ra, rb := s.find(a), s.find(b)
	if ra == rb {
		return false
	}
	if s.compSize[ra] < s.compSize[rb] {
		ra, rb = rb, ra
	}
	s.parent[rb] = ra
	s.compSize[ra] += s.compSize[rb]
	return true
}

func (s *solver) propagate(req, forb []uint8) bool {
	n := s.rows * s.cols
	for {
		changed := false

		// 1. Local degree-2 and neighbor-consistency propagation
		for id := 0; id < n; id++ {
			if s.obs[id] {
				continue
			}
			if req[id]&forb[id] != 0 {
				return false
			}
			rc := bits.OnesCount8(req[id])
			fc := bits.OnesCount8(forb[id])
			if rc > 2 || fc > 2 {
				return false
			}
			if rc == 2 && fc < 2 {
				forb[id] = AllDirs &^ req[id]
				changed = true
			} else if fc == 2 && rc < 2 {
				req[id] = AllDirs &^ forb[id]
				changed = true
			}

			r, c := id/s.cols, id%s.cols
			for _, d := range dirs {
				nr, nc := r+d.dr, c+d.dc
				if nr < 0 || nr >= s.rows || nc < 0 || nc >= s.cols {
					if forb[id]&d.bit == 0 {
						forb[id] |= d.bit
						changed = true
					}
					continue
				}
				nid := nr*s.cols + nc
				if s.obs[nid] {
					if forb[id]&d.bit == 0 {
						forb[id] |= d.bit
						changed = true
					}
					continue
				}
				if req[id]&d.bit != 0 && req[nid]&d.opp == 0 {
					req[nid] |= d.opp
					changed = true
				}
				if forb[id]&d.bit != 0 && forb[nid]&d.opp == 0 {
					forb[nid] |= d.opp
					changed = true
				}
			}
		}

		// 2. Sub-loop prevention using DSU on required edges
		for i := 0; i < n; i++ {
			s.parent[i] = i
			s.compSize[i] = 1
		}
		for r := 0; r < s.rows; r++ {
			for c := 0; c < s.cols; c++ {
				id := r*s.cols + c
				if s.obs[id] {
					continue
				}
				// Check Right and Down to process each undirected edge once
				if c+1 < s.cols && req[id]&Right != 0 {
					nid := id + 1
					if !s.union(id, nid) {
						root := s.find(id)
						if s.compSize[root] < s.totalValid {
							return false
						}
					}
				}
				if r+1 < s.rows && req[id]&Down != 0 {
					nid := id + s.cols
					if !s.union(id, nid) {
						root := s.find(id)
						if s.compSize[root] < s.totalValid {
							return false
						}
					}
				}
			}
		}

		// Forbid any undecided edge that would close a premature loop
		for r := 0; r < s.rows; r++ {
			for c := 0; c < s.cols; c++ {
				id := r*s.cols + c
				if s.obs[id] {
					continue
				}
				if c+1 < s.cols && (req[id]&Right == 0) && (forb[id]&Right == 0) {
					nid := id + 1
					if !s.obs[nid] && s.find(id) == s.find(nid) {
						if s.compSize[s.find(id)] < s.totalValid {
							forb[id] |= Right
							forb[nid] |= Left
							changed = true
						}
					}
				}
				if r+1 < s.rows && (req[id]&Down == 0) && (forb[id]&Down == 0) {
					nid := id + s.cols
					if !s.obs[nid] && s.find(id) == s.find(nid) {
						if s.compSize[s.find(id)] < s.totalValid {
							forb[id] |= Down
							forb[nid] |= Up
							changed = true
						}
					}
				}
			}
		}

		if !changed {
			break
		}
	}
	return true
}

func (s *solver) solve(req, forb []uint8) ([]uint8, bool) {
	if !s.propagate(req, forb) {
		return nil, false
	}

	// Pick an undecided cell with the fewest remaining unknown edges (MRV)
	bestID := -1
	bestUnknown := 5
	for id := 0; id < len(req); id++ {
		if s.obs[id] {
			continue
		}
		unk := 4 - bits.OnesCount8(req[id]|forb[id])
		if unk > 0 && unk < bestUnknown {
			bestUnknown = unk
			bestID = id
		}
	}

	if bestID == -1 {
		// All cells have degree 2; check that they form a single connected component
		root := -1
		for id := 0; id < len(req); id++ {
			if s.obs[id] {
				continue
			}
			if root == -1 {
				root = s.find(id)
			} else if s.find(id) != root {
				return nil, false
			}
		}
		return req, true
	}

	// Branch on the first undecided edge of bestID
	var branchDir dirInfo
	for _, d := range dirs {
		if (req[bestID]|forb[bestID])&d.bit == 0 {
			branchDir = d
			break
		}
	}

	r, c := bestID/s.cols, bestID%s.cols
	nid := (r+branchDir.dr)*s.cols + (c + branchDir.dc)

	// Try requiring this edge
	nextReq := make([]uint8, len(req))
	nextForb := make([]uint8, len(forb))
	copy(nextReq, req)
	copy(nextForb, forb)
	nextReq[bestID] |= branchDir.bit
	nextReq[nid] |= branchDir.opp
	if sol, ok := s.solve(nextReq, nextForb); ok {
		return sol, true
	}

	// Try forbidding this edge
	copy(nextReq, req)
	copy(nextForb, forb)
	nextForb[bestID] |= branchDir.bit
	nextForb[nid] |= branchDir.opp
	return s.solve(nextReq, nextForb)
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	var grid [][]byte
	for scanner.Scan() {
		line := scanner.Text()
		if len(line) > 0 {
			grid = append(grid, []byte(line))
		}
	}

	rows, cols := len(grid), len(grid[0])
	n := rows * cols
	s := &solver{
		rows:     rows,
		cols:     cols,
		obs:      make([]bool, n),
		parent:   make([]int, n),
		compSize: make([]int, n),
	}

	req := make([]uint8, n)
	forb := make([]uint8, n)

	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			id := r*cols + c
			ch := grid[r][c]
			if ch == '#' {
				s.obs[id] = true
				continue
			}
			s.totalValid++
			if m, ok := tileMask[ch]; ok {
				req[id] = m
				forb[id] = AllDirs &^ m
			}
		}
	}

	sol, ok := s.solve(req, forb)
	if !ok {
		fmt.Println("No solution found")
		return
	}

	total := 0
	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			id := r*cols + c
			if s.obs[id] {
				continue
			}
			tile := maskTile[sol[id]]
			posFactor := 1 + r + 1000*c
			total += baseTime[tile] * posFactor
		}
	}
	fmt.Println(total)
}
