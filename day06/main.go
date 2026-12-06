package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	graph := make(map[int][]int, 0)

	for scanner.Scan() {
		s := scanner.Text()
		parts := strings.FieldsFunc(s, func(r rune) bool {
			return r == '-' || r == ','
		})
		u, _ := strconv.Atoi(parts[0])
		for _, p := range parts[1:] {
			v, _ := strconv.Atoi(p)
			if graph[u] == nil {
				graph[u] = make([]int, 0)
			}
			graph[u] = append(graph[u], v)
			graph[v] = append(graph[v], u)
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Println("Err:", err)
		return
	}

	n := int(math.Sqrt(float64(len(graph))))
	// half := n / 2
	corner := -1

	for k, v := range graph {
		if len(v) == 2 {
			corner = k
			break
		}
	}

	// Part - 1
	// if corner == -1 {
	// 	fmt.Println("Invalid graph")
	// 	return
	// }

	// prev := corner
	// curr := graph[corner][0]

	// for i := 1; i < half; i++ {
	// 	for _, nxt := range graph[curr] {
	// 		if nxt != prev && len(graph[nxt]) == 3 {
	// 			prev = curr
	// 			curr = nxt
	// 			break
	// 		}
	// 	}
	// }

	// for _, nxt := range graph[curr] {
	// 	if len(graph[nxt]) == 4 {
	// 		prev = curr
	// 		curr = nxt
	// 		break
	// 	}
	// }

	// for i := 1; i < half; i++ {
	// 	for _, nxt := range graph[curr] {
	// 		if nxt != prev && !sharesOtherNeighbour(graph, prev, nxt, curr) {
	// 			prev = curr
	// 			curr = nxt
	// 			break
	// 		}
	// 	}
	// }

	grid := make([][]int, n)
	for i := range grid {
		grid[i] = make([]int, n)
	}
	visited := make(map[int]bool, len(graph))
	pos := make(map[int][2]int, len(graph))

	place := func(r, c, id int) {
		grid[r][c] = id
		visited[id] = true
		pos[id] = [2]int{r, c}
	}

	place(0, 0, corner)
	place(0, 1, graph[corner][0])
	for c := 2; c < n; c++ {
		for _, nxt := range graph[grid[0][c-1]] {
			if !visited[nxt] && len(graph[nxt]) <= 3 {
				place(0, c, nxt)
				break
			}
		}
	}

	for r := 1; r < n; r++ {
		for c := 0; c < n; c++ {
			for _, nxt := range graph[grid[r-1][c]] {
				if !visited[nxt] {
					place(r, c, nxt)
					break
				}
			}
		}
	}

	for sym := 0; sym < 8; sym++ {
		x1, y1 := transform(pos[1][0], pos[1][1], sym)
		dx, dy := 47-x1, 30-y1

		x2, y2 := transform(pos[2][0], pos[2][1], sym)
		x3, y3 := transform(pos[3][0], pos[3][1], sym)

		if x2+dx == 29 && y2+dy == 59 && x3+dx == 56 && y3+dy == 35 {
			tx, ty := transform(pos[2026][0], pos[2026][1], sym)
			fmt.Printf("%d,%d\n", tx+dx, ty+dy)
			break
		}
	}

}

func transform(r, c, sym int) (int, int) {
	switch sym {
	case 0:
		return r, c
	case 1:
		return c, -r
	case 2:
		return -r, -c
	case 3:
		return -c, r
	case 4:
		return r, -c
	case 5:
		return -c, -r
	case 6:
		return -r, c
	case 7:
		return c, r
	}
	return 0, 0
}

func sharesOtherNeighbour(graph map[int][]int, prev, nxt, curr int) bool {
	for _, p_nxt := range graph[prev] {
		if p_nxt == curr {
			continue
		}

		for _, n_nxt := range graph[nxt] {
			if p_nxt == n_nxt {
				return true
			}
		}
	}
	return false
}
