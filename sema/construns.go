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
// The runs are put in a normal form first (see normalizeSegs), so a value
// has one shape however it was reached, as far as that form goes, and a
// value with no repeat left is a plain one. Elems[0] is always the first
// element and Elems[len-1] the last (see Const.invalid).
func compactConst(elems []Const, runs []PatternRun) Const {
	var segs []seg
	start := 0
	for _, r := range runs {
		if r.Len < 1 || start+r.Len > len(elems) {
			break // a shape compactConst is never given
		}
		if r.Times > 0 {
			segs = append(segs, seg{elems[start : start+r.Len : start+r.Len], r.Times})
		}
		start += r.Len
	}
	return fromSegs(normalizeSegs(segs))
}

// fromSegs is the array constant of segs, already in normal form.
func fromSegs(segs []seg) Const {
	repeats := false
	n := 0
	for _, s := range segs {
		repeats = repeats || s.times > 1
		n += len(s.items)
	}
	items := make([]Const, 0, n)
	for _, s := range segs {
		items = append(items, s.items...)
	}
	if !repeats {
		return Const{Kind: ConstArray, Elems: items}
	}
	cr := &constRuns{runs: make([]PatternRun, len(segs)), ends: make([]int, len(segs)), first: make([]int, len(segs))}
	total, at := 0, 0
	for k, s := range segs {
		cr.runs[k] = PatternRun{Len: len(s.items), Times: s.times}
		cr.first[k] = at
		at += len(s.items)
		total += len(s.items) * s.times
		cr.ends[k] = total
	}
	return Const{Kind: ConstArray, Elems: items, runs: cr}
}

// seg is a block of items given times over, a run while compactConst puts
// runs in normal form. A seg given once is a literal.
type seg struct {
	items []Const
	times int
}

// normalizeSegs puts segs in a normal form, so that two shapes of one value
// mostly become the same shape: a value then prints and is compared in steps
// of its runs whichever way it was written ("'{8{1,2}}" and "'{4{1,2,1,2}}"
// are one value). The rules, applied until none changes anything:
//
//   - a block that is a shorter block repeated is that block given more times;
//   - adjacent literals are joined, and in a literal each stretch of an item
//     given over and over becomes a run of that item;
//   - adjacent segs with the same block are one seg;
//   - a run takes in a whole copy of its block from the literal on either side
//     of it, and moves left over a literal ending as its block does (the block
//     turning with it), so that repeats start as early as they can.
//
// Items are compared exactly (sameConst). The form is not canonical for every
// shape (a repeat inside a literal stretch is not looked for), but a value it
// misses is only compared in more steps and, when too large to list, shown
// in another text, never wrongly: Hash does not depend on the shape, and a
// value small enough to list is listed element by element.
func normalizeSegs(segs []seg) []seg {
	return normalizeSegsBy(segs, func(a, b Const) bool { return sameConst(a, b, 0) })
}

// normalizeSegsBy is normalizeSegs comparing items with same, which a test
// counts the calls to.
func normalizeSegsBy(segs []seg, same func(a, b Const) bool) []seg {
	sameBlock := func(a, b []Const) bool {
		if len(a) != len(b) {
			return false
		}
		for i := range a {
			if !same(a[i], b[i]) {
				return false
			}
		}
		return true
	}
	// Each pass leaves fewer segs or literal items, or moves a run left, so
	// this ends; the bound only guards against a rule this misses.
	for range 4*len(segs) + 8 {
		changed := false
		// Join adjacent literals, each group in one new slice, so that many
		// literals in a row cost what their items do.
		var joined []seg
		for i := 0; i < len(segs); {
			j := i + 1
			if segs[i].times == 1 {
				for j < len(segs) && segs[j].times == 1 {
					j++
				}
			}
			if j == i+1 {
				joined = append(joined, segs[i])
				i = j
				continue
			}
			n := 0
			for _, s := range segs[i:j] {
				n += len(s.items)
			}
			items := make([]Const, 0, n)
			for _, s := range segs[i:j] {
				items = append(items, s.items...)
			}
			joined = append(joined, seg{items, 1})
			changed = true
			i = j
		}
		var out []seg
		push := func(s seg) {
			if last := len(out) - 1; last >= 0 && sameBlock(out[last].items, s.items) {
				out[last].times += s.times
				changed = true
				return
			}
			out = append(out, s)
		}
		for _, s := range joined {
			if s.times < 1 || len(s.items) == 0 {
				continue
			}
			if p := primitiveRoot(s.items, same); p < len(s.items) {
				s = seg{s.items[:p:p], s.times * (len(s.items) / p)}
				changed = true
			}
			if s.times > 1 {
				push(s)
				continue
			}
			// Split a literal at each stretch of one item given twice or more.
			lit := 0
			for i := 0; i < len(s.items); {
				j := i + 1
				for j < len(s.items) && same(s.items[j], s.items[i]) {
					j++
				}
				if j-i >= 2 {
					if lit < i {
						push(seg{s.items[lit:i:i], 1})
					}
					push(seg{s.items[i : i+1 : i+1], j - i})
					changed = true
					lit = j
				}
				i = j
			}
			if lit < len(s.items) {
				push(seg{s.items[lit:len(s.items):len(s.items)], 1})
			}
		}
		// Runs take in whole blocks from the literals beside them and move
		// left over a literal ending as their block does.
		for k := 0; k < len(out); k++ {
			if out[k].times < 2 {
				continue
			}
			b := len(out[k].items)
			if k > 0 && out[k-1].times == 1 {
				l := &out[k-1]
				for len(l.items) >= b && sameBlock(l.items[len(l.items)-b:], out[k].items) {
					l.items = l.items[: len(l.items)-b : len(l.items)-b]
					out[k].times++
					changed = true
				}
				// Move the run left over the j items the literal ends with
				// that its block also ends with, in one step: the block turns
				// right by j and those items follow the run instead. (j < b,
				// whole copies having been taken in above.)
				j := 0
				for j < len(l.items) && j < b && same(l.items[len(l.items)-1-j], out[k].items[b-1-j]) {
					j++
				}
				if j > 0 {
					moved := out[k].items[b-j:]
					l.items = l.items[: len(l.items)-j : len(l.items)-j]
					turned := make([]Const, 0, b)
					out[k].items = append(append(turned, moved...), out[k].items[:b-j]...)
					if k+1 < len(out) && out[k+1].times == 1 {
						out[k+1].items = append(append(make([]Const, 0, j+len(out[k+1].items)), moved...), out[k+1].items...)
					} else {
						out = slicesInsert(out, k+1, seg{moved[:j:j], 1})
					}
					changed = true
				}
			}
			if k+1 < len(out) && out[k+1].times == 1 {
				l := &out[k+1]
				for len(l.items) >= b && sameBlock(l.items[:b], out[k].items) {
					l.items = l.items[b:]
					out[k].times++
					changed = true
				}
			}
		}
		segs = segs[:0:0]
		for _, s := range out {
			if len(s.items) > 0 {
				segs = append(segs, s)
			}
		}
		if !changed {
			return segs
		}
	}
	return segs
}

// slicesInsert inserts s into segs at i.
func slicesInsert(segs []seg, i int, s seg) []seg {
	segs = append(segs, seg{})
	copy(segs[i+1:], segs[i:])
	segs[i] = s
	return segs
}

// primitiveRoot is the length of the shortest block that items are some
// number of copies of (len(items) when there is none), found with the
// prefix function of Knuth, Morris and Pratt in O(len) comparisons.
func primitiveRoot(items []Const, same func(a, b Const) bool) int {
	n := len(items)
	if n < 2 {
		return n
	}
	fail := make([]int, n)
	for i := 1; i < n; i++ {
		k := fail[i-1]
		for k > 0 && !same(items[i], items[k]) {
			k = fail[k-1]
		}
		if same(items[i], items[k]) {
			k++
		}
		fail[i] = k
	}
	if p := n - fail[n-1]; p < n && n%p == 0 {
		return p
	}
	return n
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
	// Items that were different may have become alike (a conversion that
	// truncates), so the runs are put in normal form again.
	return compactConst(items, c.runs.runs)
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
	if sameConst(c.Elem(i), v, 0) {
		return c
	}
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

// walker reads the elements of an array value in order, a run at a time:
// moving forward is a step to the next run, never a search, so a walk over
// a compact value costs what one over its plain form does.
type walker struct {
	c     Const
	k     int // the run holding the position, for a compact value
	start int // the elements before run k
}

// stretch is the elements of a span, read one after another: items[j] is
// the next, and j goes back to 0 at the end of items (a repeated block).
type stretch struct {
	items []Const
	j     int
}

func (s *stretch) next() Const {
	e := s.items[s.j]
	if s.j++; s.j == len(s.items) {
		s.j = 0
	}
	return e
}

// span is the stretch from pos, at or after the last position asked, to the
// end of the run holding it: how many elements it has, the period they
// repeat with (as many as there are when they do not), and its elements.
func (w *walker) span(pos int) (n, period int, s stretch) {
	c := w.c
	if c.runs == nil {
		n = len(c.Elems) - pos
		return n, n, stretch{items: c.Elems[pos:]}
	}
	for pos >= c.runs.ends[w.k] {
		w.start = c.runs.ends[w.k]
		w.k++
	}
	r := c.runs.runs[w.k]
	items := c.Elems[c.runs.first[w.k] : c.runs.first[w.k]+r.Len]
	n = c.runs.ends[w.k] - pos
	period = n
	if r.Times > 1 {
		period = r.Len
	}
	return n, period, stretch{items: items, j: (pos - w.start) % r.Len}
}

// eachPair calls f with the elements at the same positions of x and y, which
// have the same Len, until f returns false, but only once for each pair of
// items that repeat together: where x repeats a block of p elements and y one
// of q, the pairs repeat every lcm(p, q) elements, so two values given by a
// few runs are compared in a few calls, whatever their length. f is given the
// position of the elements it is called with. Both values are walked in
// order (see walker), so a plain value against a compact one costs what two
// plain ones do.
func eachPair(x, y Const, f func(pos int, a, b Const) bool) {
	if x.runs == nil && y.runs == nil {
		for i := range min(len(x.Elems), len(y.Elems)) {
			if !f(i, x.Elems[i], y.Elems[i]) {
				return
			}
		}
		return
	}
	n := min(x.Len(), y.Len())
	wx, wy := &walker{c: x}, &walker{c: y}
	for pos := 0; pos < n; {
		nx, px, sx := wx.span(pos)
		ny, py, sy := wy.span(pos)
		m := min(nx, ny)
		look := m
		if px < m && py < m {
			// Periods are at most maxElems, so the product does not overflow.
			if l := px / gcd(px, py) * py; l < m {
				look = l
			}
		}
		for i := range look {
			if !f(pos+i, sx.next(), sy.next()) {
				return
			}
		}
		pos += m
	}
}

func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

// cells counts the Consts that hold the elements of c one by one, through
// nested arrays and structs (a compact array's items, not its elements),
// stopping once there are more than limit.
func (c Const) cells(limit int) int {
	if c.Kind != ConstArray && c.Kind != ConstAssoc {
		return 0
	}
	n := len(c.Elems) + len(c.Keys)
	for _, e := range c.Elems {
		if n > limit {
			break
		}
		n += e.cells(limit - n)
	}
	return n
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

// runForm is c in the normal form of its runs: a plain array is put in it
// first.
func (c Const) runForm() Const {
	if c.runs == nil && len(c.Elems) > 0 {
		return compactConst(c.Elems, []PatternRun{{Len: len(c.Elems), Times: 1}})
	}
	return c
}

// compactString shows a compact array too long to list, a run given many
// times as "n{...}" (the form of a replication, LRM 10.9.1). The arrays
// inside it are shown the same way, whatever their own size: a table of many
// small rows each different would otherwise be listed value by value.
func (c Const) compactString() string {
	var sb strings.Builder
	sb.WriteString("'{")
	// An aggregate item held in several places (rows sharing one slice) is
	// shown once and its text reused.
	type ident struct {
		p *Const
		r *constRuns
		n int
	}
	shown := map[ident]string{}
	text := func(e Const) string {
		if e.Kind != ConstArray || len(e.Elems) == 0 {
			return e.String()
		}
		id := ident{&e.Elems[0], e.runs, len(e.Elems)}
		t, ok := shown[id]
		if !ok {
			t = e.runForm().compactString()
			shown[id] = t
		}
		return t
	}
	runs := []PatternRun{{Len: len(c.Elems), Times: 1}}
	first := []int{0}
	if c.runs != nil {
		runs, first = c.runs.runs, c.runs.first
	}
	for k, r := range runs {
		if k > 0 {
			sb.WriteString(", ")
		}
		items := c.Elems[first[k] : first[k]+r.Len]
		if r.Times > 1 {
			sb.WriteString(strconv.Itoa(r.Times) + "{")
		}
		for i, e := range items {
			if i > 0 {
				sb.WriteString(", ")
			}
			sb.WriteString(text(e))
		}
		if r.Times > 1 {
			sb.WriteString("}")
		}
	}
	sb.WriteString("}")
	return sb.String()
}
