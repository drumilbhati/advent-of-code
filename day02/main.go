package main

import (
	"bufio"
	"cmp"
	"fmt"
	"os"
	"slices"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	var s string
	if scanner.Scan() {
		s = scanner.Text()
	}

	colors := "roygbvroygbv"

	priority := "rvbgyo"

	rank := make(map[byte]int)
	for i := 0; i < len(priority); i++ {
		rank[priority[i]] = i
	}

	b := []byte(s)
	slices.SortFunc(b, func(i, j byte) int {
		return cmp.Compare(rank[i], rank[j])
	})

	sortedS := string(b)

	mp := make(map[byte]map[byte]int)

	for i := 0; i < len(colors)/2; i++ {
		for j := len(colors)/2 + i; j > i; j-- {
			if mp[colors[i]] == nil {
				mp[colors[i]] = make(map[byte]int)
			}
			mp[colors[i]][colors[j]] = j - i
		}
	}

	ans := 0
	curr := 'r'

	for _, c := range sortedS {
		ans += mp[byte(curr)][byte(c)]
		curr = c
	}

	fmt.Println(ans)
}
