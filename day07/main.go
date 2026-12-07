package main

import (
	"bufio"
	"fmt"
	"math/big"
	"os"
	"strconv"
	"strings"
)

type Point struct {
	x, y int
}

type vec2 struct {
	x, y *big.Rat
}

type dsu struct {
	parent map[string]string
	offset map[string]vec2
}

type betweenRule struct {
	a, b, c string
}

type pairKey struct {
	u, v string
}

type pairEntry struct {
	root string
	off  vec2
	sum  vec2
}

type oneEntry struct {
	otherRoot string
	diff      vec2
}

const originNode = "__ORIGIN__"

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	input := make([]string, 0)
	for scanner.Scan() {
		input = append(input, scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		fmt.Println("Err:", err)
		return
	}

	d, err := solveOffsets(input)
	if err != nil {
		fmt.Println("Err:", err)
		return
	}

	// part - 1
	// if p, ok := resolvePoint(d, "SHOVEL"); ok {
	// 	fmt.Printf("%d,%d", p.x, p.y)
	// }

	q, ok := resolvePoint(d, "X")
	if !ok {
		fmt.Println("Err: X could not be uniquely resolved")
		return
	}
	fmt.Printf("%d,%d", q.x, q.y)
}

func newDSU() *dsu {
	return &dsu{
		parent: make(map[string]string),
		offset: make(map[string]vec2),
	}
}

func (d *dsu) find(x string) (string, vec2) {
	p, ok := d.parent[x]
	if !ok {
		zero := vec2{big.NewRat(0, 1), big.NewRat(0, 1)}
		d.parent[x] = x
		d.offset[x] = zero
		return x, zero
	}
	if p == x {
		return x, d.offset[x]
	}
	root, ro := d.find(p)
	d.parent[x] = root
	d.offset[x] = vec2{
		x: new(big.Rat).Add(d.offset[x].x, ro.x),
		y: new(big.Rat).Add(d.offset[x].y, ro.y),
	}
	return root, d.offset[x]
}

// union records val(a) = val(b) + (dx, dy).
func (d *dsu) union(a, b string, dx, dy *big.Rat) bool {
	ra, oa := d.find(a)
	rb, ob := d.find(b)
	if ra == rb {
		return false
	}
	nx := new(big.Rat).Add(ob.x, dx)
	nx.Sub(nx, oa.x)
	ny := new(big.Rat).Add(ob.y, dy)
	ny.Sub(ny, oa.y)
	d.parent[ra] = rb
	d.offset[ra] = vec2{nx, ny}
	return true
}

func solveOffsets(lines []string) (*dsu, error) {
	d := newDSU()
	var betweens []betweenRule

	for _, s := range lines {
		vec := strings.Fields(s)
		if len(vec) == 0 {
			continue
		}
		switch vec[2] {
		case "at":
			x, y, err := parseCoords(vec[3])
			if err != nil {
				return nil, err
			}
			d.union(vec[0], originNode, big.NewRat(x, 1), big.NewRat(y, 1))
		case "between":
			betweens = append(betweens, betweenRule{a: vec[0], b: vec[3], c: vec[5]})
		default:
			dx, dy, err := parseCoords(vec[2])
			if err != nil {
				return nil, err
			}
			// A is dx,dy from B  <=>  A = B + (dx, dy)  <=>  B = A + (-dx, -dy)
			d.union(vec[0], vec[4], big.NewRat(dx, 1), big.NewRat(dy, 1))
		}
	}

	changed := true
	for changed {
		changed = false
		seenPair := make(map[pairKey]pairEntry)
		seenOne := make(map[pairKey]oneEntry)

		for _, rule := range betweens {
			ra, oa := d.find(rule.a)
			rb, ob := d.find(rule.b)
			rc, oc := d.find(rule.c)

			if rb == rc {
				dx := ratAvgSub(ob.x, oc.x, oa.x)
				dy := ratAvgSub(ob.y, oc.y, oa.y)
				if d.union(ra, rb, dx, dy) {
					changed = true
				}
				continue
			}
			if ra == rb {
				dx := ratTwoSubSub(oa.x, ob.x, oc.x)
				dy := ratTwoSubSub(oa.y, ob.y, oc.y)
				if d.union(rc, ra, dx, dy) {
					changed = true
				}
				continue
			}
			if ra == rc {
				dx := ratTwoSubSub(oa.x, oc.x, ob.x)
				dy := ratTwoSubSub(oa.y, oc.y, ob.y)
				if d.union(rb, ra, dx, dy) {
					changed = true
				}
				continue
			}

			r1, o1, r2, o2 := rb, ob, rc, oc
			if r1 > r2 {
				r1, o1, r2, o2 = r2, o2, r1, o1
			}
			sum := vec2{
				x: new(big.Rat).Add(o1.x, o2.x),
				y: new(big.Rat).Add(o1.y, o2.y),
			}
			pk := pairKey{r1, r2}
			if prev, ok := seenPair[pk]; ok {
				dx := ratHalfDiff(sum.x, prev.sum.x, prev.off.x, oa.x)
				dy := ratHalfDiff(sum.y, prev.sum.y, prev.off.y, oa.y)
				if d.union(ra, prev.root, dx, dy) {
					changed = true
				}
			} else {
				seenPair[pk] = pairEntry{root: ra, off: oa, sum: sum}
			}

			sides := [2]struct {
				r1, r2 string
				o1, o2 vec2
			}{
				{rb, rc, ob, oc},
				{rc, rb, oc, ob},
			}
			for _, side := range sides {
				diff := vec2{
					x: ratTwoSubSub(oa.x, side.o1.x, side.o2.x),
					y: ratTwoSubSub(oa.y, side.o1.y, side.o2.y),
				}
				okKey := pairKey{ra, side.r1}
				if prev, ok := seenOne[okKey]; ok {
					dx := new(big.Rat).Sub(diff.x, prev.diff.x)
					dy := new(big.Rat).Sub(diff.y, prev.diff.y)
					if d.union(side.r2, prev.otherRoot, dx, dy) {
						changed = true
					}
				} else {
					seenOne[okKey] = oneEntry{otherRoot: side.r2, diff: diff}
				}
			}
		}
	}

	return d, nil
}

func resolvePoint(d *dsu, name string) (Point, bool) {
	r, o := d.find(name)
	ro, oo := d.find(originNode)
	if r != ro {
		return Point{}, false
	}
	x := new(big.Rat).Sub(o.x, oo.x)
	y := new(big.Rat).Sub(o.y, oo.y)
	if !x.IsInt() || !y.IsInt() {
		return Point{}, false
	}
	return Point{x: int(x.Num().Int64()), y: int(y.Num().Int64())}, true
}

func parseCoords(s string) (int64, int64, error) {
	xs, ys, ok := strings.Cut(s, ",")
	if !ok {
		return 0, 0, fmt.Errorf("invalid coordinate %q", s)
	}
	x, err := strconv.ParseInt(xs, 10, 64)
	if err != nil {
		return 0, 0, err
	}
	y, err := strconv.ParseInt(ys, 10, 64)
	if err != nil {
		return 0, 0, err
	}
	return x, y, nil
}

func ratAvgSub(a, b, sub *big.Rat) *big.Rat {
	r := new(big.Rat).Add(a, b)
	r.Quo(r, big.NewRat(2, 1))
	return r.Sub(r, sub)
}

func ratTwoSubSub(a, b, c *big.Rat) *big.Rat {
	r := new(big.Rat).Mul(a, big.NewRat(2, 1))
	r.Sub(r, b)
	return r.Sub(r, c)
}

func ratHalfDiff(s1, s2, add, sub *big.Rat) *big.Rat {
	r := new(big.Rat).Sub(s1, s2)
	r.Quo(r, big.NewRat(2, 1))
	r.Add(r, add)
	return r.Sub(r, sub)
}
