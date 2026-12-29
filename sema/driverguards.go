package sema

import (
	"slices"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/svint"
)

// An assignment in a branch that a constant condition does not take, or in a loop
// that runs no iteration, is never made: "if (N) v = 1;" writes nothing where N is
// 0. Whether it counts as a driver depends on the procedure it is in.
//
// In an always_comb, always_latch or always_ff it does. The restriction is on
// "Variables on the left-hand side of assignments within" the procedure, "including
// variables assigned within functions called by the procedure" (LRM 9.2.2.2.2,
// 9.2.2.4, and by 9.2.2.3 for always_latch): on what is written there, run or not.
//
// In an initial, final or plain always procedure it does not. No such words are
// about those. What they may not do is assign a variable of the others, which
// "shall not be assigned by any other process" (LRM 9.2.2.2), or mix "procedural and
// continuous assignments writing to" the same part (LRM 6.5), and one that never
// makes the assignment does neither. The LRM does not say so outright; it is the
// quiet reading. Few variables have two drivers, so this is looked into only for
// those that do.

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

// spot is node, a target or a call, in one of roots, which are in scope s: the body
// of a process, or the statements of a function.
type spot struct {
	s     *Scope
	roots []ast.Node
	node  ast.Node
}

// spot is where w is written, or nil if no statement is around it.
func (w *write) spot() *spot {
	if w.via != nil {
		return &spot{w.via.scope, w.via.stmts, w.lhs}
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
	return &spot{elaboratedAround(w.scope), []ast.Node{body}, w.lhs}
}

// guardsAt holds what guards found, for the next instance.
type guardsAt map[ast.Node][]guard

// guards are the statements and operators around at that decide whether it is run.
func (c *checker) guards(at *spot, known guardsAt) []guard {
	gs, ok := known[at.node]
	if ok {
		return gs
	}
	for _, root := range at.roots {
		if gs, ok = c.guardsOf(at.s, root, func(n ast.Node) bool { return n == at.node }); ok {
			break
		}
	}
	known[at.node] = gs
	return gs
}

// guardsOf are the statements in root, which is in scope s, around the first node
// that is says is looked for. ok is false if there is none.
func (c *checker) guardsOf(s *Scope, root ast.Node, is func(ast.Node) bool) (out []guard, ok bool) {
	type open struct {
		n ast.Node
		s *Scope
	}
	var around []open
	ast.Inspect(root, func(n ast.Node) bool {
		if n == nil {
			if !ok {
				around = around[:len(around)-1]
			}
			return false
		}
		if ok {
			return false
		}
		in := s
		if len(around) > 0 {
			in = around[len(around)-1].s
		}
		if own, has := c.m.ScopeOf(n); has {
			in = own
		}
		around = append(around, open{n, in})
		ok = is(n)
		return !ok
	})
	if !ok {
		return nil, false
	}
	for i, x := range around[:len(around)-1] {
		child := around[i+1].n
		switch n := x.n.(type) {
		case *ast.If:
			switch child {
			case ast.Node(n.Then):
				out = append(out, guard{x.s, n, 0})
			case ast.Node(n.Else):
				out = append(out, guard{x.s, n, 1})
			}
		case *ast.Case:
			for k := range n.Items {
				if child == ast.Node(&n.Items[k]) {
					out = append(out, guard{x.s, n, k})
				}
			}
		case *ast.For:
			if child == ast.Node(n.Body) {
				out = append(out, guard{x.s, n, 0})
			}
		case *ast.While:
			if child == ast.Node(n.Body) {
				out = append(out, guard{x.s, n, 0}) // LRM 12.7.4
			}
		case *ast.Conditional:
			switch child {
			case ast.Node(n.Then):
				out = append(out, guard{x.s, n, 0})
			case ast.Node(n.Else):
				out = append(out, guard{x.s, n, 1})
			}
		case *ast.Binary:
			if child == ast.Node(n.Y) && (n.Op == "&&" || n.Op == "||" || n.Op == "->") {
				out = append(out, guard{x.s, n, 0})
			}
		}
	}
	return out, true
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

// reaches reports whether at is run, for all that c knows, and for certain if the
// parameters have no values. It is not if gs, what is around it, keep it from that
// in each iteration of the loops, and is taken not to be if a break or the like,
// which is not followed, depends on nothing that varies and may leave the loop first.
func (c *checker) reaches(at *spot, gs []guard) bool {
	if len(gs) == 0 {
		return true
	}
	if !c.evals.do(len(gs)) {
		return false
	}
	if runs, sure := c.runs(gs); !runs || !sure && c.in.undecided() {
		return false
	}
	var loops []*Symbol
	for _, g := range gs {
		if n, isFor := g.n.(*ast.For); isFor && c.leftEarly(g.s, n, at.node, true) {
			return false
		}
	}
	within := onLoops(gs)
	if len(within) == 0 {
		return true
	}
	for _, g := range within {
		for _, v := range loopVars(g.s, g.conditions()) {
			if !slices.Contains(loops, v) {
				loops = append(loops, v)
			}
		}
	}
	once := false
	never := c.eachIteration(loops, func(_ []int64, in *iteration) bool {
		runs, sure := in.runs(c, within)
		once = sure && runs
		return sure && !runs
	})
	spent := c.evals != nil && c.evals.out
	return once || !never && !c.in.undecided() && !spent
}

// onLoops is those of gs that are conditions on the variable of a loop.
func onLoops(gs []guard) (within []guard) {
	for _, g := range gs {
		if _, isFor := g.n.(*ast.For); !isFor && len(loopVars(g.s, g.conditions())) > 0 {
			within = append(within, g)
		}
	}
	return within
}

// callOf is the first call in the process of f, or of a function that leads to it,
// that is run and comes to a call of f that is, or nil. Each function is looked at
// once, however many calls lead to it.
func (c *checker) callOf(f *calledFunction, known guardsAt) *callSite {
	seen := map[*calledFunction]bool{}
	var first *callSite
	var look func(f *calledFunction)
	look = func(f *calledFunction) {
		if seen[f] {
			return
		}
		seen[f] = true
		for _, site := range f.by {
			if site.in != nil && seen[site.in] || !c.reaches(&site.spot, c.guards(&site.spot, known)) {
				continue
			}
			if site.in != nil {
				look(site.in)
			} else if first == nil || before(site.at, first.at) {
				first = site
			}
			if first != nil {
				return
			}
		}
	}
	look(f)
	return first
}

// narrow is the path of w without the elements that it writes in no iteration of the
// loops around it, because of a condition on the variable of a loop: "if (i < 2) e[i]
// = 1;" writes two. written is false if none is left, or it is not known which (see
// reaches).
func (c *checker) narrow(w placedWrite, gs []guard) (path []step, written bool) {
	within := onLoops(gs)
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
		if slices.ContainsFunc(vars, func(v *Symbol) bool { return c.leftEarly(v.Scope, v.Scope.Node, w.lhs, false) }) {
			return nil, false
		}
		c.within = nil
		for _, g := range within {
			on := loopVars(g.s, g.conditions())
			if slices.ContainsFunc(vars, func(v *Symbol) bool { return slices.Contains(on, v) }) {
				c.within = append(c.within, g)
			}
		}
		if len(c.within) == 0 {
			continue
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

// leftEarly reports whether a break, continue, return or disable in loop, of scope
// s, is run for some values of the loop's variables, whatever else varies, and may
// keep the loop from coming to lhs: ever, or in some iteration. One that comes after
// lhs leaves the first iteration as it is, and a continue all of them.
func (c *checker) leftEarly(s *Scope, loop, lhs ast.Node, ever bool) bool {
	var jumps []ast.Node
	ast.Inspect(loop, func(n ast.Node) bool {
		switch n.(type) {
		case *ast.Break, *ast.Continue, *ast.Return, *ast.Disable:
			p, at := n.Pos(), lhs.Pos()
			after := p.Line > at.Line || p.Line == at.Line && p.Character > at.Character
			if _, isContinue := n.(*ast.Continue); !after || !ever && !isContinue {
				jumps = append(jumps, n)
			}
		}
		return true
	})
	for _, j := range jumps {
		gs, ok := c.guardsOf(s, loop, func(n ast.Node) bool { return n == j })
		if ok && !slices.ContainsFunc(gs, func(g guard) bool { return !c.staticGuard(g) }) {
			return true
		}
	}
	return false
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
	if !c.m.Decides(g.s, n) && !(c.staticGuard(g) && c.bound(g.s, n.Subject)) {
		return true, true
	}
	open := c.in.undecided()
	if open && c.readsElsewhere(g.s, n) {
		return true, false
	}
	if item, known, _ := c.in.QueryCaseItem(g.s, n); known {
		return item == g.branch, true
	}
	return true, !open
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
