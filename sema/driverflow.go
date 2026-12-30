package sema

import (
	"math"
	"slices"

	"github.com/jfetkotto/svparse/v2/ast"
)

// Where control can go in a process or function. After each statement it falls through,
// or it leaves a block, loop or the whole for what comes after that (LRM 9.6.2, 12.8), and
// what comes after a statement with branches is what comes after any of them. A statement
// that nothing comes to is not run. A condition that varies as the design runs may go
// either way, so an exit under it adds a place that is come to and leaves none out.
//
// bodyFlow has that for the whole text at once, outside of loops. What is in a loop is run in
// some of its iterations and not in others, so that takes a walk for each write (see
// loopWalk). The two have the same rule.

// reach says what is known of whether a place is come to.
type reach uint8

const (
	notRun  reach = iota // whatever the parameters are
	mayRun               // parameters without values decide, or it was too much work to see
	isRun                // or it varies as the design runs
	atFirst = isRun
)

// bodyFlow is what is come to in one body: from from[i] on, in the order of the text, is[i].
// In a loop it is that for the loop.
type bodyFlow struct {
	from []int
	is   []reach
}

// at is that of the place n.
func (f *bodyFlow) at(n int) reach {
	i, found := slices.BinarySearch(f.from, n)
	if !found {
		i--
	}
	if i < 0 {
		return atFirst
	}
	return f.is[i]
}

func (f *bodyFlow) set(n int, r reach) {
	last := len(f.from) - 1
	switch {
	case last >= 0 && f.from[last] == n:
		f.is[last] = r
	case last < 0 || f.is[last] != r:
		f.from, f.is = append(f.from, n), append(f.is, r)
	}
}

// flowWalk makes a bodyFlow, in one go through the exits of t.
type flowWalk struct {
	bodyFlow
	c *checker
	t *guardTree
	// landing is where what was left goes on, the first one last: each is the end of a
	// block or loop around the place that the walk is at.
	landing []landing
}

type landing struct {
	n  int
	is reach
}

// flow is that of t. It has work of its own, so that it does not depend on which write
// is asked about first.
func (c *checker) flow(t *guardTree) *bodyFlow {
	if f, ok := c.flows[t]; ok {
		return f
	}
	w := &flowWalk{c: c, t: t}
	if len(t.in) > 0 {
		evals := c.evals
		c.evals = c.workOf(t)
		w.land(math.MaxInt, w.run(t.in, atFirst))
		c.evals = evals
	}
	keepIn(&c.flows, t, &w.bodyFlow)
	return &w.bodyFlow
}

// workOf is the work for x, which many writes share.
func (c *checker) workOf(x any) *work {
	switch {
	case c.design != nil:
		return c.design.evalsOf(x)
	case c.evals != nil:
		return newWork(c.evals.shared)
	}
	return nil
}

// run goes through xs, which are in one sequence, from where they are come to as now says.
// The result is that for what is after them.
func (w *flowWalk) run(xs []inner, now reach) reach {
	for i := 0; i < len(xs); {
		x, first := xs[i], i
		i++
		if x.e != nil {
			if now = w.land(x.e.n, now); now != notRun {
				w.leave(x.e.until, now)
				if x.e.may {
					continue
				}
				now = notRun
				w.set(x.e.n, now)
			}
			continue
		}
		for i < len(xs) && xs[i].g != nil && xs[i].g.n == x.g.n {
			i++
		}
		if now = w.land(x.g.from, now); now == notRun {
			continue
		}
		if isLoop(x.g.n) {
			now = w.loop(x.g, now)
		} else {
			now = w.branches(xs[first:i], now)
		}
		now = w.land(x.g.stmt.to, now)
		w.set(x.g.stmt.to, now)
	}
	return now
}

// branches is run for those of one statement, each from where the statement is come to.
func (w *flowWalk) branches(xs []inner, now reach) reach {
	after, other := notRun, isRun // other is for a branch that is not in xs
	all := waitsForAll(xs[0].g.n)
	least := now
	branches := make([]int, 0, len(xs))
	for _, x := range xs {
		branches = append(branches, x.g.branch)
		v := verdict{may: true}
		if w.c.evals.do(1) {
			v = w.c.passes(x.g.guard)
		}
		in := now
		switch {
		case !v.may:
			in = notRun
		case !v.known:
			in, other = min(now, mayRun), min(other, mayRun)
		case v.must:
			other = notRun
		}
		w.set(x.g.from, in)
		end := w.land(x.g.to, w.run(x.g.in, in))
		after, least = max(after, end), min(least, end)
		w.set(x.g.to, now)
	}
	if all {
		return least
	}
	if other = min(now, other); other > after {
		switch covers, known := w.c.covers(xs[0].g.guard, branches); {
		case !known:
			after = max(after, min(other, mayRun))
		case !covers:
			after = other
		}
	}
	return after
}

// loop is run for the loop l, with work of its own: it does not keep others from being
// looked at.
func (w *flowWalk) loop(l *guarded, now reach) reach {
	ends, lands := false, false
	for _, e := range l.leaves {
		ends = ends || !e.may && (e.within == nil || e.within.from < l.from)
		lands = lands || e.until < math.MaxInt
	}
	if !ends && !lands {
		return now
	}
	evals := w.c.evals
	w.c.evals = w.c.workOf(l)
	after, may, why := w.c.leaves(l, w.t)
	w.c.evals = evals
	if why != worked {
		for _, e := range l.leaves {
			w.leave(e.until, min(now, mayRun))
		}
		if ends {
			now = min(now, mayRun)
		}
		return now
	}
	for _, r := range may {
		if r.loop == nil {
			w.leave(r.until, now)
		}
	}
	if !after {
		return notRun
	}
	return now
}

// leave notes that what is from until on is come to as is says, by an exit.
func (w *flowWalk) leave(until int, is reach) {
	if until == math.MaxInt {
		return
	}
	i := len(w.landing)
	for i > 0 && w.landing[i-1].n < until {
		i--
	}
	if i > 0 && w.landing[i-1].n == until {
		w.landing[i-1].is = max(w.landing[i-1].is, is)
		return
	}
	w.landing = slices.Insert(w.landing, i, landing{until, is})
}

// land is now for the place n, with the exits that go on before it.
func (w *flowWalk) land(n int, now reach) reach {
	for len(w.landing) > 0 {
		last := w.landing[len(w.landing)-1]
		if last.n > n {
			break
		}
		w.landing = w.landing[:len(w.landing)-1]
		if last.is > now {
			now = last.is
			w.set(last.n, now)
		}
	}
	return now
}

// waitsForAll reports whether what is after n is come to only once each of its branches is
// done: a disable in one of a block around them all ends that too (LRM 9.3.2, 9.6.2).
func waitsForAll(n ast.Node) bool {
	b, ok := n.(*ast.Block)
	return ok && b.Fork && b.Join == "join"
}

// mayCover reports whether n branches of the statement s may be all that it has, one of
// which is run.
func mayCover(s ast.Node, n int) bool {
	switch s := s.(type) {
	case *ast.If:
		return n == 2
	case *ast.ImmediateAssert:
		return n == 2 && s.Deferred == "" // the others go on before their action (LRM 16.4)
	case *ast.WaitOrder:
		return n == 2 // LRM 15.5.4
	case *ast.Wait:
		return true // it goes no further without what it waits for (LRM 9.4.3)
	case *ast.Case:
		return n == len(s.Items) && (!s.Matches || defaultItem(s) >= 0)
	case *ast.RandCase:
		return n > 0 // the others may have no weight
	case *ast.Block:
		return s.Fork && (s.Join == "join" || s.Join == "join_any" && n == len(s.Decls)+len(s.Stmts))
	}
	return false
}

// maxCoverWidth is the most bits of a case expression whose items are counted.
const maxCoverWidth = 12

// covers reports whether one of branches, of the statement that g is on, is run each time. known is not set if parameters without values decide it.
// A case without a default has to name every value of an expression of type bit or the
// like: one of four states may be x (LRM 12.5).
func (c *checker) covers(g guard, branches []int) (covers, known bool) {
	if !mayCover(g.n, len(branches)) {
		return false, true
	}
	if s, ok := g.n.(*ast.RandCase); ok {
		return c.picks(g.s, s, branches)
	}
	s, ok := g.n.(*ast.Case)
	if !ok || defaultItem(s) >= 0 {
		return true, true
	}
	be, _ := c.in.Query(g.s, s.Subject)
	if be == nil {
		return false, true
	}
	t := be.Type()
	bits, ok := Bits(t)
	if !ok || !IsIntegral(t) || IsFourState(t) || IsSigned(t) || bits > maxCoverWidth {
		return false, true
	}
	seen := map[int64]bool{}
	known = true
	for i := range s.Items {
		for _, e := range s.Items[i].Exprs {
			if !c.evals.do(1) {
				return false, false
			}
			val, is := c.decided(g.s, e)
			known = known && is
			if v, ok := val.Int64(); ok && !val.Invalid() && val.Kind == ConstInt && val.Int.IsKnown() && v >= 0 && v < 1<<bits {
				seen[v] = true
			}
		}
	}
	if len(seen) == 1<<bits {
		return true, true
	}
	return false, known
}

// picks reports whether n, in scope s, takes one of branches each time: it does if no other
// has a weight, and the sum of theirs is not zero in the width of the widest (LRM 18.16).
// known is as in covers.
func (c *checker) picks(s *Scope, n *ast.RandCase, branches []int) (picks, known bool) {
	known = true
	only := true
	sum, width := int64(0), 0
	for i := range n.Items {
		if !c.evals.do(1) {
			return false, false
		}
		val, is := c.decided(s, n.Items[i].Weight)
		known = known && is
		v, ok := val.Int64()
		if !ok || val.Invalid() || val.Kind != ConstInt || !val.Int.IsKnown() || v < 0 || v > math.MaxInt32 {
			return false, known
		}
		only = only && (v == 0 || slices.Contains(branches, i))
		sum, width = sum+v, max(width, val.Int.Width())
	}
	return only && sum > 0 && (width > 32 || sum < 1<<width), true
}
