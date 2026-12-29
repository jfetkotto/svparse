package sema

import "github.com/jfetkotto/svparse/v2/ast"

// calledWrites records, for an always_comb, always_latch or always_ff
// procedure, the variables written inside the functions it calls, and the
// functions those call, as written by the procedure (LRM 9.2.2.2, 9.2.2.4);
// writes inside tasks are not (9.2.2.2). Each is recorded at the call in the
// procedure, which is where the reader sees it. A function's arguments and
// automatic variables are its own; but a static function's result and static
// locals are one variable for every caller (LRM 13.4.2), so two procedures that
// call it both write them.
func (c *checker) calledWrites(s *Scope, p *procInfo, body ast.Stmt) {
	if s == nil || body == nil {
		return
	}
	seen := map[*ast.Function]bool{}
	apart := map[ast.Node]bool{}
	// from is the scope of the call in the procedure, nil while that is looked for:
	// what the functions write belongs to its instance or generate block.
	var follow func(s *Scope, root ast.Node, at ast.Position, from *Scope)
	follow = func(s *Scope, root ast.Node, at ast.Position, from *Scope) {
		walkScoped(c, s, root, func(s *Scope, n ast.Node) {
			c.notRunWith(s, n, apart)
			call, ok := n.(*ast.Call)
			if !ok || apart[call] {
				return
			}
			var sym *Symbol
			switch f := call.Func.(type) {
			case *ast.Ident:
				sym = s.Lookup(f.Name).Symbol
			case *ast.ScopedName: // p::f or $unit::f (LRM 26.3)
				if path, ok := scopedPath(f); ok {
					sym = s.LookupQualifiedAt(path, f.Pos()).Symbol
				}
			}
			if sym == nil || sym.Kind != SymFunction || sym.Scope == nil || sym.Scope.Kind == ScopeClass {
				return
			}
			fn, ok := sym.Decl.(*ast.Function)
			if !ok || seen[fn] {
				return
			}
			seen[fn] = true
			fs, ok := c.m.ScopeOf(fn)
			if !ok {
				return
			}
			site, from := at, from
			if from == nil {
				site, from = call.Pos(), s
			}
			for _, st := range fn.Stmts {
				c.functionWrites(fn, fs, fs, st, p, from, site)
				follow(fs, st, site, from)
			}
		})
	}
	follow(s, body, ast.Position{}, nil)
}

// notRunWith adds to apart the parts of n, in scope s, that the procedure n is in
// does not evaluate, so that a function called there is not called by it: what has
// to be constant, where a call is one "that is evaluated at elaboration time" (LRM
// 13.4.3), the operand of $bits or type() (20.6.2, 6.23), and the initial value of
// a static variable, set before any procedure starts (6.8).
func (c *checker) notRunWith(s *Scope, n ast.Node, apart map[ast.Node]bool) {
	add := func(x ast.Node) {
		ast.Inspect(x, func(n ast.Node) bool {
			if n == nil || apart[n] {
				return false
			}
			apart[n] = true
			return true
		})
	}
	addExpr := func(xs ...ast.Expr) {
		for _, x := range xs {
			if x != nil {
				add(x)
			}
		}
	}
	switch n := n.(type) {
	case *ast.Type, *ast.Typedef, *ast.Parameter, *ast.TypeRef:
		add(n)
	case *ast.Variable:
		for _, d := range n.UnpackedDims {
			addExpr(d.LeftExpr, d.RightExpr)
		}
		if sym := s.Lookup(n.Name).Symbol; sym != nil && sym.Decl == ast.Node(n) && !automaticSymbol(sym) {
			addExpr(n.InitialExpr)
		}
	case *ast.ParameterizedName:
		for i := range n.Overrides {
			add(&n.Overrides[i])
		}
	case *ast.Cast:
		addExpr(n.Type)
	case *ast.Replicate:
		addExpr(n.Count)
	case *ast.Streaming:
		addExpr(n.SliceSize)
	case *ast.RangeSelect:
		if n.Kind == ast.RangeColon {
			addExpr(n.Left)
		}
		addExpr(n.Right)
	case *ast.Call:
		if id, ok := n.Func.(*ast.Ident); ok && id.Name == "$bits" {
			addExpr(n.Args...)
		}
	}
}

// functionWrites records the writes within root, in function scope fs, to
// variables outside fs, as made by proc at site in scope procScope.
func (c *checker) functionWrites(fn *ast.Function, fs, s *Scope, root ast.Node, proc *procInfo, procScope *Scope, site ast.Position) {
	walkScoped(c, s, root, func(s *Scope, n ast.Node) {
		var lhs ast.Expr
		switch n := n.(type) {
		case *ast.Assign:
			lhs = n.LHS
		case *ast.AssignExpr:
			lhs = n.LHS
		case *ast.IncDec:
			lhs = n.X
		default:
			return
		}
		ts, ok := c.lvalues(s, lhs, true)
		if !ok {
			return
		}
		for _, t := range ts {
			switch {
			case t.hier:
			case t.sym.Kind == SymFunction:
				// The function's name is its result (LRM 13.4.1).
				if t.sym.Decl == ast.Node(fn) && !defaultAutomatic(fs) {
					c.recordWrite(t, proc, site, procScope, s, lhs, true)
				}
			case inScope(t.sym.Scope, fs):
				// A local declared static is shared in an automatic function too.
				if t.sym.Kind == SymVariable && !automaticSymbol(t.sym) {
					c.recordWrite(t, proc, site, procScope, s, lhs, true)
				}
			default:
				c.recordWrite(t, proc, site, procScope, s, lhs, false)
			}
		}
	})
}

// functionOf is the function that sym is the result or a variable of, or nil. Of
// those, only what every call shares is ever recorded as written.
func functionOf(sym *Symbol) *ast.Function {
	if fn, ok := sym.Decl.(*ast.Function); ok {
		return fn
	}
	for s := sym.Scope; s != nil; s = s.Parent {
		if s.Kind == ScopeSubroutine {
			fn, _ := s.Node.(*ast.Function)
			return fn
		}
	}
	return nil
}

// inScope reports whether scope s is outer or inside it.
func inScope(s, outer *Scope) bool {
	for ; s != nil; s = s.Parent {
		if s == outer {
			return true
		}
	}
	return false
}

// walkScoped calls f for each node under root with the scope it is in; root's
// own, if it has one.
func walkScoped(c *checker, s *Scope, root ast.Node, f func(*Scope, ast.Node)) {
	if own, ok := c.m.ScopeOf(root); ok {
		if _, isFn := root.(*ast.Function); !isFn {
			s = own
		}
	}
	ast.Inspect(root, func(n ast.Node) bool {
		if n == nil {
			return false
		}
		if n != root {
			if inner, ok := c.m.ScopeOf(n); ok && inner != s {
				if _, isFn := n.(*ast.Function); isFn {
					return false
				}
				walkScoped(c, inner, n, f)
				return false
			}
		}
		f(s, n)
		return true
	})
}
