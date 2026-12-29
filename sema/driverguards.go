package sema

import (
	"slices"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/svint"
)

// An assignment in a branch that a constant condition does not take, or in a loop
// that runs no iteration, is never made: "if (N) v = 1;" writes nothing where N is
// 0. The LRM does not settle whether it is a driver, so the rule here is a choice of
// svparse. In an always_comb, always_latch or always_ff, with the functions it calls:
//
//   - Of two procedures or other drivers written separately, it counts where the text
//     alone shows that they assign the same part: "if (N) v <= 0;" in one always_ff and
//     "if (!N) v <= 1;" in another are an error whatever N is.
//   - Where it takes the values of an instance or iteration to see that, or the two are
//     copies of one procedure, those values also say what is run, and what never is does
//     not count. Each stage of "if (i > 0) s[i] <= s[i-1]; else s[0] <= d;" in a
//     generate loop drives its own bit.
//
// The words lean to counting all: the restriction is on "Variables on the left-hand
// side of assignments within" the procedure, "including variables assigned within
// functions called by the procedure" (LRM 9.2.2.2.2, 9.2.2.4). LRM 10.4 leans the other
// way: an assignment happens when "the flow of execution in the simulation reaches an
// assignment within a procedure". Nothing there tells copies from procedures written
// separately.
//
// In an initial, final or plain always procedure one that is never run does not count
// at all. What those may not do is assign a variable that "shall not be assigned by any
// other process" (LRM 9.2.2.2), or mix "procedural and continuous assignments writing
// to" the same part (LRM 6.5), and one that never makes the assignment does neither.
//
// Few variables have two drivers, so this is looked into only for those that do.

// guard is something around a write, or around the call of the function that has
// it, that may keep it from being made: an if, case, for or while statement, or an
// operator that does not evaluate its last operands for every value of the first,
// "?:", "&&", "||" or "->" (LRM 11.4.7, 11.4.11).
type guard struct {
	s *Scope // of the condition
	n ast.Node
	// branch is the item of a case. For an if or "?:" it is 0 where the condition is
	// to be true and 1 where it is to be false.
	branch int
}

// guarded is a guard with the ones around it, from the innermost out. The writes
// under one share it, so that a process of n writes takes one walk and n steps, and
// each condition is evaluated once for all of them.
type guarded struct {
	guard
	up *guarded
	// loop is the innermost for or foreach loop at or around this one, and onLoop the
	// innermost guard, at or around this one, with a condition on the variable of a loop.
	loop, onLoop *guarded
	vars         []*Symbol // those variables, if this is one
}

// guardTree is the guards in the body of a process or function: for each target of an
// assignment and each call the innermost around it, and for each loop how it is left.
type guardTree struct {
	at    map[ast.Node]*guarded
	loops map[ast.Node]*loopExits
}

// loopExits is where a break, continue, return or disable in a loop is that is run for
// some values of the loop's variables, whatever else varies.
type loopExits struct {
	first ast.Position // of any
	ends  bool         // one of them is no continue
}

// guardTrees holds those made, by the process or function, for the next variable or
// instance.
type guardTrees map[ast.Node]*guardTree

// spot is node, a target or a call, in one of roots, which are in scope s: the body
// of the process of, or the statements of the function of.
type spot struct {
	of    ast.Node
	s     *Scope
	roots []ast.Node
	node  ast.Node
}

// spot is where w is written, or nil if no statement is around it.
func (w *write) spot() *spot {
	if w.via != nil {
		return &spot{w.via.scope.Node, w.via.scope, w.via.stmts, w.lhs}
	}
	var body ast.Stmt
	switch p := w.proc.(type) {
	case *ast.Always:
		body = p.Body
	case *ast.Initial:
		body = p.Body
	case *ast.Final:
		body = p.Body
	}
	if body == nil {
		return nil
	}
	return &spot{w.proc, elaboratedAround(w.scope), []ast.Node{body}, w.lhs}
}

// guards is what decides whether at is run, nil for nothing, and the tree it is in.
func (c *checker) guards(at *spot, known guardTrees) (*guarded, *guardTree) {
	t := known[at.of]
	if t == nil {
		t = c.guardTree(at.s, at.roots)
		known[at.of] = t
	}
	return t.at[at.node], t
}

// guardTree is that of roots, which are in scope s.
func (c *checker) guardTree(s *Scope, roots []ast.Node) *guardTree {
	t := &guardTree{at: map[ast.Node]*guarded{}, loops: map[ast.Node]*loopExits{}}
	type open struct {
		n    ast.Node
		s    *Scope
		g    *guarded
		vars []*Symbol // in what decides on n, once it is asked for
		item int       // of a case, the next
		seen bool
	}
	type exit struct {
		n ast.Node
		g *guarded
	}
	var around []open
	var exits []exit
	note := func(n ast.Node, g *guarded) {
		if _, ok := t.at[n]; !ok {
			t.at[n] = g
		}
	}
	for _, root := range roots {
		ast.Inspect(root, func(n ast.Node) bool {
			if n == nil {
				around = around[:len(around)-1]
				return false
			}
			x := open{n: n, s: s}
			if len(around) > 0 {
				p := &around[len(around)-1]
				x.s, x.g = p.s, p.g
				if branch, ok := branchOf(p.n, n, &p.item); ok {
					g := guard{p.s, p.n, branch}
					if !p.seen {
						p.seen, p.vars = true, loopVars(p.s, g.conditions())
					}
					x.g = p.g.with(g, p.vars)
				}
			}
			if own, has := c.m.ScopeOf(n); has {
				x.s = own
			}
			around = append(around, x)
			switch n := n.(type) {
			case *ast.Assign:
				note(n.LHS, x.g)
			case *ast.AssignExpr:
				note(n.LHS, x.g)
			case *ast.IncDec:
				note(n.X, x.g)
			case *ast.ExprStmt:
				if mem := readMemTarget(n); mem != nil {
					note(mem, x.g)
				}
			case *ast.Call:
				note(n, x.g)
			case *ast.Break, *ast.Continue, *ast.Return, *ast.Disable:
				if x.g != nil && x.g.loop != nil {
					exits = append(exits, exit{n, x.g})
				}
			}
			return true
		})
	}
	// An exit is one of each loop around it as far as constants and the variables of
	// loops alone decide what is between. to holds the first such loop from a guard on.
	to := map[*guarded]*guarded{}
	static := map[ast.Node]bool{}
	next := func(g *guarded) *guarded {
		var way []*guarded
		var found *guarded
		for ; g != nil && g.loop != nil; g = g.up {
			if was, ok := to[g]; ok {
				found = was
				break
			}
			way = append(way, g)
			if g.loop == g {
				found = g
				break
			}
			is, ok := static[g.n]
			if !ok {
				is = c.staticGuard(g.guard)
				static[g.n] = is
			}
			if !is {
				break
			}
		}
		for _, x := range way {
			to[x] = found
		}
		return found
	}
	for _, x := range exits {
		_, again := x.n.(*ast.Continue)
		for l := next(x.g); l != nil; l = next(l.up) {
			e := t.loops[l.n]
			if e != nil && !before(x.n.Pos(), e.first) && (again || e.ends) {
				break // one before it has said as much of the loops around this one too
			}
			if e == nil {
				e = &loopExits{first: x.n.Pos()}
				t.loops[l.n] = e
			}
			if before(x.n.Pos(), e.first) {
				e.first = x.n.Pos()
			}
			e.ends = e.ends || !again
		}
	}
	return t
}

// with is g, or nil, with x inside it, a guard with vars in its conditions.
func (g *guarded) with(x guard, vars []*Symbol) *guarded {
	in := &guarded{guard: x, up: g}
	if g != nil {
		in.loop, in.onLoop = g.loop, g.onLoop
	}
	switch x.n.(type) {
	case *ast.For, *ast.Foreach:
		in.loop = in
	default:
		if len(vars) > 0 {
			in.vars, in.onLoop = vars, in
		}
	}
	return in
}

// branchOf reports whether n decides on child, a node directly in it, and by which
// branch (see guard). item is the next item of a case, in the order they are walked.
func branchOf(n, child ast.Node, item *int) (branch int, ok bool) {
	switch n := n.(type) {
	case *ast.If:
		switch child {
		case ast.Node(n.Then):
			return 0, true
		case ast.Node(n.Else):
			return 1, true
		}
	case *ast.Case:
		if k := *item; k < len(n.Items) && child == ast.Node(&n.Items[k]) {
			*item++
			return k, true
		}
	case *ast.For:
		return 0, child == ast.Node(n.Body)
	case *ast.Foreach:
		return 0, child == ast.Node(n.Body)
	case *ast.While:
		return 0, child == ast.Node(n.Body) // LRM 12.7.4
	case *ast.Conditional:
		switch child {
		case ast.Node(n.Then):
			return 0, true
		case ast.Node(n.Else):
			return 1, true
		}
	case *ast.Binary:
		return 0, child == ast.Node(n.Y) && (n.Op == "&&" || n.Op == "||" || n.Op == "->")
	}
	return 0, false
}

// runs reports whether the instance of c may run what is under each of gs. sure is
// false if the parameters decide it, and c has no values for them.
func (c *checker) runs(gs []guard) (runs, sure bool) {
	sure = true
	for _, g := range gs {
		may, known := c.passes(g)
		if known && !may {
			return false, true
		}
		sure = sure && known
	}
	return sure || !c.in.undecided(), sure
}

// passed is what a checker knows of a guard with the ones around it.
type passed struct {
	runs, sure bool // see checker.runs
	// in is whether some iteration of the loops comes to it, once inLoops is set.
	in, inLoops bool
}

// passed is that of g, not nil, or, for a checker of an iteration, that of g and those
// of the guards around it that are on the variable of a loop.
func (c *checker) passed(g *guarded) passed {
	alone := c.at == loopsAt{}
	p := passed{runs: true, sure: true}
	first := [8]*guarded{}
	way := first[:0]
	for g != nil {
		var was passed
		var ok bool
		if alone {
			was, ok = c.passing[g]
		} else {
			was, ok = c.passingAt[guardAt{g, c.at}]
		}
		if ok {
			p = was
			break
		}
		way = append(way, g)
		if g = g.up; !alone && g != nil {
			g = g.onLoop
		}
	}
	if len(c.passingAt) > maxKeptAt {
		clear(c.passingAt)
	}
	for k, g := range slices.Backward(way) {
		now := passed{sure: true}
		if p.runs || !p.sure {
			may, known := c.passes(g.guard)
			if !known || may {
				now.sure = p.sure && known
				now.runs = now.sure || !c.in.undecided()
			}
		}
		p = now
		if c.evals != nil && c.evals.out {
			continue // another write may have more left
		}
		if alone {
			keepIn(&c.passing, g, p)
		} else if k < 2 { // the next write is under this guard or the one around it
			keepIn(&c.passingAt, guardAt{g, c.at}, p)
		}
	}
	return p
}

func keepIn[K comparable, V any](m *map[K]V, k K, v V) {
	if *m == nil {
		*m = map[K]V{}
	}
	(*m)[k] = v
}

// guardAt is a guard in one iteration of the loops around it.
type guardAt struct {
	g  *guarded
	at loopsAt
}

// maxKeptAt bounds what is kept of the iterations of loops. Without it the conditions
// of a long "else if" or case would be evaluated again for each write under them.
const maxKeptAt = 1 << 17

// reaches reports whether what is at pos under g is run, for all that c knows, and for
// certain if the parameters have no values. It is not if g and what is around it keep
// it from that in each iteration of the loops, and is taken not to be if a break or the
// like, which is not followed, depends on nothing that varies and may leave the loop
// first.
func (c *checker) reaches(g *guarded, t *guardTree, pos ast.Position) bool {
	if g == nil {
		return true
	}
	if !c.evals.do(1) {
		return false
	}
	p := c.passed(g)
	if !p.runs {
		return false
	}
	for l := g.loop; l != nil; l = l.up.innerLoop() {
		if _, isFor := l.n.(*ast.For); isFor && t.leftEarly(l.n, pos, true) {
			return false
		}
	}
	if g.onLoop == nil {
		return true
	}
	if p.inLoops {
		return p.in
	}
	within := g.onLoops()
	var loops []*Symbol
	for _, x := range within {
		for _, v := range x.vars {
			if !slices.Contains(loops, v) {
				loops = append(loops, v)
			}
		}
	}
	once := false
	never := c.eachIteration(loops, func(_ []int64, in *iteration) bool {
		runs, sure := in.passed(c, g.onLoop, len(within))
		once = sure && runs
		return sure && !runs
	})
	spent := c.evals != nil && c.evals.out
	in := once || !never && !c.in.undecided() && !spent
	if !spent { // another write may have more left
		p.in, p.inLoops = in, true
		c.passing[g] = p
	}
	return in
}

func (g *guarded) innerLoop() *guarded {
	if g == nil {
		return nil
	}
	return g.loop
}

// onLoops is the guards at and around g that are conditions on the variable of a loop,
// the outermost first.
func (g *guarded) onLoops() (within []*guarded) {
	for g != nil && g.onLoop != nil {
		within = append(within, g.onLoop)
		g = g.onLoop.up
	}
	slices.Reverse(within)
	return within
}

// callOf is the first call in the process of f, or of a function that leads to it,
// that is run and comes to a call of f that is, or nil. Each function is looked at
// once, however many calls lead to it and however many writes are in it.
func (c *checker) callOf(f *calledFunction, known guardTrees) *callSite {
	evals := c.evals
	defer func() { c.evals = evals }()
	// again is set for one that is being looked at, further out.
	seen := map[*calledFunction]bool{}
	var look func(f *calledFunction) (site *callSite, again bool)
	look = func(f *calledFunction) (_ *callSite, again bool) {
		if site, ok := c.calls[f]; ok {
			return site, false
		}
		seen[f] = true
		for _, site := range f.by {
			if site.in != nil {
				if by, ok := c.calls[site.in]; ok && by == nil {
					continue
				}
				if seen[site.in] && c.calls[site.in] == nil {
					again = true
					continue
				}
			}
			if c.design != nil {
				c.evals = c.design.evalsOf(site) // of its own: all writes ask about it
			}
			if g, t := c.guards(&site.spot, known); !c.reaches(g, t, site.node.Pos()) {
				continue
			}
			found := site
			if site.in != nil {
				var open bool
				found, open = look(site.in)
				again = again || open
			}
			if found != nil {
				keepIn(&c.calls, f, found)
				return found, false
			}
		}
		if !again {
			keepIn(&c.calls, f, nil)
		}
		return nil, again
	}
	site, _ := look(f)
	if site == nil {
		keepIn(&c.calls, f, nil) // none leads to it, whatever is around
	}
	return site
}

// narrow is the path of w without the elements that it writes in no iteration of the
// loops around it, because of a condition on the variable of a loop: "if (i < 2) e[i]
// = 1;" writes two. written is false if none is left, or it is not known which (see
// reaches).
func (c *checker) narrow(w placedWrite, g *guarded, t *guardTree) (path []step, written bool) {
	within := g.onLoops()
	path = w.path
	for i, st := range w.path {
		if st.sel == nil || st.unknown {
			continue
		}
		var es []ast.Expr
		switch x := st.sel.(type) {
		case *ast.Index:
			es = []ast.Expr{x.Index}
		case *ast.RangeSelect:
			es = []ast.Expr{x.Left, x.Right}
		}
		vars := loopVars(w.in, es)
		if slices.ContainsFunc(vars, func(v *Symbol) bool { return t.leftEarly(v.Scope.Node, w.lhs.Pos(), false) }) {
			return nil, false
		}
		c.within, c.withinAll = nil, nil
		for _, g := range within {
			if slices.ContainsFunc(vars, func(v *Symbol) bool { return slices.Contains(g.vars, v) }) {
				c.within = append(c.within, g.guard)
			}
		}
		if len(c.within) == 0 {
			continue
		}
		if len(c.within) == len(within) {
			c.withinAll = g.onLoop
		}
		now := c.selectStep(w.in, st.sel)
		c.within = nil
		if now.unknown || now.end || len(now.spans) == 0 {
			return nil, false
		}
		path = slices.Clone(path)
		path[i] = now
	}
	return path, true
}

// guardWork is the units of work (see ownWork) that a condition takes for one value of
// a loop variable.
const guardWork = 4

// conditions is what decides on g.
func (g guard) conditions() []ast.Expr {
	switch n := g.n.(type) {
	case *ast.If:
		return []ast.Expr{n.Cond}
	case *ast.While:
		return []ast.Expr{n.Cond}
	case *ast.Conditional:
		return []ast.Expr{n.Cond}
	case *ast.Binary:
		return []ast.Expr{n.X}
	case *ast.Case:
		es := []ast.Expr{n.Subject}
		for i := range n.Items {
			es = append(es, n.Items[i].Exprs...)
		}
		return es
	}
	return nil
}

// staticGuard reports whether constants and the variables of loops alone decide g.
func (c *checker) staticGuard(g guard) bool {
	if n, ok := g.n.(*ast.Case); ok && n.Matches {
		return false
	}
	return !slices.ContainsFunc(g.conditions(), func(e ast.Expr) bool { return !c.staticIndex(g.s, e) })
}

// bound reports whether each loop variable in e has a value in the instance of c.
func (c *checker) bound(s *Scope, e ast.Expr) bool {
	for _, v := range loopVars(s, []ast.Expr{e}) {
		if c.in == nil || c.in.env == nil {
			return false
		}
		if _, ok := c.in.env.Vars[v]; !ok {
			return false
		}
	}
	return true
}

// leftEarly reports whether a break, continue, return or disable in loop is run for
// some values of the loop's variables, whatever else varies, and may keep the loop from
// coming to pos: ever, or in some iteration. One that comes after pos leaves the first
// iteration as it is, and a continue all of them.
func (t *guardTree) leftEarly(loop ast.Node, pos ast.Position, ever bool) bool {
	e := t.loops[loop]
	return e != nil && (!before(pos, e.first) || !ever && e.ends)
}

// passes reports whether what is under g may be run, and whether that is known
// whatever the parameters are. It may be unless it is certain that it is not: a
// condition that cannot be evaluated keeps nothing from being run.
func (c *checker) passes(g guard) (may, known bool) {
	var v outcomes
	// runs is the values of the condition for which what is under g is run. In a
	// statement x and z count as false (LRM 12.4).
	runs := is1
	switch n := g.n.(type) {
	case *ast.If:
		if n.Pattern != nil {
			return true, true
		}
		v, known = c.condition(g.s, n.Cond)
		if g.branch == 1 {
			runs = is0 | isX
		}
	case *ast.While:
		v, known = c.condition(g.s, n.Cond)
	case *ast.For:
		v, known = c.entersFor(n, g.s)
	case *ast.Conditional:
		// One of x or z has both operands evaluated (LRM 11.4.11).
		v, known = c.condition(g.s, n.Cond)
		if runs = is1 | isX; g.branch == 1 {
			runs = is0 | isX
		}
	case *ast.Binary:
		// The second operand is left out for one value of the first, and that is
		// neither x nor z (LRM 11.4.7).
		v, known = c.condition(g.s, n.X)
		if runs = is1 | isX; n.Op == "||" {
			runs = is0 | isX
		}
	case *ast.Case:
		return c.passesCase(g, n)
	default:
		return true, true
	}
	may = v&runs != 0
	return may, known || !may
}

func (c *checker) passesCase(g guard, n *ast.Case) (may, known bool) {
	key := caseAt{n, c.at}
	r, ok := c.cases[key]
	if !ok {
		if c.at != (loopsAt{}) && !c.evals.do(len(n.Items)/itemsPerWork) {
			return true, false
		}
		r = c.caseRun(g, n)
		if len(c.cases) > maxKeptAt {
			clear(c.cases)
		}
		keepIn(&c.cases, key, r)
	}
	return !r.one || r.item == g.branch, r.known
}

// itemsPerWork is how many items of a case are compared for one unit of work (see
// ownWork).
const itemsPerWork = 8

// caseAt is a case in one iteration of the loops around it. Each of its items asks
// about all of them.
type caseAt struct {
	n  *ast.Case
	at loopsAt
}

// loopsAt is one combination of the values of loop variables, by their place in
// checker.loopValues. It is zero for none.
type loopsAt [3]struct {
	v *Symbol
	k int
}

// caseRun is which item of a case is run: item alone if one is set, and any if not.
// known is as passes has it.
type caseRun struct {
	item       int
	one, known bool
}

// caseRun is that of n, which g is on.
func (c *checker) caseRun(g guard, n *ast.Case) caseRun {
	if !c.m.Decides(g.s, n) && !(c.staticGuard(g) && c.bound(g.s, n.Subject)) {
		return caseRun{known: true}
	}
	open := c.in.undecided()
	if open && c.readsElsewhere(g.s, n) {
		return caseRun{}
	}
	if item, known, _ := c.in.QueryCaseItem(g.s, n); known {
		return caseRun{item, true, true}
	}
	return caseRun{known: !open}
}

// outcomes is the logical values that a condition may have: true, zero, and x (LRM
// 12.4, 11.4.7).
type outcomes uint8

const (
	is0 outcomes = 1 << iota
	is1
	isX
	isAny = is0 | is1 | isX
)

func outcome(c Const) outcomes {
	switch logical(c) {
	case svint.Bit0:
		return is0
	case svint.Bit1:
		return is1
	}
	return isX
}

// not is the outcomes of "!e" for those of e. "e || f" is "!(!e && !f)".
func (o outcomes) not() outcomes {
	r := o & isX
	if o&is0 != 0 {
		r |= is1
	}
	if o&is1 != 0 {
		r |= is0
	}
	return r
}

// and is the outcomes of "e && f" for those of e and f: 0 if either is, and else x
// if either is (LRM 11.4.7).
func (o outcomes) and(p outcomes) outcomes {
	r := (o | p) & is0
	if o&isX != 0 && p&(is1|isX) != 0 || p&isX != 0 && o&(is1|isX) != 0 {
		r |= isX
	}
	return r | o&p&is1
}

// condition is the values that e, a condition written in s, may have: one if the
// parameters decide it, and any if it varies as the design runs. known is not set
// if they may decide it and have no values here. An operand of "&&" or "||" may
// decide it though the other varies.
func (c *checker) condition(s *Scope, e ast.Expr) (v outcomes, known bool) {
	switch x := unparen(e).(type) {
	case *ast.Unary:
		if x.Op == "!" {
			v, known = c.condition(s, x.X)
			return v.not(), known
		}
	case *ast.Binary:
		if x.Op != "&&" && x.Op != "||" {
			break
		}
		v, known = c.condition(s, x.X)
		w, also := c.condition(s, x.Y)
		if x.Op == "&&" {
			v = v.and(w)
		} else {
			v = v.not().and(w.not()).not()
		}
		return v, known && also
	}
	if !c.m.maybeConstant(s, e) && !(c.staticIndex(s, e) && c.bound(s, e)) {
		return isAny, true
	}
	open := c.in.undecided()
	if open && c.readsElsewhere(s, e) {
		return isAny, false
	}
	be, ds := c.in.Query(s, e)
	var val Const
	if len(ds) == 0 {
		val, ds = c.in.EvalBound(be)
	}
	if len(ds) == 0 && !val.Invalid() {
		return outcome(val), true
	}
	return isAny, !open
}

// entersFor is condition for that of n, a for loop of scope s, before its first
// iteration (LRM 12.7.1).
func (c *checker) entersFor(n *ast.For, s *Scope) (v outcomes, known bool) {
	if n.Cond == nil {
		return is1, true
	}
	if c.elsewhereIn(s, n) {
		return isAny, false
	}
	// Without values for the parameters, what takes no other value may still be
	// decided by them.
	open := c.in.undecided() && c.staticIndex(s, n.Cond)
	for _, d := range n.InitDecls {
		if v, ok := d.(*ast.Variable); ok && !c.staticIndex(s, v.InitialExpr) {
			open = false
		}
	}
	it, end, ok := c.enterFor(n, s)
	defer end()
	if ok {
		if val, ok := it.rhsValue(s, n.Cond, nil); ok && !val.Invalid() {
			return outcome(val), true
		}
	}
	return isAny, !open
}
