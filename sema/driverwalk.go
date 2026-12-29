package sema

import (
	"cmp"
	"math"
	"slices"

	"github.com/jfetkotto/svparse/v2/ast"
)

// The elements that a write in loops comes to. Mostly those are all that its indexes
// take, each by itself, and selectStep has them. They are not where two selects follow
// one variable ("m[i][i]"), where the values of one loop depend on another ("j < i"), or
// where a condition or a break on the variable of a loop leaves some out. The loops are
// then gone through iteration by iteration, with only what decides on the write: the
// conditions around it, and what may leave a loop or block before it, with the conditions
// and loops around that. What varies as the design runs may go either way, so a write is
// left out only where constants alone say that it is not made.

// resume says where a break or the like goes on: in the body of loop, or outside all loops
// for nil, from until on (see exit).
type resume struct {
	loop  *guarded
	until int
}

// walkNode is what decides on the write, or the write: a guard with those in it, in the
// order of the text, or an exit.
type walkNode struct {
	walkGuard // of a guard
	n         int
	in        []*walkNode
	exit      *exit // of an exit
	beside    bool  // it may come after the write, or not (see exit.beside)

	loop  bool
	first int // of the variables of a loop, the place in vars
	own   int // how many it has; none if the values are not worked out
	// once is set for a loop that does the same in each iteration: nothing asks for the
	// values of its variables. within is a loop that others around it decide on.
	once   bool
	within *plainLoop
}

// walkGuard is a guard with what is known of it before the walk.
type walkGuard struct {
	*guarded
	vars  []*Symbol  // of the loops around it and its own, by their places
	plain *indexExpr // the condition of one that is run where that is not 0, or nil
	fixed *verdict   // of one that is on no variable of a loop
}

// plainLoop is a loop that others around it decide on by plain arithmetic.
type plainLoop struct {
	counter
	start, stop *indexExpr
	run         loopRun
}

// walkSelect is a select of the part written: with loop variables in its index, or as
// it is in every iteration.
type walkSelect struct {
	step
	x     ast.Expr
	es    []ast.Expr // with loop variables
	plain []*indexExpr
}

// loopWalk goes through the iterations of the loops around one write.
type loopWalk struct {
	c     *checker
	nodes []*walkNode
	at    place
	in    *iteration
	sels  []walkSelect
	scope *Scope   // of the selects
	vary  int      // how many of sels have loop variables
	depth int      // how many variables the loops around the write have
	may   []resume // where what was left goes on, and has not yet

	parts []span // vary for each part
	comes bool   // the write is made in some iteration
	why   reason // worked, or what ended the walk
	steps int
	// enough is set once more iterations cannot change what is found.
	enough bool
	// unknown and ends are the loop variables and selects that turned out in the walk not
	// to be worked out, and again is set for it to start again with one more.
	unknown map[*Symbol]bool
	ends    map[ast.Expr]step
	again   bool
}

// walkLoops goes through the loops around p, a place in t, which is where a part is
// written with the selects sels, of scope s, or none. It returns the parts written, and
// whether p is come to at all. Without t the conditions and exits are left aside.
func (c *checker) walkLoops(p place, t *guardTree, s *Scope, sels []ast.Expr) (parts [][]step, comes bool, why reason) {
	unknown, ends := map[*Symbol]bool{}, map[ast.Expr]step{}
	for {
		w := &loopWalk{c: c, at: p, scope: s, unknown: unknown, ends: ends}
		if w.prepare(t, sels); w.why != worked {
			return nil, false, w.why
		}
		if !w.again {
			w.run(w.nodes, nil)
		}
		switch {
		case w.again:
			continue
		case w.why != worked:
			return nil, false, w.why
		}
		if len(sels) == 0 || !w.comes {
			return nil, w.comes, worked
		}
		parts, why = w.result()
		return parts, true, why
	}
}

// before is the exits that may keep what is at p in t from being run, and those that may
// keep one of them from it, in order.
func (c *checker) before(p place, t *guardTree) []*exit {
	top := c.outermost(t)
	n, _ := slices.BinarySearchFunc(top, p.n, func(e *exit, n int) int { return cmp.Compare(e.n, n) })
	var out []*exit
	first := p.n // of those found
	for _, e := range slices.Backward(top[:n]) {
		if e.until > p.n && (e.until < math.MaxInt || e.sure(p)) || e.until > first && first < p.n {
			out = append(out, e)
			first = e.n
		}
	}
	seen := map[*guarded]bool{}
	from := func(g *guarded) {
		for l := g.innerLoop(); l != nil && !seen[l]; l = l.up.innerLoop() {
			seen[l] = true
			out = append(out, t.exits[l]...)
		}
	}
	from(p.g)
	for i := 0; i < len(out); i++ {
		from(out[i].g)
	}
	slices.SortFunc(out, func(a, b *exit) int { return cmp.Compare(a.n, b.n) })
	return slices.Compact(out)
}

// outermost is the exits of t that may leave something out outside all loops, without
// those that are never taken, and those that one before them leaves out. It spares a long
// function that returns in many places a walk through all of them for each write.
func (c *checker) outermost(t *guardTree) []*exit {
	top := t.exits[nil]
	if len(top) == 0 {
		return nil
	}
	if out, ok := c.outer[t]; ok {
		return out
	}
	if c.verdicts == nil {
		c.verdicts = map[guardAt]verdict{}
	}
	var out []*exit
	gone := 0      // what is before this is left out
	var open *exit // the last one that parameters without values decide
	var openTo int // and what it leaves out if they do
	for _, e := range top {
		if e.n < gone || open != nil && e.n < openTo && e.until <= open.until {
			continue
		}
		v, inLoop := verdict{true, true, true}, false
		for g := e.g; g != nil; g = g.up {
			inLoop = inLoop || isLoop(g.n)
		}
		for g := e.g; g != e.varies && !inLoop && v.may; g = g.up {
			if !c.evals.do(1) {
				return top // the next to ask has more left
			}
			in := c.passes(g.guard)
			v = verdict{in.may, v.must && in.must, v.known && in.known}
		}
		if !v.may {
			continue
		}
		out = append(out, e)
		if inLoop {
			continue
		}
		to := e.until
		if e.varies != nil {
			to = min(to, e.varies.to)
		}
		if e.fork != nil {
			to = min(to, e.fork.to)
		}
		if !v.known {
			open, openTo = e, to
		} else if v.must {
			gone = to
		}
	}
	keepIn(&c.outer, t, out)
	return out
}

// prepare sets up the nodes and the selects.
func (w *loopWalk) prepare(t *guardTree, sels []ast.Expr) {
	var exits []*exit
	if t != nil {
		exits = w.c.before(w.at, t)
		if !w.c.evals.do(len(exits) / nodesPerWork) {
			w.why = limited
			return
		}
	}
	most := 0          // variables at once
	var here []*Symbol // around the write
	var open []*walkNode
	add := func(p place, x *walkNode) {
		var way []*guarded
		for g := p.g; g != nil; g = g.up {
			if t != nil || isLoop(g.n) {
				way = append(way, g)
			}
		}
		slices.Reverse(way)
		k := 0
		for k < len(open) && k < len(way) && open[k].guarded == way[k] {
			k++
		}
		open = open[:k]
		put := func(x *walkNode) {
			to := &w.nodes
			if len(open) > 0 {
				to = &open[len(open)-1].in
			}
			*to = append(*to, x)
		}
		for _, g := range way[k:] {
			l := &walkNode{walkGuard: walkGuard{guarded: g}, n: g.from}
			if len(open) > 0 {
				l.vars = open[len(open)-1].vars
			}
			if l.first = len(l.vars); isLoop(g.n) {
				w.loop(l)
				most = max(most, len(l.vars))
			}
			put(l)
			open = append(open, l)
		}
		if put(x); x.exit == nil && len(open) > 0 {
			here = open[len(open)-1].vars
		}
	}
	i := 0
	for ; i < len(exits) && exits[i].n < w.at.n; i++ {
		add(exits[i].place, &walkNode{n: exits[i].n, exit: exits[i], beside: exits[i].beside(w.at)})
	}
	add(w.at, &walkNode{n: w.at.n})
	for ; i < len(exits); i++ {
		add(exits[i].place, &walkNode{n: exits[i].n, exit: exits[i], beside: exits[i].beside(w.at)})
	}
	w.depth = len(here)
	w.in = newIteration(w.c, make([]*Symbol, most))
	w.each(func(x *walkNode) {
		if t == nil {
			x.fixed = &verdict{may: true, known: true}
		} else if x.own == 0 {
			w.ready(x)
		}
	})
	for _, x := range sels {
		sel := walkSelect{x: x}
		if st, ok := w.ends[x]; ok {
			sel.step = st
		} else if es := indexes(x); w.c.static(w.scope, es) && len(loopVars(w.scope, es)) > 0 {
			if slices.ContainsFunc(loopVars(w.scope, es), func(v *Symbol) bool { return !slices.Contains(here, v) }) {
				sel.step = step{end: true}
			} else {
				sel.es, sel.plain = es, w.c.plainIndexes(w.scope, es, here)
				w.vary++
			}
		} else {
			sel.step = w.c.selectStep(w.scope, x)
		}
		w.sels = append(w.sels, sel)
		if sel.end || sel.unknown {
			break
		}
	}
	if !w.sameEach(len(exits) > 0) {
		w.why = limited
	}
}

// nodesPerWork is how many exits are prepared for one unit of work (see ownWork).
const nodesPerWork = 4

// loop sets up l, a loop with the variables of those around it.
func (w *loopWalk) loop(l *walkNode) {
	around := l.vars
	l.loop, l.vars = true, slices.Clip(around)
	for _, v := range w.c.headerVars(l.guarded.n) {
		if !w.unknown[v] {
			l.vars = append(l.vars, v)
			l.own++
		}
	}
	n, ok := l.guarded.n.(*ast.For)
	if !ok {
		return
	}
	if l.own < len(n.InitDecls) || l.own == 0 {
		l.vars, l.own = around, 0 // one may decide on the others
	}
	if l.own == 1 && len(w.c.control(n, w.scopeOf(n)).outer) > 0 {
		l.within = w.c.plainLoop(n, l.vars[l.first], around)
	}
}

// each calls f for each guard and loop, those around others first.
func (w *loopWalk) each(f func(*walkNode)) {
	var in func([]*walkNode)
	in = func(xs []*walkNode) {
		for _, x := range xs {
			if x.guarded != nil {
				f(x)
				in(x.in)
			}
		}
	}
	in(w.nodes)
}

// indexes is the index of the select e, or the two of a part-select.
func indexes(e ast.Expr) []ast.Expr {
	switch x := e.(type) {
	case *ast.Index:
		return []ast.Expr{x.Index}
	case *ast.RangeSelect:
		return []ast.Expr{x.Left, x.Right}
	}
	return nil
}

// static is staticIndex of all of es.
func (c *checker) static(s *Scope, es []ast.Expr) bool {
	return !slices.ContainsFunc(es, func(e ast.Expr) bool { return !c.staticIndex(s, e) })
}

// headerVars is the variables that the loop n declares.
func (c *checker) headerVars(n ast.Node) []*Symbol {
	var names []string
	switch n := n.(type) {
	case *ast.For:
		for _, d := range n.InitDecls {
			if v, ok := d.(*ast.Variable); ok {
				names = append(names, v.Name)
			}
		}
	case *ast.Foreach:
		names = n.Vars
	}
	s, ok := c.m.ScopeOf(n)
	if !ok {
		return nil
	}
	var out []*Symbol
	for _, name := range names {
		if sym, ok := s.Own(name); ok && name != "" && (sym.Kind == SymLoopVar || loopVariable(sym)) {
			out = append(out, sym)
		}
	}
	return out
}

// ready works out what it can of g before the walk.
func (w *loopWalk) ready(g *walkNode) {
	if g.open == neverDecide && !g.has(w.at.n) {
		g.fixed = &verdict{may: true, known: true}
		return
	}
	es := g.conditions()
	if len(loopVars(g.s, es)) == 0 {
		if w.c.verdicts == nil {
			w.c.verdicts = map[guardAt]verdict{}
		}
		v := w.c.passes(g.guard)
		g.fixed = &v
		return
	}
	switch n := g.guarded.n.(type) {
	case *ast.If:
		if n.Pattern != nil {
			return
		}
	case *ast.Conditional, *ast.Binary, *ast.While, *ast.Wait, *ast.ImmediateAssert:
	default:
		return
	}
	if !slices.ContainsFunc(loopVars(g.s, es), func(v *Symbol) bool { return !slices.Contains(g.vars, v) }) && w.c.static(g.s, es) {
		g.plain = w.c.plainCondition(g.s, es[0], g.vars)
	}
}

// verdict is that on g in this iteration. One that rests on parameters without values ends
// the walk: only an instance can say what is run.
func (w *loopWalk) verdict(g *walkNode) verdict {
	if g.plain != nil {
		if v, ok := g.plain.value(w.in.vals); ok {
			w.count()
			runs := v != 0
			if b, isBinary := g.guarded.n.(*ast.Binary); g.branch == 1 || isBinary && b.Op == "||" {
				runs = !runs
			}
			return verdict{runs, runs, true}
		}
	}
	var v verdict
	if g.fixed != nil {
		v = *g.fixed
	} else {
		if !w.c.evals.do(guardWork) {
			w.why = limited
			return verdict{}
		}
		v = w.in.checker(len(g.vars)).passes(g.guard)
	}
	if w.c.evals != nil && w.c.evals.out {
		w.why = limited
	} else if !v.known {
		w.why = undecided
	}
	return v
}

// count takes the work for one step of plain arithmetic.
func (w *loopWalk) count() {
	if w.steps++; w.steps%plainPerWork == 0 && !w.c.evals.do(1) {
		w.why = limited
	}
}

func (w *loopWalk) stopped() bool { return w.why != worked || w.again || w.enough }

// run goes through xs, which are in the body of loop, from where they are come to on. It
// reports whether what is after them is.
func (w *loopWalk) run(xs []*walkNode, loop *guarded) bool {
	live := true
	for _, x := range xs {
		if w.stopped() {
			return live
		}
		if live = w.landed(loop, x.n) || live; !live {
			continue
		}
		switch {
		case x.exit != nil:
			w.count()
			if r := (resume{x.exit.to, x.exit.until}); !slices.Contains(w.may, r) {
				w.may = append(w.may, r)
			}
			live = x.beside
		case x.guarded == nil:
			w.write()
		case x.loop && x.own > 0:
			live = w.iterate(x)
		default:
			v := w.verdict(x)
			if w.stopped() || !v.may {
				continue
			}
			in := loop
			if x.loop {
				in = x.guarded
			}
			after := w.run(x.in, in)
			if x.loop { // what a second iteration does is no more than the first
				after = w.landed(in, math.MaxInt) || after
			}
			live = after || !v.must
		}
	}
	return live
}

// landed reports whether an exit goes on in the body of loop before n, and has not until
// now.
func (w *loopWalk) landed(loop *guarded, n int) bool {
	was := len(w.may)
	w.may = slices.DeleteFunc(w.may, func(r resume) bool { return r.loop == loop && r.until <= n })
	return len(w.may) < was
}

// iterate is run for each iteration of l.
func (w *loopWalk) iterate(l *walkNode) bool {
	if !w.enter(l) {
		return true
	}
	for more := true; more; more = !l.once && w.next(l) {
		if w.count(); w.stopped() {
			break
		}
		if after := w.run(l.in, l.guarded); !w.landed(l.guarded, math.MaxInt) && !after {
			return false
		}
	}
	return true
}

// enter gives the variables of l their first values. It is false if there are none.
func (w *loopWalk) enter(l *walkNode) bool {
	for i := l.first; i < l.first+l.own; i++ {
		v := l.vars[i]
		w.in.place(i, v)
		r, why := w.c.loopValues(v)
		if why == nestedLoop {
			r, why = w.runWithin(l, v)
		}
		switch why {
		case worked, noValue:
		case varies, nestedLoop:
			w.unknown[v], w.again = true, true
			return false
		default:
			w.why = why
			return false
		}
		if len(r.values) == 0 {
			return false
		}
		w.in.values[i] = r
		w.in.set(i, 0)
	}
	return true
}

// runWithin is the values of v, the variable of l, in this iteration of the loops around
// it.
func (w *loopWalk) runWithin(l *walkNode, v *Symbol) (loopRun, reason) {
	if p := l.within; p != nil {
		start, ok := p.start.value(w.in.vals)
		stop, also := p.stop.value(w.in.vals)
		if ok && also {
			vs, why := p.counter.run(w.c, p.run.values[:0], start, stop)
			if p.run.values = vs; why != noValue {
				w.count()
				return p.run, why
			}
		}
	}
	n, ok := v.Scope.Node.(*ast.For)
	if !ok {
		return loopRun{}, varies
	}
	return w.in.checker(l.first).forValues(v, n)
}

// plainLoop is that of n, whose only variable is v, or nil. vars are those of the loops
// around it.
func (c *checker) plainLoop(n *ast.For, v *Symbol, vars []*Symbol) *plainLoop {
	d, ok := v.Decl.(*ast.Variable)
	if !ok || !plainVariable(v) || d.InitialExpr == nil {
		return nil
	}
	p := &plainLoop{run: loopRun{width: 32, signed: true}}
	if p.counter, ok = c.counter(v, n, p.run); !ok {
		return nil
	}
	if slices.Contains(loopVars(v.Scope, []ast.Expr{p.limit}), v) {
		return nil
	}
	if p.start = c.plainWhole(v.Scope, d.InitialExpr, vars); p.start == nil {
		return nil
	}
	if p.stop = c.plainWhole(v.Scope, p.limit, vars); p.stop == nil {
		return nil
	}
	return p
}

// sameEach sets once for the loops that do the same in each iteration, and reports
// whether there is work for as many iterations as the others have together. With exits one
// may be left early.
func (w *loopWalk) sameEach(exits bool) bool {
	asked := map[*Symbol]bool{}
	ask := func(s *Scope, es []ast.Expr) {
		for _, v := range loopVars(s, es) {
			asked[v] = true
		}
	}
	w.each(func(x *walkNode) {
		if n, ok := x.guarded.n.(*ast.For); ok {
			for _, v := range w.c.control(n, w.scopeOf(n)).outer {
				asked[v] = true
			}
		} else if x.fixed == nil {
			ask(x.s, x.conditions())
		}
	})
	for i := range w.sels {
		ask(w.scope, w.sels[i].es)
	}
	total := int64(1)
	w.each(func(l *walkNode) {
		if l.own == 0 {
			return
		}
		vars := l.vars[l.first:]
		if l.once = !slices.ContainsFunc(vars, func(v *Symbol) bool { return asked[v] }); l.once || exits {
			return
		}
		for _, v := range vars {
			r, why := w.c.loopValues(v)
			if why == worked {
				total = min(maxCombinations, total*max(1, int64(len(r.values))))
			}
			if _, isFor := l.guarded.n.(*ast.For); isFor {
				break // they go together
			}
		}
	})
	// One that others around it say how often to run may be done sooner.
	return exits || w.c.evals.has(int(total)/plainPerWork)
}

func (w *loopWalk) scopeOf(n ast.Node) *Scope { s, _ := w.c.m.ScopeOf(n); return s }

// next goes on to the next iteration of l.
func (w *loopWalk) next(l *walkNode) bool {
	if _, isFor := l.guarded.n.(*ast.For); isFor {
		for i := l.first; i < l.first+l.own; i++ {
			if w.in.at[i]+1 >= len(w.in.values[i].values) {
				return false
			}
			w.in.set(i, w.in.at[i]+1)
		}
		return true
	}
	for i := l.first + l.own - 1; i >= l.first; i-- { // the last dimension goes first (LRM 12.7.3)
		if w.in.at[i]+1 < len(w.in.values[i].values) {
			w.in.set(i, w.in.at[i]+1)
			return true
		}
		w.in.set(i, 0)
	}
	return false
}

// write is an iteration that comes to the write.
func (w *loopWalk) write() {
	if w.count(); w.stopped() {
		return
	}
	w.comes = true
	if len(w.sels) == 0 {
		w.enough = true
		return
	}
	n := len(w.parts)
	for i := range w.sels {
		s := &w.sels[i]
		if s.es == nil {
			continue
		}
		var at [2]int64
		ok := s.plain != nil
		for k := 0; ok && k < len(s.plain); k++ {
			at[k], ok = s.plain[k].value(w.in.vals)
		}
		if !ok {
			cost := valueWork
			if slices.ContainsFunc(s.es, holdsCall) {
				cost = callWork
			}
			for k, e := range s.es {
				if !w.c.evals.do(cost) {
					w.why = limited
					return
				}
				var why reason
				if at[k], why = w.in.index(w.scope, e, w.depth); why != worked {
					w.fail(s, why)
					return
				}
			}
		}
		sp, ok := selected(s.x, at[:len(s.es)])
		if !ok {
			w.fail(s, noValue)
			return
		}
		w.parts = append(w.parts, sp)
	}
	if w.vary == 0 {
		w.enough = true // all are as this one
		return
	}
	// Most often it follows on from the one before.
	if n >= w.vary {
		last, now := w.parts[n-w.vary:n], w.parts[n:]
		if slices.Equal(last[:w.vary-1], now[:w.vary-1]) && last[w.vary-1].add(now[w.vary-1]) {
			w.parts = w.parts[:n]
			return
		}
	}
	if !spend(w.c.spans, 1) {
		w.why = limited
	}
}

// fail starts the walk again with the select s as one that is not worked out.
func (w *loopWalk) fail(s *walkSelect, why reason) {
	switch why {
	case limited, undecided:
		w.why = why
	case varies:
		w.ends[s.x], w.again = step{end: true}, true
	default:
		w.ends[s.x], w.again = step{unknown: true, sel: s.x}, true
	}
}

// result is the parts that the walk has found, as paths: one for each value of the
// selects before the last with loop variables.
func (w *loopWalk) result() (paths [][]step, why reason) {
	path := make([]step, len(w.sels))
	var vary []int
	for i := range w.sels {
		if path[i] = w.sels[i].step; w.sels[i].es != nil {
			vary = append(vary, i)
		}
	}
	if len(vary) == 0 {
		return [][]step{path}, worked
	}
	n := len(vary)
	count := len(w.parts) / n
	if !w.c.evals.do(count / spansPerWork) {
		return nil, limited
	}
	order := make([]int, count)
	for i := range order {
		order[i] = i * n
	}
	compare := func(a, b span) int { return cmp.Or(cmp.Compare(a.lo, b.lo), cmp.Compare(a.hi, b.hi)) }
	slices.SortFunc(order, func(a, b int) int {
		return slices.CompareFunc(w.parts[a:a+n], w.parts[b:b+n], compare)
	})
	for i := 0; i < count; {
		first := w.parts[order[i] : order[i]+n]
		var last []span
		for ; i < count && slices.Equal(w.parts[order[i]:order[i]+n-1], first[:n-1]); i++ {
			last = append(last, w.parts[order[i]+n-1])
		}
		one := slices.Clone(path)
		for k, at := range vary[:n-1] {
			one[at] = step{spans: []span{first[k]}, sel: w.sels[at].x}
		}
		one[vary[n-1]] = step{spans: joinSpans(last), sel: w.sels[vary[n-1]].x}
		paths = append(paths, one)
	}
	return paths, worked
}

// part is the part that w writes, taken at p with t (see walkLoops), or as the text has
// it, without the conditions and exits around it, if t is nil. why is noValue if it is
// never written, and anything else but worked if that is not known.
func (c *checker) part(w placedWrite, p place, t *guardTree) (_ placedWrite, why reason) {
	follow := false
	if t != nil {
		var comes bool
		if comes, follow = c.comes(p, t); !comes {
			return w, noValue
		}
	}
	if w.whole || w.part == nil {
		return w, worked
	}
	sels := selects(w.part)
	seen := map[*Scope]bool{}
	joint, loops := false, false
	for _, x := range sels {
		here := map[*Scope]bool{}
		for _, v := range loopVars(w.in, indexes(x)) {
			loops = true
			joint = joint || seen[v.Scope]
			here[v.Scope] = true
			if n, ok := v.Scope.Node.(*ast.For); ok {
				joint = joint || len(c.control(n, v.Scope).outer) > 0
			}
		}
		for s := range here {
			seen[s] = true
		}
	}
	if !loops || !joint && !follow {
		return w, worked
	}
	parts, comes, why := c.walkLoops(p, t, w.in, sels)
	switch {
	case why != worked:
		return w, why
	case !comes:
		return w, noValue
	case len(parts) == 1:
		w.path = parts[0]
	default:
		w.parts = parts
	}
	return w, worked
}

// cutPath is path up to the first select with a loop variable, which is then not known.
func (c *checker) cutPath(w *write, path []step) []step {
	for i, x := range selects(w.part) {
		if i == len(path) {
			break
		}
		if len(loopVars(w.in, indexes(x))) > 0 {
			return append(slices.Clone(path[:i]), step{unknown: true, sel: x})
		}
	}
	return path
}
