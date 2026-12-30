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
//     always_ff with "if (N > 1) v <= r;" is legal whatever N is, and so it is where N is
//     a localparam or in a package (see Drivers.there). The values of a loop variable are
//     such values too: "for (int i = 0; i < 4; i++) if (i < 3) v[i] <= v[i+1];" leaves v[3]
//     to another always_ff, as "i" has to be gone through to see that it writes v[3] at all.
//     Only a condition or jump that uses the variable leaves something out so. One of
//     constants alone does not: "if (N != 0) v[i] = x;" in that loop assigns v[2] for the
//     first rule, whatever N is.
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
// statement, an assertion with its actions (LRM 16.3), an operator that does not evaluate
// its last operands for every value of the first, "?:", "&&", "||" or "->" (LRM 11.4.7,
// 11.4.11), or anything else that runs some of the statements in it, or runs them side by
// side.
type guard struct {
	s *Scope // of the condition
	n ast.Node
	// branch is the place among those of n. For an if, an assertion or "?:" it is 0 where
	// the condition is to be true and 1 where it is to be false.
	branch int
}

// guarded is a guard with the ones around it, from the innermost out. The writes
// under one share it, so that a process of n writes takes one walk and n steps, and
// each condition is evaluated once for all of them.
type guarded struct {
	guard
	up *guarded
	// loop is the innermost loop at or around this one, top the outermost, and onLoop the
	// innermost guard, at or around this one, with a condition on the variable of a loop.
	loop, top, onLoop *guarded
	extent
	stmt *branching
	// left is set if some of what is in it may leave it, so that what follows there is not
	// run, and in is what decides on that, of one with no loop around it (see bodyFlow).
	left bool
	in   []inner
	// leaves is the exits of a loop with none around it that go on outside it, and the
	// breaks of it if nothing else may end it.
	leaves []*exit
}

// branching is what the branches of one statement have in common.
type branching struct {
	extent
	left int     // how many may be left
	open decides // of one with such a branch
	// passes is set if constants, or the branches together, may let nothing go on after it.
	passes bool
}

// inner is an exit, or a guard with exits in it.
type inner struct {
	g *guarded
	e *exit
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
	// exits holds, for each loop, those in it that may keep something else in it from
	// being run, in order.
	exits map[*guarded][]*exit
	in    []inner // as in guarded, outside all guards
	// order is where they all are, and where what they leave ends, in order.
	order []int
}

// place is where a node is: under g, and n in the order of the text. A node starts at
// one n and ends at a later one, with all that is in it between them.
type place struct {
	g *guarded
	n int
}

// exit is a break, continue, return or disable (LRM 12.8, 9.6.2). What is run after it is
// in the body of the loop to, or outside all for nil, from until on.
type exit struct {
	place
	to    *guarded
	until int
	// within is the innermost guard around it that something goes on after, whatever the
	// constants and loop variables are, or nil. What is outside that is not left out by it.
	within *guarded
	// after is the body of the loop that nothing goes on after, for one that stands for that
	// (see endless): a break of it may.
	after *guarded
	// may is set for one that another process takes, or not (see disabling): it leaves
	// nothing out.
	may bool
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
	return &spot{w.proc, w.home, []ast.Node{body}, w.lhs}
}

// guards is where at is among what decides whether it is run, and the tree of that.
func (c *checker) guards(at *spot, known guardTrees) (place, *guardTree) {
	t := known[at.of]
	if t == nil {
		t = c.guardTree(at.of, at.s, at.roots)
		known[at.of] = t
	}
	return t.at[at.node], t
}

// guardTree is that of roots, which are in scope s, the body of the procedure or function
// of.
func (c *checker) guardTree(of ast.Node, s *Scope, roots []ast.Node) *guardTree {
	t := &guardTree{at: map[ast.Node]place{}, exits: map[*guarded][]*exit{}}
	type open struct {
		n    ast.Node
		s    *Scope
		g    *guarded
		own  *guarded // that starts here
		stmt *branching
		body *guarded  // the last branch
		vars []*Symbol // in what decides on n, once it is asked for
		item int       // of a case, the next
		seen bool
		ends []*exit // those with n as their until
		// production is set in the code of a randsequence, and sequence if no loop is
		// between, for a break to be of the sequence (LRM 18.17.6).
		production, sequence bool
		// thread is the one n is in, and branch is set if n is all of it. inLoop is set
		// if a loop is around, or the procedure is one.
		thread         thread
		branch, inLoop bool
		// inBlock is set if n or something around it has a name, or is a branch of a fork.
		inBlock bool
		// disabled says whether another process may end n, once that is asked.
		disabled decides
		// waits is where n was last found to be ended from: under a guard with that many
		// exits and ends of blocks before.
		waits struct {
			g  *guarded
			at int
		}
	}
	main := procedure(of)
	_, always := of.(*ast.Always)
	var by *disabling // once it is asked for
	asked := false
	events := 1 // the exits and the ends of blocks that some go on after
	var around []open
	var all []*exit
	n := 0
	note := func(x ast.Node, in open) {
		if _, ok := t.at[x]; !ok {
			t.at[x] = place{in.g, n}
		}
	}
	// add notes e, which is in loop.
	add := func(e *exit, loop *guarded, isBreak bool) {
		if !e.may {
			events++
			if e.g != nil {
				e.g.left = true
			}
			all = append(all, e)
		}
		for l := loop; l != nil; l = l.up.innerLoop() {
			t.exits[l] = append(t.exits[l], e)
			if isBreak && l == l.top && never(l.n) {
				l.leaves = append(l.leaves, e)
			}
			if l == e.to || isBreak { // nothing in the loop around one is left out by that
				break
			}
			if l == l.top {
				l.leaves = append(l.leaves, e)
			}
		}
	}
	// ends notes that the statement at i in around may be left from x, by a disable that is
	// not known to be taken.
	ends := func(i int, x open, g *guarded) {
		b := &around[i]
		if b.waits.g == g && b.waits.at == events {
			return // as from the last
		}
		b.waits.g, b.waits.at = g, events
		e := &exit{place: place{g, n}, to: b.g.innerLoop(), may: true}
		b.ends = append(b.ends, e)
		loop := g.innerLoop()
		if loop == nil {
			t.inside(g, inner{e: e})
		}
		add(e, loop, false)
	}
	leave := func(x ast.Node, in open) {
		e := &exit{place: place{in.g, n}, until: math.MaxInt}
		loop := in.g.innerLoop()
		end := -1 // the place in around of what it leaves
		switch x := x.(type) {
		case *ast.Disable:
			id, ok := x.Target.(*ast.Ident)
			if !ok {
				// A longer name of a block around it may be of the one in another instance.
				d := disabler{target: x.Target, s: in.s}
				for i := len(around) - 1; i >= 0 && x.Target != nil; i-- {
					b, s := &around[i], around[i].s
					if own, ok := c.m.ScopeOf(b.n); ok {
						s = own.Parent
					}
					if name := named(b.n); name != "" && d.names(b.n, name, s) {
						ends(i, in, in.g)
					}
				}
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
		case *ast.Return:
			if in.production {
				return // it ends that (LRM 18.17.6)
			}
		case *ast.Break, *ast.Continue:
			if loop == nil || in.sequence {
				return
			}
			for end = len(around) - 1; around[end].n != loop.n; end-- {
			}
			if e.to = loop; !isContinue(x) {
				e.to = loop.up.innerLoop()
			}
		}
		if end >= 0 {
			around[end].ends = append(around[end].ends, e)
		}
		if loop == nil {
			t.inside(in.g, inner{e: e})
		}
		_, isBreak := x.(*ast.Break)
		add(e, loop, isBreak)
	}
	// suspended notes what others may end while x waits, if it does: the blocks around it in
	// its thread.
	suspended := func(x open) {
		if !asked {
			asked, by = true, c.disabling(s)
		}
		if by == nil || len(by.by) == 0 && !by.kills || !c.suspends(x.s, x.n) {
			return
		}
		g := x.g
		for i := len(around) - 1; i >= 0; i-- {
			b := &around[i]
			if b.disabled == notAsked {
				b.disabled = neverDecide
				if name, in := named(b.n), b.s; name != "" {
					if own, ok := c.m.ScopeOf(b.n); ok {
						in = own.Parent
					}
					if by.disables(b.n, name, in, b.thread) {
						b.disabled = mayDecide
					}
				}
				if b.branch && by.kills {
					b.disabled = mayDecide
				}
			}
			if b.disabled == mayDecide {
				if w, ok := x.n.(*ast.Wait); ok && g == x.g {
					in := x.g.with(guard{x.s, waiting{w}, 0}, loopVars(x.s, []ast.Expr{w.Cond}))
					in.extent, in.stmt = extent{n, n}, &branching{extent: extent{n, n}, open: neverDecide}
					if c.constantsDecide(in.guard) {
						in.stmt.open = mayDecide
					}
					if g = in; x.g.innerLoop() == nil {
						defer t.inside(x.g, inner{g: in})
					}
				}
				ends(i, x, g)
			}
			if b.branch {
				break
			}
		}
	}
	// stays notes that nothing goes on after x where endless says so.
	stays := func(x open) {
		g := guard{x.s, endless{x.n.(ast.Stmt)}, 0}
		if !c.constantsDecide(g) {
			return
		}
		in := x.g.with(g, loopVars(x.s, g.conditions()))
		in.extent, in.left = extent{n, n}, true
		in.stmt = &branching{extent: in.extent, left: 1, open: mayDecide, passes: true}
		e := &exit{place: place{in, n}, until: math.MaxInt}
		if x.body != nil && isLoop(x.n) {
			e.after = x.body
		}
		in.in = []inner{{e: e}}
		loop := x.g.innerLoop()
		if loop == nil {
			t.inside(x.g, inner{g: in})
		}
		if x.g != nil {
			x.g.left = true
		}
		add(e, loop, false)
		t.order = append(t.order, n)
		if x.stmt != nil {
			x.stmt.to = n
		}
		n++ // a break of it goes on after that
	}
	// ended is the end of a branch, or of a statement with some.
	ended := func(x open) {
		if s := x.stmt; s != nil {
			if s.to == 0 {
				s.to = n
			}
			s.passes = s.passes || s.left > 0 && mayCover(x.n, s.left)
			if s.passes && x.g != nil {
				x.g.left = true
			}
		}
		if g := x.own; g != nil {
			if g.to = n; g.left {
				g.stmt.left++
				if g.stmt.open == notAsked { // it is the same for each branch
					if g.stmt.open = neverDecide; c.constantsDecide(g.guard) {
						g.stmt.open, g.stmt.passes = mayDecide, true
					}
				}
			}
			if g.up.innerLoop() == nil && (len(g.in) > 0 || len(g.leaves) > 0) {
				t.inside(g.up, inner{g: g})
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
				if never(last.n) {
					stays(*last)
				}
				for _, e := range last.ends {
					e.until = n
				}
				if len(last.ends) > 0 {
					events++
					t.order = append(t.order, n)
				}
				ended(*last)
				around = around[:len(around)-1]
				return false
			}
			in := open{n: x, s: s, thread: main, inLoop: always}
			if len(around) > 0 {
				p := &around[len(around)-1]
				in.s, in.g, in.production, in.sequence = p.s, p.g, p.production, p.sequence
				in.thread, in.inLoop, in.inBlock = p.thread, p.inLoop || isLoop(p.n), p.inBlock
				if b, ok := p.n.(*ast.Block); ok && b.Fork {
					in.thread, in.branch = p.thread.inFork(x, b, in.inLoop), true
				}
				if branch, ok := branchOf(p.n, x, &p.item); ok {
					g := guard{p.s, p.n, branch}
					if !p.seen {
						p.seen, p.vars, p.stmt = true, loopVars(p.s, g.conditions()), &branching{}
					}
					in.g = p.g.with(g, p.vars)
					in.g.from, in.g.stmt = n, p.stmt
					in.own, p.body = in.g, in.g
					in.sequence = in.sequence && !isLoop(p.n)
				}
			}
			if own, has := c.m.ScopeOf(x); has {
				in.s = own
			}
			if _, is := x.(*ast.RandCode); is {
				in.production, in.sequence = true, true
			}
			in.inBlock = in.inBlock || in.branch || named(x) != ""
			around = append(around, in)
			if in.inBlock {
				suspended(in)
			}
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
	within := map[*guarded]*guarded{}
	for _, e := range all {
		var way []*guarded
		g := e.g
		for ; g != nil && g.stmt.passes; g = g.up {
			if in, ok := within[g]; ok {
				g = in
				break
			}
			way = append(way, g)
		}
		e.within = g
		for _, w := range way {
			within[w] = g
		}
	}
	return t
}

// inside puts x in g, or outside all guards for nil.
func (t *guardTree) inside(g *guarded, x inner) {
	if g != nil {
		g.in = append(g.in, x)
	} else {
		t.in = append(t.in, x)
	}
}

// endless stands for that nothing goes on after a statement by itself, as a guard around an
// exit to nowhere: a loop whose condition is true for ever (LRM 12.7), or a wait for what
// is never true (LRM 9.4.3).
type endless struct{ ast.Stmt }

// never reports whether n is a statement that may be endless.
func never(n ast.Node) bool {
	switch n := n.(type) {
	case *ast.Forever, *ast.While, *ast.DoWhile, *ast.Wait:
		return true
	case *ast.For:
		return n.Cond == nil
	}
	return false
}

func isContinue(n ast.Node) bool { _, ok := n.(*ast.Continue); return ok }

// labels reports whether n is the block or statement called name.
func labels(n ast.Node, name string) bool {
	label := named(n)
	return label != "" && ident.Same(label, name)
}

// named is the name of the block or labelled statement n, or "" (LRM 9.3.4, 9.3.5).
func named(n ast.Node) string {
	switch n := n.(type) {
	case *ast.Block:
		return n.Label
	case *ast.Labeled:
		return n.Label
	}
	return ""
}

// with is g, or nil, with x inside it, a guard with vars in its conditions.
func (g *guarded) with(x guard, vars []*Symbol) *guarded {
	in := &guarded{guard: x, up: g}
	if g != nil {
		in.loop, in.top, in.onLoop = g.loop, g.top, g.onLoop
	}
	if isLoop(x.n) {
		if in.loop = in; in.top == nil {
			in.top = in
		}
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
	case *ast.ConcurrentAssert:
		switch child {
		case ast.Node(n.Then):
			return 0, true
		case ast.Node(n.Else):
			return 1, true
		}
	case *ast.WaitOrder:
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
	case *ast.RandCase, *ast.RandSequence: // of items, and of productions
		*item++
		return *item - 1, true
	case *ast.Block:
		if n.Fork { // each is run beside the others (LRM 9.3.2)
			*item++
			return *item - 1, true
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

// comesAt is a guard in t and how many places in the order of t are before what is under
// it: between two of them all is run or nothing.
type comesAt struct {
	t      *guardTree
	g      *guarded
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
	if p.g == nil && len(t.in) == 0 {
		return true, false
	}
	if !c.evals.do(1) || p.g != nil && !c.passed(p.g).runs {
		return false, false
	}
	n, inLoop := p.n, p.g.innerLoop() != nil
	if inLoop {
		n = p.g.top.from
	}
	if c.flow(t).at(n) != isRun {
		return false, false
	}
	if !inLoop {
		return true, false
	}
	before, _ := slices.BinarySearch(t.order, p.n)
	key := comesAt{t, p.g, before}
	if in, ok := c.coming[key]; ok {
		return in.comes, in.follow
	}
	in, why := coming{true, c.follows(p, t)}, worked
	if in.follow {
		_, in.comes, why = c.walkLoops(p, t, false, nil, nil)
	}
	if why != limited && (c.evals == nil || !c.evals.out) { // another write may have more left
		keepIn(&c.coming, key, in)
	}
	return in.comes, in.follow
}

// follows reports whether it takes a walk of the loops around p in t to see if what is
// there is run: a condition is on the variable of a loop, a loop runs as often as the
// variable of another says, or exits may keep it from that.
func (c *checker) follows(p place, t *guardTree) bool {
	if p.g.onLoop != nil {
		return true
	}
	for l := p.g.innerLoop(); l != nil; l = l.up.innerLoop() {
		if slices.ContainsFunc(t.exits[l], func(e *exit) bool { return !e.may && (e.within == nil || e.within.has(p.n)) }) {
			return true
		}
		if n, ok := l.n.(*ast.For); ok {
			if len(c.control(n, l.s).outer) > 0 {
				return true
			}
		}
	}
	return false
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
	case *ast.For:
		// One that declares its variables has values for them (see entersFor).
		if len(n.InitDecls) == 0 && n.Cond != nil {
			return []ast.Expr{n.Cond}
		}
	case *ast.Conditional:
		return []ast.Expr{n.Cond}
	case *ast.Binary:
		return []ast.Expr{n.X}
	case waiting:
		return []ast.Expr{n.Cond}
	case endless:
		switch n := n.Stmt.(type) {
		case *ast.While:
			return []ast.Expr{n.Cond}
		case *ast.DoWhile:
			return []ast.Expr{n.Cond}
		case *ast.Wait:
			return []ast.Expr{n.Cond}
		}
	case *ast.RandCase:
		var es []ast.Expr
		for i := range n.Items {
			es = append(es, n.Items[i].Weight)
		}
		return es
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
	case *ast.While, *ast.Wait, waiting, *ast.Conditional, *ast.Binary, *ast.ImmediateAssert:
		return c.staticOperand(g.s, g.conditions()[0])
	case *ast.RandCase:
		return slices.ContainsFunc(g.conditions(), func(e ast.Expr) bool { return c.staticOperand(g.s, e) })
	case endless:
		es := g.conditions()
		return len(es) == 0 || c.staticOperand(g.s, es[0])
	case *ast.Case:
		return !n.Matches && (c.m.Decides(g.s, n) || c.staticGuard(g))
	}
	return isLoop(g.n) && c.staticGuard(g)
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
	case *ast.RandCase: // one with a weight of zero is not taken (LRM 18.16)
		v, known = c.condition(g.s, n.Items[g.branch].Weight)
		return verdict{may: v != is0, known: known || v == is0}
	case waiting:
		v, known = c.condition(g.s, n.Cond)
		return verdict{may: v&^is1 != 0, known: known || v == is1}
	case endless:
		es := g.conditions()
		if len(es) == 0 {
			return verdict{true, true, true}
		}
		v, known = c.condition(g.s, es[0])
		stays := v == is1
		if _, waits := n.Stmt.(*ast.Wait); waits {
			stays = v&is1 == 0
		}
		return verdict{stays || !known, stays, known}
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
// have no values here, or if it names something that is not found.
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
	return Const{}, !open && c.constancyOf(s, e, nil) != notFound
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
	if len(n.InitDecls) == 0 {
		return c.condition(s, n.Cond) // a variable it sets first varies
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
