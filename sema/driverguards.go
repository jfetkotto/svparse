package sema

import (
	"math"
	"slices"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/internal/ident"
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
//     generate loop drives its own bit. The same goes for a driver that is there only at
//     some values: "if (N == 1) assign v = d;" as a generate construct beside an
//     always_ff with "if (N > 1) v <= r;" is legal whatever N is (see Drivers.there).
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
// it, that may keep it from being made: an if, case, for, while, repeat or wait
// statement, an immediate assertion with its actions (LRM 16.3), or an operator that
// does not evaluate its last operands for every value of the first, "?:", "&&", "||" or
// "->" (LRM 11.4.7, 11.4.11).
type guard struct {
	s *Scope // of the condition
	n ast.Node
	// branch is the item of a case. For an if, an assertion or "?:" it is 0 where the
	// condition is to be true and 1 where it is to be false.
	branch int
}

// guarded is a guard with the ones around it, from the innermost out. The writes
// under one share it, so that a process of n writes takes one walk and n steps, and
// each condition is evaluated once for all of them.
type guarded struct {
	guard
	up *guarded
	// loop is the innermost loop at or around this one, and onLoop the innermost guard,
	// at or around this one, with a condition on the variable of a loop.
	loop, onLoop *guarded
	extent
	open decides // of one around an exit
}

// decides says whether constants and the variables of loops have a say in a guard, once
// that is asked.
type decides uint8

const (
	notAsked decides = iota
	mayDecide
	neverDecide
)

// extent is where a node with others in it starts and ends (see place).
type extent struct{ from, to int }

func (x extent) has(n int) bool { return x.from <= n && n <= x.to }

// guardTree is the guards in the body of a process or function: for each target of an
// assignment and each call the innermost around it, and the exits.
type guardTree struct {
	at map[ast.Node]place
	// exits holds, for each loop, and for nil outside all, those in it that may keep
	// something else in it from being run, in order.
	exits map[*guarded][]*exit
	// order is where they all are, and where what they leave ends, in order.
	order []int
}

// place is where a node is: under g, and n in the order of the text. A node starts at
// one n and ends at a later one, with all that is in it between them.
type place struct {
	g *guarded
	n int
	// fork is the innermost statement around it that is run beside others (LRM 9.3.2),
	// or nil.
	fork *extent
}

// exit is a break, continue, return or disable (LRM 12.8, 9.6.2). What is run after it is
// in the body of the loop to, or outside all for nil, from until on.
type exit struct {
	place
	to    *guarded
	until int
	// varies is the innermost guard around it that no constant or loop variable has a say
	// in, or nil.
	varies *guarded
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

// guards is where at is among what decides whether it is run, and the tree of that.
func (c *checker) guards(at *spot, known guardTrees) (place, *guardTree) {
	t := known[at.of]
	if t == nil {
		t = c.guardTree(at.s, at.roots)
		known[at.of] = t
	}
	return t.at[at.node], t
}

// guardTree is that of roots, which are in scope s.
func (c *checker) guardTree(s *Scope, roots []ast.Node) *guardTree {
	t := &guardTree{at: map[ast.Node]place{}, exits: map[*guarded][]*exit{}}
	type open struct {
		n     ast.Node
		s     *Scope
		g     *guarded
		fork  *extent
		vars  []*Symbol // in what decides on n, once it is asked for
		item  int       // of a case, the next
		seen  bool
		ends  []*exit   // those with n as their until
		close []*extent // that end with n
	}
	var around []open
	n := 0
	note := func(x ast.Node, in open) {
		if _, ok := t.at[x]; !ok {
			t.at[x] = place{in.g, n, in.fork}
		}
	}
	leave := func(x ast.Node, in open) {
		e := &exit{place: place{in.g, n, in.fork}, until: math.MaxInt}
		loop := in.g.innerLoop()
		end := -1 // the place in around of what it leaves
		switch x := x.(type) {
		case *ast.Break, *ast.Continue:
			if loop == nil {
				return
			}
			for end = len(around) - 1; around[end].n != loop.n; end-- {
			}
			if e.to = loop; !isContinue(x) {
				e.to = loop.up.innerLoop()
			}
		case *ast.Disable:
			id, ok := x.Target.(*ast.Ident)
			if !ok {
				return
			}
			for end = len(around) - 1; end >= 0; end-- {
				if labels(around[end].n, id.Name) {
					break
				}
			}
			if end >= 0 {
				e.to = around[end].g.innerLoop()
			} else if fn, ok := s.Node.(*ast.Function); !ok || !ident.Same(fn.Name, id.Name) {
				return
			}
		}
		if end >= 0 {
			around[end].ends = append(around[end].ends, e)
		}
		for e.varies = in.g; e.varies != nil; e.varies = e.varies.up {
			g := e.varies
			if g.open == notAsked {
				if g.open = neverDecide; c.constantsDecide(g.guard) {
					g.open = mayDecide
				}
			}
			if g.open == neverDecide {
				break
			}
		}
		for l := loop; ; l = l.up.innerLoop() {
			// Nothing in the loop around one is left out by a break of it.
			if _, isBreak := x.(*ast.Break); !isBreak || l == loop {
				t.exits[l] = append(t.exits[l], e)
			}
			if l == e.to || l == nil {
				break
			}
		}
	}
	for _, root := range roots {
		ast.Inspect(root, func(x ast.Node) bool {
			n++
			if x == nil {
				last := &around[len(around)-1]
				switch last.n.(type) {
				case *ast.Break, *ast.Continue, *ast.Return, *ast.Disable:
					// It leaves once what it returns is worked out.
					t.order = append(t.order, n)
					leave(last.n, *last)
				}
				for _, e := range last.ends {
					e.until = n
				}
				if len(last.ends) > 0 {
					t.order = append(t.order, n)
				}
				for _, x := range last.close {
					x.to = n
				}
				around = around[:len(around)-1]
				return false
			}
			in := open{n: x, s: s}
			if len(around) > 0 {
				p := &around[len(around)-1]
				in.s, in.g, in.fork = p.s, p.g, p.fork
				if b, ok := p.n.(*ast.Block); ok && b.Fork {
					in.fork = &extent{from: n}
					in.close = append(in.close, in.fork)
				}
				if branch, ok := branchOf(p.n, x, &p.item); ok {
					g := guard{p.s, p.n, branch}
					if !p.seen {
						p.seen, p.vars = true, loopVars(p.s, g.conditions())
					}
					in.g = p.g.with(g, p.vars)
					in.g.from = n
					in.close = append(in.close, &in.g.extent)
				}
			}
			if own, has := c.m.ScopeOf(x); has {
				in.s = own
			}
			around = append(around, in)
			switch x := x.(type) {
			case *ast.Assign:
				note(x.LHS, in)
			case *ast.AssignExpr:
				note(x.LHS, in)
			case *ast.IncDec:
				note(x.X, in)
			case *ast.ExprStmt:
				if mem := readMemTarget(x); mem != nil {
					note(mem, in)
				}
			case *ast.Call:
				note(x, in)
			}
			return true
		})
	}
	return t
}

func isContinue(n ast.Node) bool { _, ok := n.(*ast.Continue); return ok }

// labels reports whether n is the block or statement called name (LRM 9.3.4, 9.3.5).
func labels(n ast.Node, name string) bool {
	switch n := n.(type) {
	case *ast.Block:
		return n.Label != "" && ident.Same(n.Label, name)
	case *ast.Labeled:
		return ident.Same(n.Label, name)
	}
	return false
}

// with is g, or nil, with x inside it, a guard with vars in its conditions.
func (g *guarded) with(x guard, vars []*Symbol) *guarded {
	in := &guarded{guard: x, up: g}
	if g != nil {
		in.loop, in.onLoop = g.loop, g.onLoop
	}
	if isLoop(x.n) {
		in.loop = in
	}
	if len(vars) > 0 {
		in.onLoop = in
	}
	return in
}

func (g *guarded) innerLoop() *guarded {
	if g == nil {
		return nil
	}
	return g.loop
}

func isLoop(n ast.Node) bool {
	switch n.(type) {
	case *ast.For, *ast.Foreach, *ast.While, *ast.DoWhile, *ast.Repeat, *ast.Forever:
		return true
	}
	return false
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
	case *ast.ImmediateAssert:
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
	case *ast.DoWhile:
		return 0, child == ast.Node(n.Body)
	case *ast.Repeat:
		return 0, child == ast.Node(n.Body)
	case *ast.Forever:
		return 0, child == ast.Node(n.Body)
	case *ast.Wait:
		return 0, child == ast.Node(n.Body)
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

// passed is what a checker knows of a guard with the ones around it: whether its
// instance may run what is under it, and whether that is known. It is not if the
// parameters decide it, and the checker has no values for them.
type passed struct{ runs, sure bool }

// passed is that of g, not nil.
func (c *checker) passed(g *guarded) passed {
	p := passed{runs: true, sure: true}
	first := [8]*guarded{}
	way := first[:0]
	for ; g != nil; g = g.up {
		if was, ok := c.passing[g]; ok {
			p = was
			break
		}
		way = append(way, g)
	}
	for _, g := range slices.Backward(way) {
		now := passed{sure: true}
		if p.runs || !p.sure {
			if v := c.passes(g.guard); v.may || !v.known {
				now.sure = p.sure && v.known
				now.runs = now.sure || !c.in.undecided()
			}
		}
		p = now
		if c.evals == nil || !c.evals.out { // another write may have more left
			keepIn(&c.passing, g, p)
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
	n      ast.Node
	branch int
	at     loopsAt
}

// maxKeptAt bounds what is kept of the iterations of loops. Without it the conditions
// of a long "else if" or case would be evaluated again for each write under them.
const maxKeptAt = 1 << 17

// comesAt is a guard in t, or nil, and how many places in the order of t are before what
// is under it: between two of them all is run or nothing.
type comesAt struct {
	t      *guardTree
	g      *guarded
	fork   *extent
	before int
}

// coming is whether something is run, and whether it takes a walk to see that, and in
// which iterations.
type coming struct{ comes, follow bool }

// comes reports whether what is at p in t is run, for all that c knows, and for certain
// if the parameters have no values. It is not if a guard around it keeps it from that,
// or the conditions around it and the exits do together. follow is set if that takes a
// walk of the loops: which of their iterations come to it is then of interest too.
func (c *checker) comes(p place, t *guardTree) (comes, follow bool) {
	if p.g == nil && len(t.order) == 0 {
		return true, false
	}
	if !c.evals.do(1) || p.g != nil && !c.passed(p.g).runs {
		return false, false
	}
	before, _ := slices.BinarySearch(t.order, p.n)
	key := comesAt{t, p.g, p.fork, before}
	if in, ok := c.coming[key]; ok {
		return in.comes, in.follow
	}
	in, why := coming{true, c.follows(p, t)}, worked
	if in.follow {
		_, in.comes, why = c.walkLoops(p, t, nil, nil)
	}
	if why != limited && (c.evals == nil || !c.evals.out) { // another write may have more left
		keepIn(&c.coming, key, in)
	}
	return in.comes, in.follow
}

// follows reports whether it takes a walk to see if what is at p in t is run: a condition
// is on the variable of a loop, a loop runs as often as the variable of another says, or
// there is an exit that is certain to be taken at some values of constants and loop
// variables.
func (c *checker) follows(p place, t *guardTree) bool {
	if p.g != nil && p.g.onLoop != nil {
		return true
	}
	for l := p.g.innerLoop(); l != nil; l = l.up.innerLoop() {
		if slices.ContainsFunc(t.exits[l], func(e *exit) bool { return e.sure(p) }) {
			return true
		}
		if n, ok := l.n.(*ast.For); ok {
			if s, ok := c.m.ScopeOf(n); ok && len(c.control(n, s).outer) > 0 {
				return true
			}
		}
	}
	top := c.outermost(t)
	c.evals.do(len(top) / plainPerWork)
	return slices.ContainsFunc(top, func(e *exit) bool { return e.n < p.n && e.until > p.n && e.sure(p) })
}

// sure reports whether e is certain to be taken, at some values of constants and loop
// variables, once what is around both it and p is run.
func (e *exit) sure(p place) bool {
	return (e.varies == nil || e.varies.has(p.n)) && !e.beside(p)
}

// beside reports whether e is in a statement that is run beside the one that p is in (LRM
// 9.3.2), so that nothing says which comes first.
func (e *exit) beside(p place) bool { return e.fork != nil && !e.fork.has(p.n) }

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
			} else if c.evals != nil {
				c.evals = newWork(c.evals.shared)
			}
			p, t := c.guards(&site.spot, known)
			if comes, _ := c.comes(p, t); !comes {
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

// guardWork is the units of work (see ownWork) that the evaluator takes for a condition
// in one iteration of the loops around it.
const guardWork = 4

// conditions is what decides on g.
func (g guard) conditions() []ast.Expr {
	switch n := g.n.(type) {
	case *ast.If:
		return []ast.Expr{n.Cond}
	case *ast.ImmediateAssert:
		return []ast.Expr{n.Cond}
	case *ast.Wait:
		return []ast.Expr{n.Cond}
	case *ast.Repeat:
		return []ast.Expr{n.Count}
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

// constantsDecide reports whether constants and the variables of loops have a say in g:
// they decide it, or an operand of "&&" or "||" in its condition (see condition).
func (c *checker) constantsDecide(g guard) bool {
	switch n := g.n.(type) {
	case *ast.If:
		return n.Pattern == nil && c.staticOperand(g.s, n.Cond)
	case *ast.While, *ast.Wait, *ast.Conditional, *ast.Binary, *ast.ImmediateAssert:
		return c.staticOperand(g.s, g.conditions()[0])
	case *ast.Case:
		return !n.Matches && (c.m.Decides(g.s, n) || c.staticGuard(g))
	}
	return c.staticGuard(g)
}

func (c *checker) staticOperand(s *Scope, e ast.Expr) bool {
	switch x := unparen(e).(type) {
	case *ast.Unary:
		if x.Op == "!" {
			return c.staticOperand(s, x.X)
		}
	case *ast.Binary:
		if x.Op == "&&" || x.Op == "||" {
			return c.staticOperand(s, x.X) || c.staticOperand(s, x.Y)
		}
	}
	return c.m.maybeConstant(s, e) || c.staticIndex(s, e)
}

// bound reports whether each loop variable in es has a value in the instance of c.
func (c *checker) bound(s *Scope, es ...ast.Expr) bool {
	return !slices.ContainsFunc(loopVars(s, es), func(v *Symbol) bool { return !c.holds(v) })
}

// holds reports whether the loop variable v has a value in the instance of c.
func (c *checker) holds(v *Symbol) bool {
	if c.in == nil || c.in.env == nil {
		return false
	}
	_, ok := c.in.env.Vars[v]
	return ok
}

// verdict is what is known of a guard. may is whether what is under it may be run: it
// may unless it is certain that it is not, so a condition that cannot be evaluated keeps
// nothing from being run. must is whether it is run for certain, once the guard is come
// to, and known whether the two hold whatever the parameters are.
type verdict struct{ may, must, known bool }

// passes is the verdict on g.
func (c *checker) passes(g guard) verdict {
	if c.verdicts == nil {
		return c.verdict(g)
	}
	key := guardAt{g.n, g.branch, c.at}
	v, ok := c.verdicts[key]
	if !ok {
		if v = c.verdict(g); c.evals != nil && c.evals.out {
			return v
		}
		if len(c.verdicts) > maxKeptAt {
			clear(c.verdicts)
		}
		c.verdicts[key] = v
	}
	return v
}

func (c *checker) verdict(g guard) verdict {
	var v outcomes
	known := true
	// runs is the values of the condition for which what is under g is run. In a
	// statement x and z count as false (LRM 12.4).
	runs := is1
	switch n := g.n.(type) {
	case *ast.If:
		if n.Pattern != nil {
			return verdict{may: true, known: true}
		}
		v, known = c.condition(g.s, n.Cond)
		if g.branch == 1 {
			runs = is0 | isX
		}
	case *ast.ImmediateAssert:
		// It fails where the condition is x, z or 0 (LRM 16.3).
		v, known = c.condition(g.s, n.Cond)
		if g.branch == 1 {
			runs = is0 | isX
		}
	case *ast.While:
		v, known = c.condition(g.s, n.Cond)
	case *ast.Wait: // for ever, if it stays false (LRM 9.4.3)
		v, known = c.condition(g.s, n.Cond)
	case *ast.Repeat:
		v, known = c.repeats(g.s, n.Count)
	case *ast.Forever, *ast.DoWhile:
		return verdict{true, true, true}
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
		return verdict{may: true, known: true}
	}
	may := v&runs != 0
	return verdict{may, may && v&^runs == 0, known || !may}
}

func (c *checker) passesCase(g guard, n *ast.Case) verdict {
	key := caseAt{n, c.at}
	r, ok := c.cases[key]
	if !ok {
		if c.at != (loopsAt{}) && !c.evals.do(len(n.Items)/itemsPerWork) {
			return verdict{may: true}
		}
		r = c.caseRun(g, n)
		if len(c.cases) > maxKeptAt {
			clear(c.cases)
		}
		keepIn(&c.cases, key, r)
	}
	return verdict{!r.one || r.item == g.branch, r.one && r.item == g.branch, r.known}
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

// loopsAt is one combination of the values of loop variables, a value that is no
// integer by its place in loopRun. It is zero for none.
type loopsAt [3]struct {
	v *Symbol
	k int64
}

// caseRun is which item of a case is run: item alone if one is set, and any if not.
// known is as passes has it.
type caseRun struct {
	item       int
	one, known bool
}

// caseRun is that of n, which g is on.
func (c *checker) caseRun(g guard, n *ast.Case) caseRun {
	if !c.m.Decides(g.s, n) && !(c.staticGuard(g) && c.bound(g.s, g.conditions()...)) || c.readsStatic(g.s, g.conditions()...) {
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
	val, known := c.decided(s, e)
	if val.Invalid() {
		return isAny, known
	}
	return outcome(val), true
}

// decided is the value of e, written in s, if the parameters and the loop variables that
// have a value decide it. It is invalid if not, and known is then not set if they may, and
// have no values here.
func (c *checker) decided(s *Scope, e ast.Expr) (val Const, known bool) {
	if !c.m.maybeConstant(s, e) && !(c.staticIndex(s, e) && c.bound(s, e)) || c.readsStatic(s, e) {
		return Const{}, true
	}
	open := c.in.undecided()
	if open && c.readsElsewhere(s, e) {
		return Const{}, false
	}
	be, ds := c.in.Query(s, e)
	if len(ds) == 0 {
		val, ds = c.in.EvalBound(be)
	}
	if len(ds) == 0 && !val.Invalid() {
		return val, true
	}
	return Const{}, !open
}

// repeats is condition for the count e of a repeat loop: one that is negative, x or z is
// "treated as zero, and no statement shall be executed" (LRM 12.7.2).
func (c *checker) repeats(s *Scope, e ast.Expr) (v outcomes, known bool) {
	val, known := c.decided(s, e)
	if val.Kind != ConstInt || val.Invalid() {
		return isAny, known
	}
	if n, ok := val.Int64(); !val.Int.IsKnown() || ok && n <= 0 {
		return is0, true
	}
	return is1, true
}

// entersFor is condition for that of n, a for loop of scope s, before its first
// iteration (LRM 12.7.1).
func (c *checker) entersFor(n *ast.For, s *Scope) (v outcomes, known bool) {
	if n.Cond == nil {
		return is1, true
	}
	if len(c.control(n, s).outer) > 0 {
		return isAny, true // that depends on the iteration of the loop around it
	}
	if c.readsStatic(s, n.Cond) || slices.ContainsFunc(n.InitDecls, func(d ast.Decl) bool {
		v, ok := d.(*ast.Variable)
		return ok && c.readsStatic(s, v.InitialExpr)
	}) {
		return isAny, true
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
