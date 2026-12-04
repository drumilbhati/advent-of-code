package main

import (
	"bufio"
	"fmt"
	"os"
)

func solve(s string) int {
	n := len(s)

	for k := 1; k <= n; k++ {
		vec := make([]byte, k)
		ok := true
		for i := 0; i < n; i++ {
			if s[i] == '?' {
				continue
			}
			if vec[i%k] == 0 {
				vec[i%k] = s[i]
			} else if vec[i%k] != s[i] {
				ok = false
				break
			}
		}
		if ok {
			return k
		}
	}
	return n
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	ans := 0
	var s string
	for scanner.Scan() {
		t := scanner.Text()
		s += t
	}

	if err := scanner.Err(); err != nil {
		fmt.Println("Err: ", err)
		return
	}

	ans += solve(s)

	fmt.Println(ans)
}
