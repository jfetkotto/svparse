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

// nonlocalReference checks references even in unevaluated defaults and
// branches (LRM 13.4.3), without running either (LRM 13.5.3, 12.4). Resolve
// names in their own blocks so a local can hide an outer variable.
func (it *interp) nonlocalReference(scope *Scope) (ast.Expr, *Symbol) {
	w := constantReferences{it: it, seen: map[*Symbol]bool{it.sym: true}}
	w.function(it.sym, it.fn, scope)
	// Follow even calls in skipped branches. A work list bounds the stack
	// independently of how many functions call each other.
	for len(w.todo) > 0 && w.bad == nil {
		sym := w.todo[0]
		w.todo = w.todo[1:]
		fn, ok := sym.Decl.(*ast.Function)
		if !ok {
			continue
		}
		body := sym.Child
		if fn.Prototype {
			fn, body = it.b.m.staticBody(sym, fn)
		}
		if fn != nil && body != nil {
			w.function(sym, fn, body)
		}
	}
	return w.bad, w.variable
}

type constantReferences struct {
	it       *interp
	seen     map[*Symbol]bool
	todo     []*Symbol
	local    *Scope
	fn       *Symbol
	targets  map[*ast.AssignPattern]Type
	bad      ast.Expr
	variable *Symbol
}

// function checks defaults at the declaration and locals in the definition
// (LRM 8.24, 13.5.3).
func (w *constantReferences) function(sym *Symbol, fn *ast.Function, body *Scope) {
	w.local, w.fn = body, sym
	args := formalArgs(sym)
	for i := range args {
		if args[i].DefaultExpr != nil {
			w.walk(sym.Scope, &args[i])
		}
	}
	for _, d := range fn.Decls {
		w.walk(body, d)
	}
	for _, st := range fn.Stmts {
		w.walk(body, st)
	}
}

// target remembers the type supplied by a pattern's context (LRM 10.9).
// Only a pattern needs it. Ordinary expressions in skipped branches are
// inspected without binding or evaluating them.
func (w *constantReferences) target(e ast.Expr, t Type) {
	if p, ok := unparen(e).(*ast.AssignPattern); ok {
		if w.targets == nil {
			w.targets = make(map[*ast.AssignPattern]Type)
		}
		w.targets[p] = Resolve(t)
	}
}

// pattern passes each nested pattern the type of its element or field.
// A bare key names a field in a structure, but may be a variable used as
// an index in an array (LRM 10.9.1, 10.9.2).
func (w *constantReferences) pattern(s *Scope, p *ast.AssignPattern) {
	b := w.it.b
	t := w.targets[p]
	if p.Type != nil {
		b.withScope(s, func() { t = Resolve(b.typeFromName(p.Type)) })
	}
	elem, _, _ := arrayElemIndex(t)
	var fields []Member
	switch t := t.(type) {
	case *PackedArray:
		elem = t.Elem
	case *Struct:
		fields = t.Members
	case *Union:
		fields = t.Members
	}
	for i, item := range p.Items {
		value, target := item, elem
		if pi, ok := item.(*ast.PatternItem); ok {
			value = pi.Value
			if pi.Key != nil && (indexedByKey(t) || !keyIsName(pi.Key)) {
				w.walk(s, pi.Key)
			}
			if id, ok := pi.Key.(*ast.Ident); ok {
				for _, f := range fields {
					if sameName(f.Name, id.Name) {
						target = f.Type
						break
					}
				}
			}
		} else if i < len(fields) {
			target = fields[i].Type
		}
		w.target(value, target)
		w.walk(s, value)
	}
}

// called resolves a type parameter qualifier in the specialization of the
// constant call. Its default may name a different function (LRM 6.20.3, 8.25).
func (w *constantReferences) called(s *Scope, call *ast.Call) *Symbol {
	if f, ok := call.Func.(*ast.ScopedName); ok {
		if id, ok := f.Scope.(*ast.Ident); ok {
			if t := s.Lookup(id.Name).Symbol; t != nil && t.Kind == SymTypeParam {
				b := w.it.b
				if cl, ok := Resolve(b.typeParamType(t)).(*Class); ok {
					if member := b.classMember(cl, f.Name); member != nil && member.Kind == SymFunction {
						return member
					}
				}
				return nil
			}
		}
	}
	return calledByName(s, call)
}

func (w *constantReferences) walk(s *Scope, root ast.Node) {
	if root == nil || w.bad != nil {
		return
	}
	b := w.it.b
	declared := func(scope *Scope, e ast.Expr, a *ast.Type, dims []ast.Dim) {
		if _, ok := unparen(e).(*ast.AssignPattern); ok {
			b.withScope(scope, func() { w.target(e, b.varType(a, dims)) })
		}
	}
	ast.Inspect(root, func(n ast.Node) bool {
		if w.bad != nil || n == nil {
			return false
		}
		if in, ok := b.m.ScopeOf(n); ok && in != s {
			w.walk(in, n)
			return false
		}
		var sym *Symbol
		switch x := n.(type) {
		case *ast.Variable:
			declared(s, x.InitialExpr, &x.Type, x.UnpackedDims)
		case *ast.Arg:
			declared(s, x.DefaultExpr, &x.Type, x.UnpackedDims)
		case *ast.Return:
			if _, ok := unparen(x.Value).(*ast.AssignPattern); ok {
				w.target(x.Value, b.returnType(w.fn))
			}
		case *ast.Assign:
			if _, ok := unparen(x.RHS).(*ast.AssignPattern); ok {
				b.withScope(s, func() {
					if lhs := b.bindSelf(x.LHS); lhs != nil {
						w.target(x.RHS, lhs.Type())
					}
				})
			}
		case *ast.AssignPattern:
			w.pattern(s, x)
			return false
		case *ast.Call:
			if fn := w.called(s, x); fn != nil {
				if !w.seen[fn] {
					w.seen[fn] = true
					w.todo = append(w.todo, fn)
				}
				formals := formalArgs(fn)
				for i, arg := range x.Args {
					if named, ok := arg.(*ast.NamedArg); ok {
						i, arg = formalIndex(formals, named.Name), named.Value
					}
					if i >= 0 && i < len(formals) {
						a := &formals[i]
						declared(fn.Scope, arg, &a.Type, a.UnpackedDims)
					}
				}
			}
		case *ast.Ident:
			sym = s.valueAt(x.Name, x.Pos(), x)
		case *ast.ScopedName:
			sym = scopedSymbol(s, x)
		case *ast.MemberSelect:
			if member := b.m.declaredMember(s, x); member != nil && isStaticProperty(member) {
				sym = member
			}
		}
		if sym != nil && neverConstant(sym) && !inScope(sym.Scope, w.local) {
			w.bad, w.variable = n.(ast.Expr), sym
		}
		return true
	})
}
