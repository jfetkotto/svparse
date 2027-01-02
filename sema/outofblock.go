package sema

import (
	"strings"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
)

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

// checkReferences checks references even in unevaluated defaults and
// branches (LRM 13.4.3), without running either (LRM 13.5.3, 12.4). Resolve
// names in their own blocks so a local can hide an outer variable.
func (it *interp) checkReferences(scope *Scope) bool {
	if it.caller != nil && it.caller.checked != nil {
		if _, ok := it.caller.checked.lookup(it.sym, it.env); ok {
			it.checked = it.caller.checked
			return true
		}
	}
	w := constantReferences{b: it.b, running: it.sym, seen: make(checkedReferences)}
	w.classCall = it.b.m.dependsOn(it.sym, true).classCall
	w.enqueue(it.sym, it.env, nil)
	// Follow even calls in skipped branches. A work list bounds the stack
	// independently of how many functions call each other.
	for len(w.todo) > 0 && w.bad == nil {
		call := w.todo[0]
		w.current = call
		w.todo = w.todo[1:]
		sym := call.sym
		fn, ok := sym.Decl.(*ast.Function)
		if !ok {
			continue
		}
		body := sym.Child
		if sym == it.sym {
			fn, body = it.fn, scope
		} else if fn.Prototype {
			fn, body = it.b.m.staticBody(sym, fn)
		}
		if fn != nil && body != nil {
			call.body = fn
			done := w.use(call.env)
			w.function(sym, fn, body)
			done()
		}
	}
	if w.bad == nil {
		if w.classCall {
			it.checked = w.seen
		}
		return true
	}
	if w.variable != nil {
		it.b.nonlocalVariable(w.bad.(ast.Expr), w.variable)
	} else if w.limit {
		it.b.errorf(diag.CodeConstantLimit, "", w.bad.Pos(), "checking references in %q exceeds the specialization work limit", it.sym.Name)
		it.env.limit = true
	}
	return false
}

type referenceCall struct {
	sym    *Symbol
	env    *Env
	body   *ast.Function
	parent *referenceCall
	via    ast.Expr
	depth  int
}

type constantReferences struct {
	b         *binder
	seen      checkedReferences
	todo      []*referenceCall
	current   *referenceCall
	work      int
	local     *Scope
	fn        *Symbol
	targets   map[ast.Expr]Type
	classCall bool
	running   *Symbol
	bad       ast.Node
	variable  *Symbol
	limit     bool
}

// checkedReferences compares parameter values and types as well as
// the symbol. Different specializations can call different helpers
// or give an argument pattern different types (LRM 8.25).
type checkedReferences map[specKey][]*Env

func (seen checkedReferences) lookup(sym *Symbol, env *Env) (specKey, bool) {
	step := specStep{params: env.Params, types: env.Types}
	k := specKey{sym: sym, hash: step.sum()}
	for _, prev := range seen[k] {
		if prev == env || sameValues(prev.Params, env.Params) && sameTypes(prev.Types, env.Types) {
			return k, true
		}
	}
	return k, false
}

// enqueue bounds even a chain of specializations that never repeats.
func (w *constantReferences) enqueue(sym *Symbol, env *Env, via ast.Expr) bool {
	k, ok := w.seen.lookup(sym, env)
	if ok {
		return true
	}
	next := &referenceCall{sym: sym, env: env, parent: w.current, via: via}
	if w.current != nil {
		next.depth = w.current.depth + 1
		// A branching recursion can exhaust the budget at a shallow
		// depth. Reserve half the work for distinct helpers.
		if (next.depth >= maxCallDepth || w.work >= maxProbeWork/2) && w.repeatedBody(next) {
			return true
		}
	}
	// The initial call already has its environment. Charge only the
	// helpers the walk adds, including the strings their parameters hold.
	if len(w.seen) != 0 {
		w.work++
		for _, v := range env.Params {
			w.work += len(v.Str) / specWorkBytes
		}
	}
	if w.work > maxProbeWork {
		return false
	}
	w.seen[k] = append(w.seen[k], env)
	w.todo = append(w.todo, next)
	return true
}

// use keeps the evaluation limits of the caller in force while resolving
// types and further specializations in a helper's environment.
func (w *constantReferences) use(env *Env) func() {
	caller := w.b.env
	if env == caller {
		return func() {}
	}
	env.takeCount(caller)
	done := w.b.useEnv(env)
	return func() {
		done()
		caller.takeCount(env)
	}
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

// needsTarget limits type resolution in skipped code to assignment
// patterns and class-qualified calls (LRM 10.9, 6.22.3, 8.23).
func (w *constantReferences) needsTarget(s *Scope, e ast.Expr) bool {
	switch x := unparen(e).(type) {
	case *ast.AssignPattern:
		return true
	case *ast.ScopedName:
		return possibleMethod(s, x)
	case *ast.Call:
		f, ok := x.Func.(*ast.ScopedName)
		return ok && w.b.m.classCallScope(s, f) != nil
	}
	return false
}

func (w *constantReferences) target(e ast.Expr, t Type) {
	switch x := unparen(e).(type) {
	case *ast.AssignPattern, *ast.Call, *ast.ScopedName:
		if w.targets == nil {
			w.targets = make(map[ast.Expr]Type)
		}
		w.targets[x] = Resolve(t)
	}
}

// pattern passes each nested pattern the type of its element or field.
// A bare key names a field in a structure, but may be a variable used as
// an index in an array (LRM 10.9.1, 10.9.2).
func (w *constantReferences) pattern(s *Scope, p *ast.AssignPattern) {
	b := w.b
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

// allowedSystemCall uses the constant system function categories
// (LRM 11.2.1, 20.4.1). A statement may instead be a system task,
// ignored under 13.4.3. Discarding a function result still calls it.
func allowedSystemCall(name string, statement bool) bool {
	if constantFunctions[name] || typeQueries[name] || name == "$timeunit" || name == "$timeprecision" {
		return true
	}
	if !statement || varyingFunctions[name] || strings.HasPrefix(name, "$dist_") {
		return false
	}
	switch name {
	case "$fopen", "$feof", "$fgetc", "$fgets", "$fread", "$ferror", "$ftell", "$fseek", "$rewind", "$ungetc", "$fscanf", "$sscanf":
		return false
	}
	return true
}

// checkClassCall checks the specialized input and returned value types
// for assignment compatibility (LRM 6.22.3, 13.5.1). Keep nested calls
// optional and never evaluate the arguments here (see bindOptional).
func (w *constantReferences) checkClassCall(call *ast.Call, source ast.Expr, fn *Symbol, cl *Class, statement bool) bool {
	b := w.b
	if !b.checkArguments(call, fn, nil) {
		return false
	}
	if len(call.Args) == 0 && statement {
		return true
	}
	outer := b.set
	b.set = diag.Set{}
	b.optional++
	b.bindActuals(call.Args, fn, cl)
	if !statement {
		result := b.returnTypeIn(cl, fn, call.Pos())
		if Resolve(result) == Void {
			b.errorf(diag.CodeInvalidExpression, "13.4.1", call.Pos(), "void function %q cannot be used as an expression", fn.Name)
		} else if target := w.targets[source]; target != nil {
			b.checkAssignTypes(target, call, result)
		}
	}
	b.optional--
	ok := !b.set.HasErrors()
	outer.AddAll(b.diags())
	b.set = outer
	return ok
}

// called resolves both the name and the specialization of a helper. The
// latter supplies types for its formals and any calls in its body (LRM
// 6.20.3, 8.25). An inherited method uses the base specialization chosen
// by the enclosing class even when called without a qualifier (LRM 8.13).
func (w *constantReferences) called(s *Scope, call *ast.Call) (*Symbol, *Class) {
	b := w.b
	if f, ok := call.Func.(*ast.ScopedName); ok {
		if qualifier := b.m.classCallScope(s, f); qualifier != nil {
			var fn *Symbol
			var cl *Class
			if qualifier.Kind == SymTypeParam {
				fn, cl = b.typeParameterMethod(qualifier, f)
			} else {
				path, _ := scopedPath(f)
				cl = b.exprScope(f, path)
				fn = b.constantMethod(cl, f, call)
			}
			if fn == nil {
				w.bad = call
			}
			return fn, cl
		}
	}
	fn := calledByName(s, call)
	if fn == nil {
		return nil, nil
	}
	if w.classCall && !b.constantInputs(call.Func, fn) {
		w.bad = call
		return nil, nil
	}
	if cs := b.m.heir(s, fn); cs != nil {
		return fn, b.currentClass(cs)
	}
	return fn, nil
}

// repeatedBody bounds value recursion through any number of helpers.
// Values can change array shapes even with the same type arguments
// (LRM 8.25, 7.6), so only stop at the depth or work threshold. An
// unconditional skipped cycle still has the work limit. Each executed
// specialization needs a successful reference check (LRM 13.4.3).
func (w *constantReferences) repeatedBody(next *referenceCall) bool {
	for prev := next.parent; prev != nil; prev = prev.parent {
		if prev.sym != next.sym || !sameTypes(prev.env.Types, next.env.Types) {
			continue
		}
		if next.sym == w.running {
			return true
		}
		for step := next; step != prev; step = step.parent {
			if conditionalCall(step.parent.body, step.via) {
				return true
			}
		}
		return false
	}
	return false
}

func conditionalCall(f *ast.Function, call ast.Expr) bool {
	// Either the call itself or an earlier return can be conditional.
	var path []ast.Node
	var guarded, done bool
	ast.Inspect(f, func(n ast.Node) bool {
		if done {
			return false
		}
		if n == nil {
			path = path[:len(path)-1]
			return false
		}
		if _, ret := n.(*ast.Return); ret || n == call {
			guarded = conditionalPath(path, n)
			done = guarded || n == call
		}
		path = append(path, n)
		return !done
	})
	return guarded
}

// conditionalPath recognizes branches without evaluating conditions
// or running skipped code (LRM 11.4.11, 12.4, 12.5, 12.7).
func conditionalPath(path []ast.Node, child ast.Node) bool {
	for i := len(path) - 1; i >= 0; i-- {
		switch x := path[i].(type) {
		case *ast.If:
			if child == x.Then || child == x.Else {
				return true
			}
		case *ast.Conditional:
			if child == x.Then || child == x.Else {
				return true
			}
		case *ast.CaseItem, *ast.While, *ast.Repeat, *ast.For, *ast.Foreach:
			return true
		case *ast.Binary:
			if child == x.Y && (x.Op == "&&" || x.Op == "||") {
				return true
			}
		}
		child = path[i]
	}
	return false
}

func (w *constantReferences) walk(s *Scope, root ast.Node) {
	if root == nil || w.bad != nil {
		return
	}
	b := w.b
	declared := func(scope *Scope, e ast.Expr, a *ast.Type, dims []ast.Dim) {
		if w.needsTarget(s, e) {
			b.withScope(scope, func() { w.target(e, b.varType(a, dims)) })
		}
	}
	var statement ast.Expr
	ast.Inspect(root, func(n ast.Node) bool {
		if w.bad != nil || n == nil {
			return false
		}
		if in, ok := b.m.ScopeOf(n); ok && in != s {
			w.walk(in, n)
			return false
		}
		if b.bareMethodSelect(s, n) {
			w.bad = n
			return false
		}
		var sym *Symbol
		node := n
		if f, ok := n.(*ast.ScopedName); ok {
			var t Type
			sym, t = b.scopedOperand(s, f)
			if sym == nil && t != nil {
				if cl, ok := t.(*Class); ok {
					b.errorf(diag.CodeUndeclared, "8.23", f.Pos(), "class %s has no member %q", cl.Name, f.Name)
				} else {
					b.errorf(diag.CodeClassRule, "8.23", f.Pos(), "%s is not a class or covergroup type", t)
				}
				w.bad = f
				return false
			}
			if sym != nil && isMethod(sym) {
				node = bareMethodCall(f)
			}
		}
		switch x := node.(type) {
		case *ast.Block:
			if w.classCall && x.Fork {
				b.errorf(diag.CodeNotConstant, "13.4.3", x.Pos(), "fork is not allowed in a constant function")
				w.bad = x
				return false
			}
		case *ast.Variable:
			declared(s, x.InitialExpr, &x.Type, x.UnpackedDims)
		case *ast.Arg:
			declared(s, x.DefaultExpr, &x.Type, x.UnpackedDims)
		case *ast.ExprStmt:
			statement = unparen(x.X)
		case *ast.Return:
			if w.needsTarget(s, x.Value) {
				w.target(x.Value, b.returnType(w.fn))
			}
		case *ast.Assign:
			if w.needsTarget(s, x.RHS) {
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
			if id, ok := x.Func.(*ast.Ident); ok && w.classCall && strings.HasPrefix(id.Name, "$") {
				if !allowedSystemCall(id.Name, x == statement) {
					b.notConst("13.4.3", x, "constant function cannot call %s", id.Name)
					w.bad = x
					return false
				}
			}
			var fn *Symbol
			var cl *Class
			b.withScope(s, func() { fn, cl = w.called(s, x) })
			if fn == nil {
				return w.bad == nil
			}
			env := b.env
			if cl != nil {
				env = b.memberEnv(cl, fn, 0)
			}
			if env == nil {
				return true
			}
			source := n.(ast.Expr)
			if source != x && fn == w.fn && sameTypes(env.Types, w.current.env.Types) && sameValues(env.Params, w.current.env.Params) {
				if decl, ok := fn.Decl.(*ast.Function); ok && decl.ReturnType.Name != "void" {
					b.errorf(diag.CodeInvalidExpression, "13.5.5", x.Pos(), "a recursive call of %q needs parentheses", fn.Name)
					w.bad = source
					return false
				}
			}
			if !w.enqueue(fn, env, source) {
				w.bad, w.limit = x, true
				return false
			}
			done := w.use(env)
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
			done()
			f, scoped := x.Func.(*ast.ScopedName)
			if !scoped || cl == nil {
				return true
			}
			// Check references before binding the arguments. An array
			// pattern key may read a nonlocal variable (LRM 13.4.3).
			w.walk(s, f.Scope)
			for _, arg := range x.Args {
				w.walk(s, arg)
			}
			if w.bad == nil {
				b.withScope(s, func() {
					if !w.checkClassCall(x, source, fn, cl, source == statement) {
						w.bad = x
					}
				})
			}
			return false
		case *ast.Ident:
			if w.classCall && varyingFunctions[x.Name] {
				b.notConst("13.4.3", x, "constant function cannot call %s", x.Name)
				w.bad = x
				return false
			}
			sym = s.valueAt(x.Name, x.Pos(), x)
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
