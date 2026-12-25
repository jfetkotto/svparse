package sema

import "github.com/jfetkotto/svparse/v2/ast"

// The value given to a class parameter with an explicit type must be
// assignment compatible with that type (LRM 6.20.2, 6.22.3), as for a module
// parameter. Making the specialization finds a value that is not, and gives no
// type then (specialize); but that runs for whoever first asks for the type,
// so the finding is made here, by a walk of every override written in the
// source: of a handle's type, a typedef, an extends or implements, a scope
// "C#(...)::", or a type argument of another class. Each is checked once,
// wherever it is written, whether or not the module it is in is instantiated.

// overrideWalker visits the class parameter overrides of a file.
type overrideWalker struct {
	c     *nameChecker
	scope *Scope
}

func (w *overrideWalker) Visit(n ast.Node) ast.Visitor {
	if n == nil || shadowedDefinition(w.c.m, n) {
		return nil
	}
	switch n := n.(type) {
	case *ast.Type:
		w.c.typeOverrides(w.scope, n)
	case *ast.ParameterizedName:
		path := []string{n.Name}
		if n.Scope != nil {
			var ok bool
			if path, ok = exprPath(n.Scope); !ok {
				break
			}
			path = append(path, n.Name)
		}
		w.c.classOverrides(w.scope, lookupPath(w.scope, path, n.Pos()), n.Overrides)
	}
	if s, ok := w.c.m.ScopeOf(n); ok && s != w.scope {
		return &overrideWalker{c: w.c, scope: s}
	}
	return w
}

// lookupPath finds the symbol path, a name or "a::b" written at at, names from
// s, as the binder does (LRM 26.3): a class declared below is passed over for
// one of the same name further out.
func lookupPath(s *Scope, path []string, at ast.Position) *Symbol {
	if s == nil || len(path) == 0 {
		return nil
	}
	if len(path) == 1 {
		return s.LookupAt(path[0], at).Symbol
	}
	return s.LookupQualifiedAt(path, at).Symbol
}

// exprPath is the names of "a::b" or "a", the scope of a ParameterizedName.
func exprPath(e ast.Expr) ([]string, bool) {
	switch x := e.(type) {
	case *ast.Ident:
		return []string{x.Name}, true
	case *ast.ScopedName:
		return scopedPath(x)
	case *ast.ParameterizedName:
		if x.Scope == nil {
			return []string{x.Name}, true
		}
		return scopedPath(&ast.ScopedName{Scope: x.Scope, Name: x.Name})
	}
	return nil, false
}

// typeOverrides checks the overrides a type written in scope s carries: of
// the class it names, and of the classes of its qualifier, "A #(1)::B #(2)::t".
func (c *nameChecker) typeOverrides(s *Scope, t *ast.Type) {
	if s == nil {
		return
	}
	segs := splitQual(t.PackageQualifier)
	if t.PackageQualifier == "" {
		segs = nil
	}
	if len(t.ParamOverrides) > 0 {
		c.classOverrides(s, lookupPath(s, append(segs[:len(segs):len(segs)], t.Name), t.Position), t.ParamOverrides)
	}
	for i := range segs {
		var ov []ast.ParamOverride
		switch {
		case i == t.QualifierSegment:
			ov = t.QualifierOverrides
		case i < len(t.ScopeOverrides):
			ov = t.ScopeOverrides[i]
		}
		if len(ov) > 0 {
			c.classOverrides(s, lookupPath(s, segs[:i+1], t.Position), ov)
		}
	}
}

// classOverrides reports a value in ovs, written in scope s for the class sym,
// that cannot be assigned to its parameter. A value whose type or whose
// parameter's type is not known here is left alone.
func (c *nameChecker) classOverrides(s *Scope, sym *Symbol, ovs []ast.ParamOverride) {
	if s == nil || sym == nil || sym.Kind != SymClass || sym.Child == nil || len(ovs) == 0 || c.suppress > 0 {
		return
	}
	decl, ok := sym.Decl.(*ast.Class)
	if !ok || len(decl.Params) == 0 {
		return
	}
	b := &binder{m: c.m, scope: s, quiet: true}
	cl, ok := b.classType(sym).(*Class)
	if !ok || cl.Generic != nil {
		return
	}
	_, _, bad := b.specializeArgs(sym, cl, decl, ovs, sym.Pos(), b)
	c.set.AddAll(bad)
}
