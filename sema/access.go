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

// checkAccess reports a use of a local or protected class member where LRM
// 8.18 hides it. A local member is visible only inside its own class; a
// protected one also inside the classes derived from it. Inside means within
// the class body, a method defined out of block, or a class nested in it
// (LRM 8.23).
func (b *binder) checkAccess(at ast.Node, sym *Symbol) {
	access := memberAccess(sym)
	if access == "" || b.scope == nil || b.m.canAccess(b.scope, sym.Scope, access) {
		return
	}
	b.errorf(diag.CodeClassRule, "8.18", at.Pos(), "%s member %q of class %s is not visible here", access, sym.Name, sym.Scope.Name)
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

// specializedAccess checks the actual declaring specialization. Protected access
// follows the bases of the enclosing class, including a base supplied as a
// type parameter (LRM 8.18, 8.25).
func (b *binder) specializedAccess(t ast.Node, cl *Class, member *Symbol) bool {
	access := memberAccess(member)
	if access == "" {
		return true
	}
	owner := b.aliasAncestor(cl, member.Scope)
	for s := b.scope; s != nil; s = s.Parent {
		if s.Kind != ScopeClass || access == "local" && s != member.Scope {
			continue
		}
		if owner != nil && sameClass(owner, b.aliasAncestor(b.currentClass(s), member.Scope)) {
			return true
		}
	}
	b.errorf(diag.CodeClassRule, "8.18", t.Pos(), "%s member %q of class %s is not visible here", access, member.Name, member.Scope.Name)
	return false
}

// aliasAncestor follows the concrete extends clauses to the specialization
// of owner that supplies an inherited typedef (LRM 8.13, 8.25).
func (b *binder) aliasAncestor(cl *Class, owner *Scope) *Class {
	for depth := 0; cl != nil && depth <= maxDepth; depth++ {
		cs := b.scopeOfClass(cl)
		if cs == owner {
			return cl
		}
		sym := classSymbol(cs)
		decl, ok := cs.nodeClass()
		if sym == nil || !ok || len(decl.ExtendsTypes) == 0 {
			return nil
		}
		ext := &decl.ExtendsTypes[0]
		r := b.inSpecialization(cl, sym, false, ext.Position, func() specResult {
			if cl.OpenBase {
				if p, ok := cs.Own(ext.Name); ok && p.Kind == SymTypeParam {
					return specResult{typ: Resolve(b.typeParamType(p))}
				}
			} else if b.m.superScope(cs) != nil {
				return specResult{typ: b.baseOf(cs)}
			}
			return specResult{typ: Invalid}
		})
		cl, _ = r.typ.(*Class)
	}
	return nil
}
