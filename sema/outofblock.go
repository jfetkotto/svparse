package sema

import "github.com/jfetkotto/svparse/v2/ast"

// A method or constraint defined outside its class is a part of it (LRM 8.24,
// 18.5.1): what it names has the values each specialization of the class gives,
// as if it were written in the class body.

// outOfBlock is the class that d, a declaration in s, defines a method or
// constraint of from outside, or nil if d is none.
func (m *Model) outOfBlock(s *Scope, d ast.Node) *Scope {
	class := ""
	switch d := d.(type) {
	case *ast.Function:
		class = d.Scope
	case *ast.Task:
		class = d.Scope
	case *ast.Constraint:
		class = d.Scope
	}
	if class == "" || s == nil {
		return nil
	}
	if own, ok := m.ScopeOf(d); ok {
		if own.Parent != nil && own.Parent.Kind == ScopeClass {
			return own.Parent
		}
		return nil
	}
	if sym := s.Lookup(class).Symbol; sym != nil && sym.Kind == SymClass {
		return sym.Child
	}
	return nil
}

// OutOfBlock is the scope of the class that d, a declaration written in s,
// defines a method or constraint of from outside (LRM 8.24, 18.5.1), or nil if
// it does not. per is the innermost class with parameters that has it in its
// body, which is a type per specialization (LRM 8.25), if there is one.
func (m *Model) OutOfBlock(s *Scope, d ast.Node) (class *Scope, per *ast.Class) {
	class = m.outOfBlock(s, d)
	for in := class; in != nil; in = in.Parent {
		if cl, ok := in.nodeClass(); ok && len(cl.Params) > 0 {
			return class, cl
		}
	}
	return class, nil
}

// OutOfBlockBodies are the methods and constraints of the class with scope cs
// that are defined outside it, which is in the scope the class is declared in
// (LRM 8.24).
func (m *Model) OutOfBlockBodies(cs *Scope) []ast.Decl {
	s := cs.Parent
	if s == nil {
		return nil
	}
	by, ok := m.bodies.Load(s)
	if !ok {
		found := map[*Scope][]ast.Decl{}
		var note func(ds []ast.Decl)
		note = func(ds []ast.Decl) {
			for _, d := range ds {
				if g, ok := d.(*ast.GenerateRegion); ok {
					note(g.Body)
				}
				if in := m.outOfBlock(s, d); in != nil {
					found[in] = append(found[in], d)
				}
			}
		}
		switch n := s.Node.(type) {
		case *ast.Package:
			note(n.Body)
		case *ast.Container:
			note(n.Body)
		case *ast.Class:
			note(n.Body)
		case *ast.GenerateBlock:
			note(n.Body)
		case nil:
			for _, f := range m.comp.files {
				if us, _ := m.UnitScope(f.Path); us == s {
					note(f.Decls)
				}
			}
		}
		by, _ = m.bodies.LoadOrStore(s, found)
	}
	return by.(map[*Scope][]ast.Decl)[cs]
}

// staticBody finds the unique definition of an extern static function in
// the declaring class's enclosing scope (LRM 8.24). Keep the prototype as
// the symbol for specialization and defaults, but use the definition's
// scope for its arguments and locals (LRM 13.4.3).
func (m *Model) staticBody(sym *Symbol, proto *ast.Function) (*ast.Function, *Scope) {
	if !proto.Prototype || !proto.Static || proto.Pure || !isMethod(sym) {
		return nil, nil
	}
	var fn *ast.Function
	for _, d := range m.OutOfBlockBodies(sym.Scope) {
		if f, ok := d.(*ast.Function); ok && !f.Prototype && sameName(f.Name, proto.Name) {
			if fn != nil {
				return nil, nil
			}
			fn = f
		}
	}
	if fn == nil || len(fn.Args) != len(proto.Args) || writtenBefore(fn.Pos(), proto.Pos()) {
		return nil, nil
	}
	scope, ok := m.ScopeOf(fn)
	if !ok {
		return nil, nil
	}
	// A mismatched header cannot supply a constant value. Leave reporting
	// the mismatch to the declaration check, even if evaluation runs first.
	c := checker{m: m}
	c.outOfBlockRules(sym.Scope.Parent, scope, fn.Name, fn.Scope, fn.ReturnType, fn.Args, true, fn.Pos())
	if c.set.HasErrors() {
		return nil, nil
	}
	for i, a := range fn.Args {
		if a.DefaultExpr != nil {
			d := proto.Args[i].DefaultExpr
			if d == nil || ast.ExprString(d) != ast.ExprString(a.DefaultExpr) {
				return nil, nil
			}
		}
	}
	return fn, scope
}

// staticReference checks references even in unevaluated defaults and branches
// (LRM 13.4.3), without running either (LRM 13.5.3, 12.4). Resolve names in
// their own blocks so that a local can hide a static property.
func (m *Model) staticReference(s *Scope, root ast.Node) (bad ast.Expr, property *Symbol) {
	ast.Inspect(root, func(n ast.Node) bool {
		if bad != nil || n == nil {
			return false
		}
		if in, ok := m.ScopeOf(n); ok && in != s {
			bad, property = m.staticReference(in, n)
			return false
		}
		var sym *Symbol
		switch x := n.(type) {
		case *ast.PatternItem:
			// A structure key names a member, not a variable.
			bad, property = m.staticReference(s, x.Value)
			return false
		case *ast.Ident:
			sym = s.valueAt(x.Name, x.Pos(), x)
		case *ast.ScopedName:
			sym = scopedSymbol(s, x)
		case *ast.MemberSelect:
			sym = m.declaredMember(s, x)
		default:
			return true
		}
		if sym != nil && isProperty(sym) && isStaticProperty(sym) {
			bad, property = n.(ast.Expr), sym
		}
		return true
	})
	return bad, property
}
