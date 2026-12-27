package sema

import (
	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
)

// CheckUpwardCall checks the upward call r.Call against sym, the task or
// function elaboration found for it above an instance (LRM 23.8, 23.8.1), for
// what the name check and the statement check report of a call they can
// resolve: the number, names and directions of its arguments (LRM 13.5), and
// a task called as a statement of a function (LRM 13.4). The arguments are
// bound where the call is written. What depends on the call's value, such as
// a void function or a task used as one and the types of its arguments, is
// reported where expressions are bound with the instance's environment (see
// Env.Subroutine).
func (m *Model) CheckUpwardCall(r UpwardRef, sym *Symbol) []diag.Diagnostic {
	if r.Call == nil || sym == nil || sym.Kind != SymFunction && sym.Kind != SymTask {
		return nil
	}
	b := m.newBinder(r.Scope)
	b.quiet = true
	b.checkArguments(r.Call, sym, b.formalOf(sym, nil, r.Path, r.At))
	if sym.Kind == SymTask {
		if fn := callingFunction(r.Scope, r.Call); fn != nil {
			b.errorf(diag.CodeInvalidStatement, "13.4", r.Call.Pos(), "function %q calls the task %q, which may block", fn.Name, sym.Name)
		}
	}
	return b.diags()
}

// callingFunction is the function whose body has call, written in scope s, as
// a statement of its own outside any fork ... join_none, whose processes may
// wait (LRM 13.4, 13.4.4); nil if there is none.
func callingFunction(s *Scope, call *ast.Call) *ast.Function {
	var fn *ast.Function
	for ; s != nil && fn == nil; s = s.Parent {
		switch n := s.Node.(type) {
		case *ast.Function:
			fn = n
		case *ast.Task:
			return nil
		}
		if s.Def != nil {
			return nil
		}
	}
	if fn == nil {
		return nil
	}
	found := false
	var visit func(root ast.Node, spawned bool)
	visit = func(root ast.Node, spawned bool) {
		ast.Inspect(root, func(x ast.Node) bool {
			if found {
				return false
			}
			switch x := x.(type) {
			case *ast.Block:
				if x != root && x.Fork {
					visit(x, spawned || x.Join == "join_none")
					return false
				}
			case *ast.ExprStmt:
				if x.X == ast.Expr(call) && !spawned {
					found = true
				}
			}
			return true
		})
	}
	visit(fn, false)
	if !found {
		return nil
	}
	return fn
}
