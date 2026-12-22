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
	var follow func(s *Scope, root ast.Node, at ast.Position, top bool)
	follow = func(s *Scope, root ast.Node, at ast.Position, top bool) {
		walkScoped(c, s, root, func(s *Scope, n ast.Node) {
			call, ok := n.(*ast.Call)
			if !ok {
				return
			}
			id, ok := call.Func.(*ast.Ident)
			if !ok {
				return
			}
			sym := s.LookupCallee(id.Name, id.Pos()).Symbol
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
			site := at
			if top {
				site = call.Pos()
			}
			for _, st := range fn.Stmts {
				c.functionWrites(fn, fs, fs, st, p, s, site)
				follow(fs, st, site, false)
			}
		})
	}
	follow(s, body, ast.Position{}, true)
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
					c.recordWrite(t, proc, site, procScope, true, c.partPath(s, lhs, t))
				}
			case inScope(t.sym.Scope, fs):
				if sharedStatic(fs, t.sym) {
					c.recordWrite(t, proc, site, procScope, true, c.partPath(s, lhs, t))
				}
			default:
				c.recordWrite(t, proc, site, procScope, false, c.partPath(s, lhs, t))
			}
		}
	})
}

// sharedStatic reports whether sym, declared in function scope fs, is a
// variable all its calls share: the result or a static local of a static
// function.
func sharedStatic(fs *Scope, sym *Symbol) bool {
	if defaultAutomatic(fs) || sym.Kind == SymArg || automaticSymbol(sym) {
		return false
	}
	return sym.Kind == SymVariable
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
