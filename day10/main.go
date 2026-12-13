package main

import (
	"bufio"
	"container/heap"
	"fmt"
	"os"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	var grids [][]string
	var curr []string

	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			if len(curr) > 0 {
				grids = append(grids, curr)
				curr = nil
			}
			continue
		}
		curr = append(curr, line)
	}
	if len(curr) > 0 {
		grids = append(grids, curr)
	}

	if err := scanner.Err(); err != nil {
		fmt.Println("Err:", err)
		return
	}

	ans := 1
	for _, grid := range grids {
		ans *= solvePart2(grid)
	}

	fmt.Println(ans)
}

func solve(grid []string) int {
	n := len(grid)
	m := len(grid[0])

	ans := 0
	for i := 0; i < n; i++ {
		for j := 0; j < m; j++ {
			if grid[i][j] == '@' {
				vis := make([][]bool, n)
				for k := range vis {
					vis[k] = make([]bool, m)
				}
				ans += dfs(grid, vis, i, j)
			}
		}
	}
	return ans
}

var dirs = [][]int{{0, 1}, {1, 0}, {0, -1}, {-1, 0}}

func dfs(grid []string, vis [][]bool, i, j int) int {
	n := len(grid)
	m := len(grid[0])

	if grid[i][j] == 'S' {
		return 0
	}
	if grid[i][j] == '#' {
		return -1
	}

	vis[i][j] = true

	res := -1
	for _, d := range dirs {
		ni := i + d[0]
		nj := j + d[1]
		if ni >= 0 && ni < n && nj >= 0 && nj < m && !vis[ni][nj] {
			r := dfs(grid, vis, ni, nj)
			if r >= 0 {
				if res == -1 || 1+r < res {
					res = 1 + r
				}
			}
		}
	}
	vis[i][j] = false
	return res
}

// State packs up to 32 robots (16 bits each: cell index r*m+c) into 512 bits.
type State [8]uint64

type PQItem struct {
	state State
	g     int
	f     int
}

type PriorityQueue []PQItem

func (pq PriorityQueue) Len() int           { return len(pq) }
func (pq PriorityQueue) Less(i, j int) bool { return pq[i].f < pq[j].f }
func (pq PriorityQueue) Swap(i, j int)      { pq[i], pq[j] = pq[j], pq[i] }
func (pq *PriorityQueue) Push(x any)        { *pq = append(*pq, x.(PQItem)) }
func (pq *PriorityQueue) Pop() any {
	old := *pq
	n := len(old)
	item := old[n-1]
	*pq = old[:n-1]
	return item
}

func solvePart2(grid []string) int {
	n, m := len(grid), len(grid[0])

	// 1. Precompute exact shortest distance from every cell to the nearest 'S'
	distToS := make([][]int, n)
	var q [][2]int
	for i := 0; i < n; i++ {
		distToS[i] = make([]int, m)
		for j := 0; j < m; j++ {
			if grid[i][j] == 'S' {
				distToS[i][j] = 0
				q = append(q, [2]int{i, j})
			} else {
				distToS[i][j] = 1e9
			}
		}
	}

	dirs := [4][2]int{{0, 1}, {1, 0}, {0, -1}, {-1, 0}}
	for len(q) > 0 {
		curr := q[0]
		q = q[1:]
		for _, d := range dirs {
			nr, nc := curr[0]+d[0], curr[1]+d[1]
			if nr >= 0 && nr < n && nc >= 0 && nc < m && grid[nr][nc] != '#' {
				if distToS[nr][nc] > distToS[curr[0]][curr[1]]+1 {
					distToS[nr][nc] = distToS[curr[0]][curr[1]] + 1
					q = append(q, [2]int{nr, nc})
				}
			}
		}
	}

	// 2. Collect starting positions
	var robots [][2]int
	for i := 0; i < n; i++ {
		for j := 0; j < m; j++ {
			if grid[i][j] == '@' {
				robots = append(robots, [2]int{i, j})
			}
		}
	}
	numRobots := len(robots)
	if numRobots > 32 || n*m > 65536 {
		panic("grid or robot count exceeds State capacity")
	}

	pack := func(pos [][2]int) State {
		// Insertion sort (much faster than sort.Slice for small N)
		for i := 1; i < numRobots; i++ {
			key := pos[i]
			j := i - 1
			for j >= 0 && (pos[j][0] > key[0] || (pos[j][0] == key[0] && pos[j][1] > key[1])) {
				pos[j+1] = pos[j]
				j--
			}
			pos[j+1] = key
		}
		var s State
		for i := 0; i < numRobots; i++ {
			val := uint64(pos[i][0]*m + pos[i][1])
			s[i/4] |= val << ((i % 4) * 16)
		}
		return s
	}

	unpack := func(s State, out [][2]int) {
		for i := 0; i < numRobots; i++ {
			val := int((s[i/4] >> ((i % 4) * 16)) & 0xFFFF)
			out[i] = [2]int{val / m, val % m}
		}
	}

	heuristic := func(pos [][2]int) int {
		maxD := 0
		for i := 0; i < numRobots; i++ {
			d := distToS[pos[i][0]][pos[i][1]]
			if d > maxD {
				maxD = d
			}
		}
		return maxD
	}

	startState := pack(robots)
	bestG := make(map[State]int)
	bestG[startState] = 0

	pq := &PriorityQueue{{state: startState, g: 0, f: heuristic(robots)}}
	heap.Init(pq)

	currPos := make([][2]int, numRobots)
	nextPos := make([][2]int, numRobots)
	canMove := make([]bool, numRobots)

	for pq.Len() > 0 {
		item := heap.Pop(pq).(PQItem)
		if g, ok := bestG[item.state]; ok && item.g > g {
			continue
		}

		unpack(item.state, currPos)

		// Goal check: h == 0 means every robot is on an 'S'
		if item.f == item.g {
			return item.g
		}

		for _, d := range dirs {
			for r := 0; r < numRobots; r++ {
				nr, nc := currPos[r][0]+d[0], currPos[r][1]+d[1]
				if nr >= 0 && nr < n && nc >= 0 && nc < m && grid[nr][nc] != '#' {
					canMove[r] = true
					nextPos[r] = [2]int{nr, nc}
				} else {
					canMove[r] = false
					nextPos[r] = currPos[r]
				}
			}

			changed := true
			for changed {
				changed = false
				for i := 0; i < numRobots; i++ {
					if !canMove[i] {
						continue
					}
					for j := 0; j < numRobots; j++ {
						if i != j && !canMove[j] && nextPos[i] == currPos[j] {
							canMove[i] = false
							nextPos[i] = currPos[i]
							changed = true
							break
						}
					}
				}
			}

			ns := pack(nextPos)
			ng := item.g + 1
			if prevG, exists := bestG[ns]; !exists || ng < prevG {
				bestG[ns] = ng
				heap.Push(pq, PQItem{state: ns, g: ng, f: ng + heuristic(nextPos)})
			}
		}
	}

	return -1
}
