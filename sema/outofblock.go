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
