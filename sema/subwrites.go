package sema

import (
	"strings"

	"github.com/jfetkotto/svparse/v2/ast"
)

// maxCallsFollowed bounds the calls of one function that calledWrites follows for a
// process in which it matters what is around each.
const maxCallsFollowed = 8

// calledWrites records the variables that process p writes by calling functions in
// body, and by the functions those call (LRM 9.2.2.2, 9.2.2.4). What tasks write is
// not (9.2.2.2). Each is recorded at the call in the process, which is where the
// reader sees it. A function's arguments and automatic variables are its own; but a
// static function's result and static locals are one variable for every caller (LRM
// 13.4.2), so two processes that call it both write them.
//
// For an always_comb, always_latch or always_ff that is all the functions write.
// Any other process, which 9.2.2.2 keeps from assigning the same variables, is
// followed for what the calls of a function share.
func (c *checker) calledWrites(s *Scope, p *procInfo, body ast.Node) {
	if s == nil || body == nil {
		return
	}
	strict := exclusiveKind(p.kind)
	calls := map[*ast.Function]int{}
	apart := map[ast.Node]bool{}
	// from is the scope of the call in the process, nil while that is looked for:
	// what the functions write belongs to its instance or generate block. up is how
	// the function that root is in was called.
	var follow func(s *Scope, roots []ast.Node, up *callPath, at ast.Position, from *Scope)
	follow = func(s *Scope, roots []ast.Node, up *callPath, at ast.Position, from *Scope) {
		for _, root := range roots {
			walkScoped(c, s, root, func(in *Scope, n ast.Node) {
				c.notRunWith(in, n, apart)
				call, ok := n.(*ast.Call)
				if !ok || apart[call] {
					return
				}
				var sym *Symbol
				switch f := call.Func.(type) {
				case *ast.Ident:
					sym = in.Lookup(f.Name).Symbol
				case *ast.ScopedName: // p::f or $unit::f (LRM 26.3)
					if path, ok := scopedPath(f); ok {
						sym = in.LookupQualifiedAt(path, f.Pos()).Symbol
					}
				}
				if sym == nil || sym.Kind != SymFunction || sym.Scope == nil || sym.Scope.Kind == ScopeClass {
					return
				}
				fn, ok := sym.Decl.(*ast.Function)
				if !ok || calls[fn] > 0 && strict || calls[fn] == maxCallsFollowed {
					return
				}
				fs, ok := c.m.ScopeOf(fn)
				if !ok {
					return
				}
				calls[fn]++
				site, from := at, from
				if from == nil {
					site, from = call.Pos(), in
				}
				path := &callPath{up: up, s: s, roots: roots, node: call}
				stmts := make([]ast.Node, len(fn.Stmts))
				for i, st := range fn.Stmts {
					stmts[i] = st
				}
				for _, st := range stmts {
					c.functionWrites(&calledFunction{fn: fn, scope: fs, stmts: stmts, by: path}, st, p, from, site)
				}
				follow(fs, stmts, path, site, from)
			})
		}
	}
	follow(s, []ast.Node{body}, nil, ast.Position{}, nil)
}

// calledIn records what the functions called in e write, the value of a continuous
// assignment of node n in s. Each is a process (LRM 4.3, 10.3), so an always_comb
// that calls them too conflicts with it; the assignment in the function is still a
// procedural one, so another continuous assignment does not.
func (c *checker) calledIn(s *Scope, n ast.Node, e ast.Expr) {
	if holdsCall(e) {
		c.calledWrites(s, &procInfo{"call", n}, e)
	}
}

// holdsCall reports whether there is a call of a function in e, which spares most
// expressions the rest.
func holdsCall(e ast.Expr) bool {
	found := false
	if e != nil {
		ast.Inspect(e, func(n ast.Node) bool {
			if call, ok := n.(*ast.Call); ok {
				id, plain := call.Func.(*ast.Ident)
				found = found || !plain || !strings.HasPrefix(id.Name, "$")
			}
			return !found
		})
	}
	return found
}

// calledFunction is a function with the way a process comes to call it.
type calledFunction struct {
	fn    *ast.Function
	scope *Scope
	stmts []ast.Node
	by    *callPath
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

// functionWrites records the writes within root, a statement of f, as made by proc
// at site in scope procScope.
func (c *checker) functionWrites(f *calledFunction, root ast.Node, proc *procInfo, procScope *Scope, site ast.Position) {
	walkScoped(c, f.scope, root, func(s *Scope, n ast.Node) {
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
		via := &callPath{up: f.by, s: f.scope, roots: f.stmts, node: lhs}
		for _, t := range ts {
			shared := false
			switch {
			case t.hier:
				continue
			case t.sym.Kind == SymFunction:
				// The function's name is its result (LRM 13.4.1).
				if t.sym.Decl != ast.Node(f.fn) || defaultAutomatic(f.scope) {
					continue
				}
				shared = true
			case inScope(t.sym.Scope, f.scope):
				// A local declared static is shared in an automatic function too.
				if t.sym.Kind != SymVariable || automaticSymbol(t.sym) {
					continue
				}
				shared = true
			case !exclusiveKind(proc.kind):
				continue
			}
			c.recordWrite(t, proc, site, procScope, s, lhs, shared, via)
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
