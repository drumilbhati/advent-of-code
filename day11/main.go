package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

type opKind int

const (
	opAdd    opKind = iota // acc + val
	opSubVal               // acc - val
	opValSub               // val - acc
)

type instr struct {
	op      opKind
	val     int
	hasCond bool
	condOp  string
	condVal int
}

type interval struct {
	l, r int
}

func (in instr) invert(iv interval) interval {
	switch in.op {
	case opAdd:
		return interval{iv.l - in.val, iv.r - in.val}
	case opSubVal:
		return interval{iv.l + in.val, iv.r + in.val}
	case opValSub:
		return interval{in.val - iv.r, in.val - iv.l}
	}
	return iv
}

func mergeIntervals(ivs []interval) []interval {
	if len(ivs) == 0 {
		return nil
	}
	sort.Slice(ivs, func(i, j int) bool {
		if ivs[i].l != ivs[j].l {
			return ivs[i].l < ivs[j].l
		}
		return ivs[i].r < ivs[j].r
	})
	merged := []interval{ivs[0]}
	for _, iv := range ivs[1:] {
		last := &merged[len(merged)-1]
		if iv.l <= last.r+1 {
			if iv.r > last.r {
				last.r = iv.r
			}
		} else {
			merged = append(merged, iv)
		}
	}
	return merged
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	var instrs []instr

	for scanner.Scan() {
		v := strings.Fields(scanner.Text())
		if len(v) == 0 {
			continue
		}

		var in instr
		if v[3] == "+" {
			in.op = opAdd
			if x, err := strconv.Atoi(v[2]); err == nil {
				in.val = x
			} else {
				in.val, _ = strconv.Atoi(v[4])
			}
		} else {
			if x, err := strconv.Atoi(v[2]); err == nil {
				in.op = opValSub
				in.val = x
			} else {
				in.op = opSubVal
				in.val, _ = strconv.Atoi(v[4])
			}
		}

		if len(v) > 5 {
			in.hasCond = true
			in.condOp = v[7]
			in.condVal, _ = strconv.Atoi(v[8])
		}

		instrs = append(instrs, in)
	}

	if err := scanner.Err(); err != nil {
		fmt.Println("Err:", err)
		return
	}

	valid := []interval{{2026, 2026}}

	for i := len(instrs) - 1; i >= 0; i-- {
		in := instrs[i]
		var next []interval

		for _, iv := range valid {
			inv := in.invert(iv)
			if !in.hasCond {
				next = append(next, inv)
				continue
			}

			if in.condOp == ">" {
				// True branch: acc_before > condVal
				t := interval{max(inv.l, in.condVal+1), inv.r}
				if t.l <= t.r {
					next = append(next, t)
				}
				// False branch: acc_before <= condVal
				f := interval{iv.l, min(iv.r, in.condVal)}
				if f.l <= f.r {
					next = append(next, f)
				}
			} else if in.condOp == "<" {
				// True branch: acc_before < condVal
				t := interval{inv.l, min(inv.r, in.condVal-1)}
				if t.l <= t.r {
					next = append(next, t)
				}
				// False branch: acc_before >= condVal
				f := interval{max(iv.l, in.condVal), iv.r}
				if f.l <= f.r {
					next = append(next, f)
				}
			}
		}

		valid = mergeIntervals(next)
	}

	total := 0
	for _, iv := range valid {
		total += iv.r - iv.l + 1
	}
	fmt.Println(total)
}
