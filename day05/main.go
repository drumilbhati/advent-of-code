package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func parse_button(token string) func(int) int {
	inner := token[1 : len(token)-1]

	if inner == "oct" {
		return func(x int) int {
			octStr := strconv.FormatInt(int64(x), 8)
			val, _ := strconv.Atoi(octStr)
			return val
		}
	} else if inner == "bksp" {
		return func(x int) int {
			return x / 10
		}
	} else if inner[0] == '*' {
		return func(x int) int {
			y, _ := strconv.Atoi(inner[1:])
			return x * y
		}
	} else if inner[0] == '/' {
		return func(x int) int {
			y, _ := strconv.Atoi(inner[1:])
			return x / y
		}
	} else if a, b, ok := strings.Cut(inner, "->"); ok {
		return func(x int) int {
			s := strings.ReplaceAll(strconv.Itoa(x), a, b)
			val, _ := strconv.Atoi(s)
			return val
		}
	} else if a, err := strconv.Atoi(inner); err == nil {
		return func(x int) int {
			if x == 0 {
				return a
			}
			val, _ := strconv.Atoi(strconv.Itoa(x) + inner)
			return val
		}
	}
	return nil
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	a := make([]string, 0)

	for scanner.Scan() {
		a = strings.Fields(scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		fmt.Println("Err:", err)
		return
	}

	buttons := make([]func(int) int, 0, len(a))
	for _, token := range a {
		buttons = append(buttons, parse_button(token))
	}

	seen := map[int]bool{0: true}
	frontier := map[int]bool{0: true}

	for len(frontier) > 0 {
		next := make(map[int]bool)
		for x := range frontier {
			for _, btn := range buttons {
				y := btn(x)
				if y > 9999 || seen[y] {
					continue
				}
				seen[y] = true
				next[y] = true
			}
		}
		frontier = next
	}

	ans := 0

	for x := range seen {
		ans += x
	}

	fmt.Println(ans)
}
