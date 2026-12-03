package main

import (
	"bufio"
	"fmt"
	"os"
)

type Point struct {
	r, c int
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	a := make([]string, 0)
	for scanner.Scan() {
		a = append(a, scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		fmt.Println("Err:", err)
	}

	pts := make([]Point, 0)
	for r := 0; r < len(a); r++ {
		for c := 0; c < len(a[0]); c++ {
			if a[r][c] == '#' {
				pts = append(pts, Point{r, c})
			}
		}
	}

	isHash := func(r, c int) bool {
		return r >= 0 && r < len(a) && c >= 0 && c < len(a[0]) && a[r][c] == '#'
	}

	ans := 0
	for i := 0; i < len(pts); i++ {
		for j := 0; j < len(pts); j++ {
			if i == j {
				continue
			}

			p1, p2 := pts[i], pts[j]
			dr := p2.r - p1.r
			dc := p2.c - p1.c

			p3 := Point{p2.r - dc, p2.c + dr}
			p4 := Point{p1.r - dc, p1.c + dr}

			if isHash(p3.r, p3.c) && isHash(p4.r, p4.c) {
				ans++
			}
		}
	}

	fmt.Println(ans / 4)
}
