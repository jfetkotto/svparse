package sema

import (
	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
)

// memberAccess is "local" or "protected" for a class property or method
// declared so (LRM 8.18), and "" for a public member or anything that is not
// a class member.
func memberAccess(sym *Symbol) string {
	if sym == nil || sym.Scope == nil || sym.Scope.Kind != ScopeClass {
		return ""
	}
	switch d := sym.Decl.(type) {
	case *ast.Typedef:
		return d.Access
	case *ast.Variable:
		return d.Access
	case *ast.Function:
		return d.Access
	case *ast.Task:
		return d.Access
	}
	return ""
}

// checkAccess returns false and reports a use of a class member where LRM
// 8.18 hides it. A local member is visible only inside its own class; a
// protected one also inside the classes derived from it. Inside means within
// the class body, a method defined out of block, or a class nested in it
// (LRM 8.23).
func (b *binder) checkAccess(at ast.Node, sym *Symbol) bool {
	access := memberAccess(sym)
	if access == "" || b.scope == nil || b.m.canAccess(b.scope, sym.Scope, access) {
		return true
	}
	b.errorf(diag.CodeClassRule, "8.18", at.Pos(), "%s member %q of class %s is not visible here", access, sym.Name, sym.Scope.Name)
	return false
}

// canAccess says whether code in scope from may use a member with the given
// access declared in the class scope owner.
func (m *Model) canAccess(from, owner *Scope, access string) bool {
	for s := from; s != nil; s = s.Parent {
		if s.Kind != ScopeClass {
			continue
		}
		if s == owner || (access == "protected" && m.derivesFrom(s, owner)) {
			return true
		}
	}
	return false
}

// derivesFrom says whether the class scope cs extends base, directly or not.
func (m *Model) derivesFrom(cs, base *Scope) bool {
	s := m.superScope(cs)
	for i := 0; s != nil && i <= maxDepth; i++ {
		if s == base {
			return true
		}
		s = m.superScope(s)
	}
	return false
}
