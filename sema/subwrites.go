package sema

import (
	"strings"

	"github.com/jfetkotto/svparse/v2/ast"
)

// calledWrites records the variables that process p writes by calling functions in
// body, and by the functions those call (LRM 9.2.2.2, 9.2.2.4). What tasks write is
// not (9.2.2.2). Each is recorded at the call in the process, which is where the
// reader sees it. The items of an automatic function are its own; but all that a
// static one declares, its result, arguments and variables, are "shared across all
// uses of the function" (LRM 13.4.2), so two processes that call it both write them
// where the function assigns them. That a call copies its arguments in and out (LRM
// 13.5) is not taken for a write by the function.
//
// Each function is read once for a process, however many calls lead to it. Which of
// those are run is looked into only if there is a conflict (see callOf).
func (c *checker) calledWrites(s *Scope, p *procInfo, body ast.Node) {
	if s == nil || body == nil {
		return
	}
	called := map[*ast.Function]*calledFunction{}
	apart := map[ast.Node]bool{}
	var next []*calledFunction
	// find looks for calls in roots, the body of in or, for nil, of the process.
	find := func(in *calledFunction, s *Scope, roots []ast.Node) {
		of := p.node
		if in != nil {
			of = s.Node
		}
		for _, root := range roots {
			walkScoped(c, s, root, func(at *Scope, n ast.Node) {
				c.notRunWith(at, n, apart)
				call, ok := n.(*ast.Call)
				if !ok || apart[call] {
					return
				}
				var sym *Symbol
				switch f := call.Func.(type) {
				case *ast.Ident:
					sym = at.Lookup(f.Name).Symbol
				case *ast.ScopedName: // p::f or $unit::f (LRM 26.3)
					if path, ok := scopedPath(f); ok {
						sym = at.LookupQualifiedAt(path, f.Pos()).Symbol
					}
				}
				if sym == nil || sym.Kind != SymFunction || sym.Scope == nil || sym.Scope.Kind == ScopeClass {
					return
				}
				fn, ok := sym.Decl.(*ast.Function)
				if !ok {
					return
				}
				site := &callSite{spot: spot{of, s, roots, call}, in: in, at: call.Pos(), from: at}
				f := called[fn]
				if f == nil {
					fs, ok := c.m.ScopeOf(fn)
					if !ok {
						return
					}
					f = &calledFunction{scope: fs, stmts: make([]ast.Node, len(fn.Stmts)), first: site}
					if in != nil {
						f.first = in.first
					}
					for i, st := range fn.Stmts {
						f.stmts[i] = st
					}
					called[fn] = f
					next = append(next, f)
				}
				f.by = append(f.by, site)
			})
		}
	}
	find(nil, s, []ast.Node{body})
	for len(next) > 0 {
		f := next[0]
		next = next[1:]
		for _, st := range f.stmts {
			c.functionWrites(f, st, p)
		}
		find(f, f.scope, f.stmts)
	}
}

// calledIn records what the functions called in e write, the value of a continuous
// assignment in s. Each is a process (LRM 4.3, 10.3), so an always_comb that calls
// them too conflicts with it; an assignment in the function is still a procedural
// one, which conflicts with a continuous assignment, this one's too, and not with
// another in a function (LRM 6.5).
func (c *checker) calledIn(s *Scope, e ast.Expr) {
	if holdsCall(e) {
		c.calledWrites(s, &procInfo{"call", e, s}, e)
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

// calledFunction is a function that a process comes to call, by the calls in by.
// first is the call in the process that led to it first.
type calledFunction struct {
	scope *Scope
	stmts []ast.Node
	by    []*callSite
	first *callSite
}

// callSite is a call at at, in scope from, by in or, for nil, by the process itself.
type callSite struct {
	spot
	in   *calledFunction
	at   ast.Position
	from *Scope
}

// notRunWith adds to apart the parts of n, in scope s, that the procedure n is in
// does not evaluate, so that a function called there is not called by it:
//   - what has to be constant, where a call is one "that is evaluated at elaboration
//     time" (LRM 13.4.3);
//   - the operand of type() or $typename, "never evaluated" (6.23, 20.6.1), and of the
//     other functions that ask about its type (20.6.2, 20.7);
//   - the initial value of a static variable, set before any procedure starts (6.8);
//   - a concurrent assertion, "not immediately evaluated when reached" (16.14.6), with
//     its action block, and the subroutine of a deferred one, though not the
//     arguments of that (16.4).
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
	case *ast.PatternItem:
		addExpr(n.Key) // A.6.7.1
	case *ast.ConcurrentAssert:
		add(n)
	case *ast.ImmediateAssert:
		if n.Deferred != "" {
			for _, st := range []ast.Stmt{n.Then, n.Else} {
				if x, ok := st.(*ast.ExprStmt); ok {
					apart[x.X] = true
				}
			}
		}
	case *ast.Call:
		// Which dimension $size and the like ask about is a value (LRM 20.7).
		if id, ok := n.Func.(*ast.Ident); ok && typeQueries[id.Name] && len(n.Args) > 0 {
			addExpr(n.Args[0])
		}
	}
}

// functionWrites records the writes within root, a statement of f, as made by proc.
func (c *checker) functionWrites(f *calledFunction, root ast.Node, proc *procInfo) {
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
		for _, t := range ts {
			shared := false
			switch {
			case t.hier:
				continue
			case t.sym.Kind == SymFunction:
				// The function's name is its result (LRM 13.4.1).
				if t.sym.Decl != f.scope.Node || defaultAutomatic(f.scope) {
					continue
				}
				shared = true
			case inScope(t.sym.Scope, f.scope):
				// A local declared static is shared in an automatic function too. A
				// ref argument is the variable it is given (LRM 13.5.2).
				if t.sym.Kind != SymVariable && t.sym.Kind != SymArg || automaticSymbol(t.sym) {
					continue
				}
				if a, ok := t.sym.Decl.(*ast.Arg); ok && inheritedArg(t.sym.Scope, a).Direction == ast.DirRef {
					continue
				}
				shared = true
			case !exclusiveKind(proc.kind) && isNetSymbol(t.sym):
				continue // an error of its own
			}
			c.recordWrite(t, proc, f.first.at, f.first.from, s, lhs, shared, f)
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
