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
	bad      ast.Expr
	variable *Symbol
}

// function checks defaults at the declaration and locals in the definition
// (LRM 8.24, 13.5.3).
func (w *constantReferences) function(sym *Symbol, fn *ast.Function, body *Scope) {
	w.local = body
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

func (w *constantReferences) walk(s *Scope, root ast.Node) {
	if root == nil || w.bad != nil {
		return
	}
	it := w.it
	b := it.b
	// A bare key names a member in a structure pattern, but may read
	// a variable as an index in an array pattern (LRM 10.9.1, 10.9.2).
	var array *ast.AssignPattern
	declared := func(e ast.Expr, t *ast.Type, dims []ast.Dim) {
		if p, ok := unparen(e).(*ast.AssignPattern); ok {
			b.withScope(s, func() {
				if len(dims) > 0 || indexedByKey(b.resolveType(t)) {
					array = p
				}
			})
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
			declared(x.InitialExpr, &x.Type, x.UnpackedDims)
		case *ast.Arg:
			declared(x.DefaultExpr, &x.Type, x.UnpackedDims)
		case *ast.Return:
			if w.local.Node == it.fn && indexedByKey(it.retType) {
				array, _ = unparen(x.Value).(*ast.AssignPattern)
			}
		case *ast.Assign:
			if p, ok := unparen(x.RHS).(*ast.AssignPattern); ok {
				if id, ok := unparen(x.LHS).(*ast.Ident); ok {
					if v := s.valueAt(id.Name, id.Pos(), id); v != nil && indexedByKey(b.typeOfSymbol(v)) {
						array = p
					}
				}
			}
		case *ast.AssignPattern:
			if x.Type != nil {
				b.withScope(s, func() {
					if indexedByKey(b.typeFromName(x.Type)) {
						array = x
					}
				})
			}
			if array == x {
				for _, item := range x.Items {
					if pi, ok := item.(*ast.PatternItem); ok && pi.Key != nil && keyIsName(pi.Key) {
						w.walk(s, pi.Key)
						if w.bad != nil {
							return false
						}
					}
				}
			}
		case *ast.PatternItem:
			if x.Key != nil && keyIsName(x.Key) {
				w.walk(s, x.Value)
				return false
			}
		case *ast.Call:
			if fn := calledByName(s, x); fn != nil && !w.seen[fn] {
				w.seen[fn] = true
				w.todo = append(w.todo, fn)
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
