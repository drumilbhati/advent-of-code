package main

import (
	"bufio"
	"cmp"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	mp := make(map[int]int)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		x, err := strconv.Atoi(line)
		if err != nil {
			fmt.Println("Err: ", err)
			continue
		}
		mp[x]++
	}

	if err := scanner.Err(); err != nil {
		fmt.Println("Err: ", err)
		return
	}

	type entry struct {
		key int
		val int
	}

	entries := make([]entry, 0, len(mp))
	for k, v := range mp {
		entries = append(entries, entry{k, v})
	}

	slices.SortFunc(entries, func(a, b entry) int {
		return cmp.Compare(a.val, b.val)
	})

	fmt.Println(entries[0].key * entries[1].key * entries[2].key)
}
