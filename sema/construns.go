package sema

import (
	"iter"
	"sort"
	"strconv"
	"strings"
)

// This file holds the compact form of an array constant: a value given to
// many elements ("'{default: v}", a replication, the default of a variable)
// is held once, with runs saying how often, as BAssignPattern holds its items
// (see PatternRun). A constant then costs what is written in it, not what its
// type holds: an unpacked dimension may have 2^24 elements (LRM 7.4.2), and
// '{default: v} gives the same value to each (LRM 10.9.1).

// constRuns says how the Elems of a compact array constant repeat. It is
// made once, by compactConst, and never changed: values share it freely.
type constRuns struct {
	runs []PatternRun
	// ends[k] is the number of elements up to the end of runs[k], and
	// first[k] the index in Elems of runs[k]'s first item, so that an
	// element is found by a binary search.
	ends, first []int
}

// compactConst is the array constant whose elements are elems repeated as
// runs say: each run takes the next Len of elems and gives them Times over.
// A run given no times is dropped with its items, adjacent runs given once
// are joined, and a value with no repeat left is a plain one, so Elems[0] is
// always the first element and Elems[len-1] the last (see Const.invalid).
func compactConst(elems []Const, runs []PatternRun) Const {
	var keep []PatternRun
	var items []Const
	start := 0
	repeats := false
	for _, r := range runs {
		if r.Len < 1 || start+r.Len > len(elems) {
			break // a shape compactConst is never given
		}
		if r.Times > 0 {
			if last := len(keep) - 1; r.Times == 1 && last >= 0 && keep[last].Times == 1 {
				keep[last].Len += r.Len
			} else {
				keep = append(keep, r)
			}
			items = append(items, elems[start:start+r.Len]...)
			repeats = repeats || r.Times > 1
		}
		start += r.Len
	}
	if !repeats {
		if items == nil {
			items = []Const{}
		}
		return Const{Kind: ConstArray, Elems: items}
	}
	cr := &constRuns{runs: keep, ends: make([]int, len(keep)), first: make([]int, len(keep))}
	total, at := 0, 0
	for k, r := range keep {
		cr.first[k] = at
		at += r.Len
		total += r.Len * r.Times
		cr.ends[k] = total
	}
	return Const{Kind: ConstArray, Elems: items, runs: cr}
}

// fillConst is the array constant of n elements, each v.
func fillConst(v Const, n int) Const {
	return compactConst([]Const{v}, []PatternRun{{Len: 1, Times: n}})
}

// Len is the number of elements of an array, the members of a struct or the
// keys of an associative array; 0 for any other value.
func (c Const) Len() int {
	if c.runs != nil {
		return c.runs.ends[len(c.runs.ends)-1]
	}
	return len(c.Elems)
}

// Elem is element i of an array or member i of a struct, counted from 0 (the
// zero Const outside the value).
func (c Const) Elem(i int) Const {
	if c.runs == nil {
		if i < 0 || i >= len(c.Elems) {
			return Const{}
		}
		return c.Elems[i]
	}
	if i < 0 || i >= c.Len() {
		return Const{}
	}
	return c.Elems[c.itemOf(i)]
}

// itemOf is the index in c.Elems of element i of a compact value.
func (c Const) itemOf(i int) int {
	cr := c.runs
	k := sort.SearchInts(cr.ends, i+1)
	start := 0
	if k > 0 {
		start = cr.ends[k-1]
	}
	return cr.first[k] + (i-start)%cr.runs[k].Len
}

// Runs says how the Elems of a compact array repeat: each run takes the next
// Len of them and gives them Times over. It is nil for a value whose Elems
// are its elements one by one. The slice is a copy.
func (c Const) Runs() []PatternRun {
	if c.runs == nil {
		return nil
	}
	return append([]PatternRun(nil), c.runs.runs...)
}

// Elements yields each element of an array, or member of a struct, in order:
// Len values, so a large compact array is better read by its Runs.
func (c Const) Elements() iter.Seq[Const] {
	return func(yield func(Const) bool) {
		if c.runs == nil {
			for _, e := range c.Elems {
				if !yield(e) {
					return
				}
			}
			return
		}
		for k, r := range c.runs.runs {
			items := c.Elems[c.runs.first[k] : c.runs.first[k]+r.Len]
			for range r.Times {
				for _, e := range items {
					if !yield(e) {
						return
					}
				}
			}
		}
	}
}

// dense is the elements of c one by one: c.Elems itself for a plain value,
// a new slice of Len elements for a compact one. Callers limit Len first
// (maxConstDense).
func (c Const) dense() []Const {
	if c.runs == nil {
		return c.Elems
	}
	out := make([]Const, 0, c.Len())
	for e := range c.Elements() {
		out = append(out, e)
	}
	return out
}

// mapItems is the compact value c with each item replaced by f of it: the
// same runs over new items, as converting each element would give when every
// copy of an item converts alike.
func (c Const) mapItems(f func(Const) Const) Const {
	items := make([]Const, len(c.Elems))
	for i, e := range c.Elems {
		items[i] = f(e)
	}
	return Const{Kind: c.Kind, Elems: items, runs: c.runs}
}

// prefix is the first n elements of the compact value c, as a bounded queue
// keeps (LRM 7.10).
func (c Const) prefix(n int) Const {
	var elems []Const
	var runs []PatternRun
	left := n
	for k, r := range c.runs.runs {
		if left <= 0 {
			break
		}
		items := c.Elems[c.runs.first[k] : c.runs.first[k]+r.Len]
		full := min(r.Times, left/r.Len)
		if full > 0 {
			elems = append(elems, items...)
			runs = append(runs, PatternRun{r.Len, full})
			left -= full * r.Len
		}
		if full < r.Times && left > 0 {
			elems = append(elems, items[:left]...)
			runs = append(runs, PatternRun{left, 1})
			left = 0
		}
	}
	return compactConst(elems, runs)
}

// withElem is the compact value c with element i replaced by v: the run that
// holds i is split around it, and everything else is shared or copied, never
// changed (see Const.Elems).
func (c Const) withElem(i int, v Const) Const {
	cr := c.runs
	k := sort.SearchInts(cr.ends, i+1)
	start := 0
	if k > 0 {
		start = cr.ends[k-1]
	}
	r := cr.runs[k]
	pass, at := (i-start)/r.Len, (i-start)%r.Len
	items := c.Elems[cr.first[k] : cr.first[k]+r.Len]
	elems := make([]Const, 0, len(c.Elems)+2*r.Len)
	runs := make([]PatternRun, 0, len(cr.runs)+2)
	elems = append(elems, c.Elems[:cr.first[k]]...)
	runs = append(runs, cr.runs[:k]...)
	if pass > 0 {
		elems = append(elems, items...)
		runs = append(runs, PatternRun{r.Len, pass})
	}
	changed := len(elems)
	elems = append(elems, items...)
	elems[changed+at] = v
	runs = append(runs, PatternRun{r.Len, 1})
	if after := r.Times - pass - 1; after > 0 {
		elems = append(elems, items...)
		runs = append(runs, PatternRun{r.Len, after})
	}
	elems = append(elems, c.Elems[cr.first[k]+r.Len:]...)
	runs = append(runs, cr.runs[k+1:]...)
	return compactConst(elems, runs)
}

// runCursor walks the elements of an array value a stretch at a time, a
// stretch being elements that are one item of a compact value given over
// and over: so two values given by a few runs compare in a few steps,
// whatever their length.
type runCursor struct {
	c   Const
	pos int // elements passed
	run int // the run of a compact value holding pos
	off int // pos less the elements before that run
}

func (k *runCursor) done() bool { return k.pos >= k.c.Len() }

// cur is the element at the cursor and how many elements from there on are
// the same item, at least one.
func (k *runCursor) cur() (Const, int) {
	if k.c.runs == nil {
		return k.c.Elems[k.pos], 1
	}
	r := k.c.runs.runs[k.run]
	e := k.c.Elems[k.c.runs.first[k.run]+k.off%r.Len]
	if r.Len == 1 {
		return e, r.Times - k.off
	}
	return e, 1
}

// skip passes n elements, at most as many as cur gave.
func (k *runCursor) skip(n int) {
	k.pos += n
	if k.c.runs == nil {
		return
	}
	k.off += n
	if r := k.c.runs.runs[k.run]; k.off >= r.Len*r.Times {
		k.run++
		k.off = 0
	}
}

// eachPair calls f with the elements at the same positions of x and y, which
// have the same Len, a stretch at a time: f is given the position of the
// first and how many there are, and stops the walk by returning false.
func eachPair(x, y Const, f func(pos, n int, a, b Const) bool) {
	kx, ky := &runCursor{c: x}, &runCursor{c: y}
	for !kx.done() && !ky.done() {
		a, na := kx.cur()
		b, nb := ky.cur()
		n := min(na, nb)
		if !f(kx.pos, n, a, b) {
			return
		}
		kx.skip(n)
		ky.skip(n)
	}
}

// eachStretch calls f with each stretch of c (see runCursor): its first
// element and how many elements it covers.
func eachStretch(c Const, f func(e Const, n int)) {
	k := &runCursor{c: c}
	for !k.done() {
		e, n := k.cur()
		f(e, n)
		k.skip(n)
	}
}

// leafCount counts the scalar values of c, through nested arrays and
// structs, stopping once there are more than limit.
func (c Const) leafCount(limit int) int {
	if c.Kind != ConstArray && c.Kind != ConstAssoc {
		return 1
	}
	if c.runs == nil {
		n := 0
		for _, e := range c.Elems {
			if n += e.leafCount(limit - n); n > limit {
				break
			}
		}
		return n
	}
	n := 0
	for k, r := range c.runs.runs {
		per := 0
		for _, e := range c.Elems[c.runs.first[k] : c.runs.first[k]+r.Len] {
			if per += e.leafCount(limit); per > limit {
				return per
			}
		}
		if n += per * r.Times; n > limit {
			break
		}
	}
	return n
}

// listString shows an array element by element. The text of each item of a
// compact value is worked out once, however often it is given.
func (c Const) listString() string {
	texts := make([]string, len(c.Elems))
	for i, e := range c.Elems {
		texts[i] = e.String()
	}
	var sb strings.Builder
	sb.WriteString("'{")
	write := func(i int) {
		if sb.Len() > 2 {
			sb.WriteString(", ")
		}
		sb.WriteString(texts[i])
	}
	if c.runs == nil {
		for i := range texts {
			write(i)
		}
	} else {
		for k, r := range c.runs.runs {
			for range r.Times {
				for i := range r.Len {
					write(c.runs.first[k] + i)
				}
			}
		}
	}
	sb.WriteString("}")
	return sb.String()
}

// compactString shows a compact array too long to list, a run given many
// times as "n{...}" (the form of a replication, LRM 10.9.1).
func (c Const) compactString() string {
	var sb strings.Builder
	sb.WriteString("'{")
	for k, r := range c.runs.runs {
		if k > 0 {
			sb.WriteString(", ")
		}
		items := c.Elems[c.runs.first[k] : c.runs.first[k]+r.Len]
		if r.Times > 1 {
			sb.WriteString(strconv.Itoa(r.Times) + "{")
		}
		for i, e := range items {
			if i > 0 {
				sb.WriteString(", ")
			}
			sb.WriteString(e.String())
		}
		if r.Times > 1 {
			sb.WriteString("}")
		}
	}
	sb.WriteString("}")
	return sb.String()
}
