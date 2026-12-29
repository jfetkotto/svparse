package sema

import (
	"github.com/jfetkotto/svparse/v2/ast"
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

// guard is an if, case, for or while statement around a write.
type guard struct {
	s *Scope // of the condition
	n ast.Node
	// branch is the item of a case, or for an if or while 0 where the condition is to be
	// true and 1 where it is to be false.
	branch int
}

// guards are the statements around w that decide whether it counts: none in a
// procedure where every assignment does. What a function writes is recorded for
// those only.
func (c *checker) guards(w *write) []guard {
	if exclusiveKind(w.kind) {
		return nil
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
		return nil // no statement is around it
	}
	out, _ := c.guardsOf(elaboratedAround(w.scope), body, func(n ast.Node) bool { return n == ast.Node(w.lhs) })
	return out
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

func (c *checker) passes(g guard) (may, known bool) {
	open := c.in.undecided()
	if f, ok := g.n.(*ast.For); ok {
		for _, sym := range g.s.order {
			if v, ok := sym.Decl.(*ast.Variable); ok && sym.Kind != SymEnumMember {
				if vs, ok := c.loopValues(sym); ok {
					return len(vs) > 0, true
				}
				cond, ok := f.Cond.(*ast.Binary)
				return true, !(open && ok && c.staticIndex(g.s.Parent, v.InitialExpr) && c.staticIndex(g.s.Parent, cond.Y))
			}
		}
		return true, true
	}
	if cond := g.cond(); cond != nil {
		if !c.m.maybeConstant(g.s, cond) && !c.readsPort(g.s, cond) {
			return true, true
		}
		if open && c.readsElsewhere(g.s, cond) {
			return false, false
		}
		be, ds := c.in.Query(g.s, cond)
		var v Const
		if len(ds) == 0 {
			v, ds = c.in.EvalBound(be)
		}
		if x, ok := v.Int64(); len(ds) == 0 && ok {
			return (x != 0) == (g.branch == 0), true
		}
		return NeedsRun(ds), !open
	}
	if n, ok := g.n.(*ast.Case); ok && c.m.Decides(g.s, n) {
		if open && c.readsElsewhere(g.s, n) {
			return false, false
		}
		item, known, runs := c.in.QueryCaseItem(g.s, n)
		if known {
			return item == g.branch, true
		}
		return runs, !open
	}
	return true, true
}

// cond is the condition of an if or while, or nil for another statement and for a
// pattern.
func (g guard) cond() ast.Expr {
	switch n := g.n.(type) {
	case *ast.If:
		if n.Pattern == nil {
			return n.Cond
		}
	case *ast.While:
		return n.Cond
	}
	return nil
}

// readsPort reports whether cond, of an if or while in s, rests on a parameter that
// an interface port gives (LRM 25.3), which maybeConstant does not take for constant.
func (c *checker) readsPort(s *Scope, cond ast.Expr) bool {
	for e := unparen(cond); ; {
		switch x := e.(type) {
		case *ast.Unary:
			if x.Op == "!" {
				e = unparen(x.X)
				continue
			}
		case *ast.Binary:
			if x.Op == "&&" || x.Op == "||" {
				e = unparen(x.X)
				continue
			}
		}
		return e != nil && c.staticIndex(s, e)
	}
}
