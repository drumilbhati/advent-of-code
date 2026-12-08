package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strconv"
)

func charAt(s0 string, idx int) byte {
	l0 := len(s0)
	for idx >= l0 {
		rem := idx - l0
		i := int((math.Sqrt(float64(1+8*rem)) - 1) / 2)
		for (i+1)*(i+2)/2 <= rem {
			i++
		}
		for i*(i+1)/2 > rem {
			i--
		}
		off := rem - i*(i+1)/2
		idx = 2*i - off
	}
	return s0[idx]
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	scanner.Scan()
	s0 := scanner.Text()

	scanner.Scan()
	start, _ := strconv.Atoi(scanner.Text())
	start += 100000000000000
	scanner.Scan()
	length, _ := strconv.Atoi(scanner.Text())

	out := make([]byte, length)
	for j := 0; j < length; j++ {
		out[j] = charAt(s0, start-1+j)
	}
	fmt.Println(string(out))
}