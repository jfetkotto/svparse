package sema

import (
	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
	"github.com/jfetkotto/svparse/v2/svint"
)

// This file holds class objects for constant functions (LRM 8): a function
// can make objects with new, read and write their properties, and call their
// methods, virtual ones on the object's own class. Objects live only while
// the evaluation that made them runs: one cannot become the value of a
// parameter (see Model.Eval).

// object is a class object: its class, the class's scope, and the value of
// each of its properties, its base classes' included.
type object struct {
	class  *Class
	scope  *Scope
	fields map[*Symbol]Const
}

// isProperty reports whether sym is a class property.
func isProperty(sym *Symbol) bool {
	return sym.Kind == SymVariable && sym.Scope != nil && sym.Scope.Kind == ScopeClass
}

func isStaticProperty(sym *Symbol) bool {
	v, ok := sym.Decl.(*ast.Variable)
	return ok && v.IsStatic
}

// isMethod reports whether sym is a function or task declared in a class.
func isMethod(sym *Symbol) bool {
	return (sym.Kind == SymFunction || sym.Kind == SymTask) && sym.Scope != nil && sym.Scope.Kind == ScopeClass
}

func isStaticMethod(sym *Symbol) bool {
	switch d := sym.Decl.(type) {
	case *ast.Function:
		return d.Static
	case *ast.Task:
		return d.Static
	}
	return false
}

func isClassType(t Type) bool {
	_, ok := t.(*Class)
	return ok
}

// hasObject reports whether c is, or holds, an object handle. Parts of a
// value can be shared, so each slice of elements is looked at once.
func hasObject(c Const) bool {
	return holdsObject(c, map[*Const]bool{})
}

func holdsObject(c Const, seen map[*Const]bool) bool {
	if c.Kind == ConstObject {
		return true
	}
	if len(c.Elems) == 0 || seen[&c.Elems[0]] {
		return false
	}
	seen[&c.Elems[0]] = true
	for _, e := range c.Elems {
		if holdsObject(e, seen) {
			return true
		}
	}
	return false
}

// isSuperNew reports whether s is the statement "super.new(...);".
func isSuperNew(s ast.Stmt) bool {
	es, ok := s.(*ast.ExprStmt)
	if !ok {
		return false
	}
	call, ok := unparen(es.X).(*ast.Call)
	if !ok {
		return false
	}
	m, ok := call.Func.(*ast.MemberSelect)
	if !ok || m.Member != "new" {
		return false
	}
	_, ok = m.X.(*ast.Super)
	return ok
}

// classScope returns the class whose body s is in, and that body's scope.
func (b *binder) classScope(s *Scope) (*Class, *Scope) {
	for ; s != nil; s = s.Parent {
		if s.Kind != ScopeClass {
			continue
		}
		cl, ok := s.Node.(*ast.Class)
		if !ok || s.Parent == nil {
			return nil, nil
		}
		sym, ok := s.Parent.Own(cl.Name)
		if !ok || sym.Kind != SymClass {
			return nil, nil
		}
		t, _ := b.classType(sym).(*Class)
		return t, s
	}
	return nil, nil
}

// classMember finds member name of class cl, declared in it or inherited.
func (b *binder) classMember(cl *Class, name string) *Symbol {
	cs := b.scopeOfClass(cl)
	if cs == nil {
		return nil
	}
	if sym, ok := cs.syms[key(name)]; ok {
		return sym
	}
	sym, _ := b.m.inheritedMember(cs, name, nil)
	return sym
}

// bindThis binds "this" or "super" inside a class (LRM 8.11, 8.15).
func (b *binder) bindThis(e ast.Expr, super bool) BoundExpr {
	cl, _ := b.classScope(b.scope)
	if cl == nil {
		return bad(e)
	}
	if super {
		if cl.Super == nil {
			return bad(e)
		}
		cl = cl.Super
	}
	return &BThis{exprInfo: exprInfo{cl, e}, Super: super}
}

// bindNew binds "new(args)" for a handle of type target, "C::new(args)", or
// "new h" (LRM 8.7, 8.12, 8.25.1).
func (b *binder) bindNew(target Type, e *ast.New) BoundExpr {
	if e.Copy != nil {
		x := b.bindSelf(e.Copy)
		if x == nil {
			return bad(e)
		}
		return &BNew{exprInfo: exprInfo{x.Type(), e}, Copy: x}
	}
	cl, ok := Resolve(target).(*Class)
	if e.Scope != nil {
		if sc, isClass := Resolve(b.typeFromName(e.Scope)).(*Class); isClass {
			cl, ok = sc, true
		}
	}
	if !ok {
		return bad(e)
	}
	n := &BNew{exprInfo: exprInfo{target, e}, Class: cl}
	if cs := b.scopeOfClass(cl); cs != nil {
		if ctor, found := cs.syms["new"]; found && ctor.Kind == SymFunction {
			n.Ctor = ctor
			in := cl
			if b.probing() != nil || b.m.dependsOn(ctor, true).fixed() {
				in = nil
			}
			n.Args, n.Formals = b.bindActuals(e.Args, ctor, in)
		}
	}
	return n
}

func (b *binder) evalThis(n *BThis) (Const, bool) {
	env := b.environment()
	if env.cur == nil || env.cur.this == nil {
		return b.notConst("8.11", n.src, "this is only an object inside a method")
	}
	return Const{Kind: ConstObject, obj: env.cur.this}, true
}

func (b *binder) evalNew(n *BNew) (Const, bool) {
	if n.Copy != nil {
		x, ok := b.eval(n.Copy)
		if !ok {
			return Const{}, false
		}
		if x.Kind != ConstObject {
			return b.notConst("8.12", n.src, "new can only copy an object, not null")
		}
		o, ok := b.allocate(n.src, x.obj.class, x.obj.scope)
		if !ok {
			return Const{}, false
		}
		for sym, v := range x.obj.fields {
			o.fields[sym] = v // a shallow copy: handles in it still share (LRM 8.12)
		}
		return Const{Kind: ConstObject, obj: o}, true
	}
	cs := b.scopeOfClass(n.Class)
	cl, _ := cs.nodeClass()
	if cl == nil || len(cl.Params) > 0 {
		return b.notConst("8.7", n.src, "class %s cannot be built in a constant function", n.Class)
	}
	if cl.Virtual || cl.IsInterfaceClass {
		return b.notConst("8.21", n.src, "class %s is abstract and cannot be built", n.Class)
	}
	if n.Class.specialized() && !b.looksAt(n.Class) {
		return b.noValue() // made in another specialization of the class around it
	}
	o, ok := b.allocate(n.src, n.Class, cs)
	if !ok {
		return Const{}, false
	}
	if !b.construct(n.src, o, cs, n.Ctor, n.Args, n.Formals, 0) {
		return Const{}, false
	}
	return Const{Kind: ConstObject, obj: o}, true
}

// nodeClass returns the class declaration that opens s, if any.
func (s *Scope) nodeClass() (*ast.Class, bool) {
	if s == nil {
		return nil, false
	}
	cl, ok := s.Node.(*ast.Class)
	return cl, ok
}

// allocate makes an object of class cl, whose scope is cs, with every
// property at its default value.
func (b *binder) allocate(at ast.Expr, cl *Class, cs *Scope) (*object, bool) {
	env := b.environment()
	env.objects++
	env.effect()
	if env.objects > maxConstDense {
		b.errorf(diag.CodeConstantLimit, "", at.Pos(), "constant evaluation made more than %d objects", maxConstDense)
		env.limit = true
		return nil, false
	}
	o := &object{class: cl, scope: cs, fields: map[*Symbol]Const{}}
	for s, depth := cs, 0; s != nil && depth <= maxDepth; s, depth = b.m.superScope(s), depth+1 {
		if cl, ok := s.nodeClass(); !ok || len(cl.Params) > 0 {
			return nil, b.fail("13.4.3", at, "class %s cannot be built in a constant function", o.class)
		}
		for _, sym := range s.order {
			if !isProperty(sym) || isStaticProperty(sym) {
				continue
			}
			t := b.typeOfSymbol(sym)
			if stopped(t) {
				_, ok := b.noValue()
				return nil, ok
			}
			v, ok := defaultValue(t)
			if !ok {
				return nil, b.fail("13.4.3", at, "property %q has type %s, which a constant function cannot hold", sym.Name, t)
			}
			o.fields[sym] = v
		}
	}
	return o, true
}

// construct runs the constructor of the class whose scope is cs on o: ctor
// with args, or, if the class has none, its base class's then its property
// initialisers (LRM 8.7, 8.17).
func (b *binder) construct(at ast.Expr, o *object, cs *Scope, ctor *Symbol, args []BoundExpr, formals []int, depth int) bool {
	if depth > maxDepth {
		return b.fail("8.13", at, "class %s inherits from itself", o.class)
	}
	if ctor != nil {
		call := &BCall{exprInfo: exprInfo{Void, at}, Name: "new", Sym: ctor, Args: args, Formals: formals}
		_, ok := b.runFunction(call, ctor, o)
		return ok
	}
	if len(args) > 0 {
		return b.fail("8.7", at, "class %s has no constructor taking arguments", cs.Name)
	}
	return b.implicitSuperNew(at, o, cs, depth) && b.initFields(o, cs)
}

func (b *binder) fail(clause string, at ast.Expr, format string, args ...any) bool {
	b.notConst(clause, at, format, args...)
	return false
}

// implicitSuperNew builds the base class part of o when the class whose scope
// is cs does not call super.new itself: with the arguments of its extends
// clause, if any (LRM 8.17).
func (b *binder) implicitSuperNew(at ast.Expr, o *object, cs *Scope, depth int) bool {
	base := b.m.superScope(cs)
	if base == nil {
		return true
	}
	ctor, ok := base.syms["new"]
	if !ok || ctor.Kind != SymFunction {
		ctor = nil
	}
	var args []BoundExpr
	var formals []int
	if cl, ok := cs.nodeClass(); ok && len(cl.ExtendsArgExprs) > 0 && ctor != nil {
		b.withScope(cs, func() { args, formals = b.bindActuals(cl.ExtendsArgExprs, ctor, nil) })
	}
	return b.construct(at, o, base, ctor, args, formals, depth+1)
}

// superNew runs "super.new(args)" at the start of a constructor.
func (b *binder) superNew(n *BCall) (Const, bool) {
	env := b.environment()
	cur := env.cur
	if cur == nil || cur.this == nil || cur.fn == nil || cur.fn.Name != "new" {
		return b.notConst("8.15", n.src, "super.new can only be called in a constructor")
	}
	base := b.m.superScope(cur.sym.Scope)
	if base == nil {
		return b.notConst("8.15", n.src, "the class has no base class to call super.new on")
	}
	ctor, ok := base.syms["new"]
	if !ok || ctor.Kind != SymFunction {
		ctor = nil
	}
	if ctor != n.Sym {
		ctor = nil // the binder found another class's constructor
	}
	if !b.construct(n.src, cur.this, base, ctor, n.Args, n.Formals, 0) {
		return Const{}, false
	}
	return intConst(svint.FromBool(false)), true
}

// initFields runs the property initialisers of the class whose scope is cs
// (not its base classes') on o, in declaration order (LRM 8.7).
func (b *binder) initFields(o *object, cs *Scope) bool {
	cl, ok := cs.nodeClass()
	if !ok {
		return true
	}
	it := b.scratch(o)
	defer it.done()
	for _, d := range cl.Body {
		v, ok := d.(*ast.Variable)
		if !ok || v.IsStatic || v.InitialExpr == nil {
			continue
		}
		sym, ok := cs.Own(v.Name)
		if !ok {
			continue
		}
		c, ok := it.evalIn(cs, v.InitialExpr, b.typeOfSymbol(sym))
		if !ok {
			return false
		}
		o.fields[sym] = c
	}
	return true
}

// scratch makes an interpreter frame for evaluating initialisers, with this
// as o (nil for a static one), and makes it the current one until done.
func (b *binder) scratch(o *object) *interp {
	env := b.environment()
	it := &interp{b: b, vars: map[*Symbol]Const{}, this: o, caller: env.cur, env: env}
	savedVars, savedCur := env.Vars, env.cur
	env.Vars, env.cur = it.vars, it
	it.restore = func() { env.Vars, env.cur = savedVars, savedCur }
	return it
}

func (it *interp) done() { it.restore() }

// nonlocalVariable records a forbidden reference even when a class default
// would otherwise suppress the failed evaluation (LRM 13.4.3).
func (b *binder) nonlocalVariable(at ast.Expr, sym *Symbol) (Const, bool) {
	b.nonlocalRead = at
	if !isStaticProperty(sym) {
		return b.notConst("13.4.3", at, "variable %q is not local to the constant function", sym.Name)
	}
	return b.notConst("13.4.3", at, "static property %q is not local to the constant function", sym.Name)
}

// staticValue gives the value of static property sym, set up on first use
// (LRM 8.9).
func (b *binder) staticValue(at ast.Expr, sym *Symbol) (Const, bool) {
	env := b.environment()
	// Outside a constant function a static property is a variable, even
	// when a localparam reads it indirectly (LRM 11.2.1).
	if env.cur == nil {
		return b.notConst("11.2.1", at, "%q is not a constant", sym.Name)
	}
	if b.noStaticReads {
		return b.nonlocalVariable(at, sym)
	}
	if v, ok := env.statics[sym]; ok {
		return v, true
	}
	t := b.typeOfSymbol(sym)
	if stopped(t) {
		return b.noValue()
	}
	v, ok := defaultValue(t)
	if !ok {
		return b.notConst("8.9", at, "property %q has type %s, which a constant function cannot hold", sym.Name, t)
	}
	if env.statics == nil {
		env.statics = map[*Symbol]Const{}
	}
	env.statics[sym] = v
	if d, ok := sym.Decl.(*ast.Variable); ok && d.InitialExpr != nil {
		it := b.scratch(nil)
		defer it.done()
		c, ok := it.evalIn(sym.Scope, d.InitialExpr, t)
		if !ok {
			return Const{}, false
		}
		env.statics[sym] = c
		v = c
	}
	return v, true
}

// noObject reports whether b evaluates outside any method called on an object.
func (b *binder) noObject() bool {
	env := b.environment()
	return env.cur == nil || env.cur.this == nil
}

// propertyValue reads property sym of the object the current method runs on.
func (b *binder) propertyValue(at ast.Expr, sym *Symbol) (Const, bool) {
	if isStaticProperty(sym) {
		return b.staticValue(at, sym)
	}
	env := b.environment()
	if env.cur == nil || env.cur.this == nil {
		return b.notConst("8.5", at, "property %q needs an object", sym.Name)
	}
	v, ok := env.cur.this.fields[sym]
	if !ok {
		return b.notConst("8.5", at, "the object has no property %q", sym.Name)
	}
	return v, true
}

// fieldValue reads property n.Field of the object x.
func (b *binder) fieldValue(n *BMember, x Const) (Const, bool) {
	if x.Kind == ConstNull {
		return b.notConst("8.4", n.src, "property %q is read through a null handle", n.Field)
	}
	if n.Sym == nil || !isProperty(n.Sym) {
		return b.notConst("8.5", n.src, "%q is not a property", n.Field)
	}
	v, ok := x.obj.fields[n.Sym]
	if !ok {
		return b.notConst("8.5", n.src, "the object has no property %q", n.Field)
	}
	return v, true
}

// isVirtual reports whether method sym is virtual: declared so in its class
// or in a base class (LRM 8.20).
func (b *binder) isVirtual(sym *Symbol) bool {
	for s, depth := sym.Scope, 0; s != nil && depth <= maxDepth; s, depth = b.m.superScope(s), depth+1 {
		if m, ok := s.syms[key(sym.Name)]; ok {
			switch d := m.Decl.(type) {
			case *ast.Function:
				if d.Virtual {
					return true
				}
			case *ast.Task:
				if d.Virtual {
					return true
				}
			}
		}
	}
	return false
}

// dispatch returns the method a call of sym runs on o: o's own class's
// override if sym is virtual (LRM 8.20).
func (b *binder) dispatch(o *object, sym *Symbol) *Symbol {
	if !b.isVirtual(sym) {
		return sym
	}
	for s, depth := o.scope, 0; s != nil && depth <= maxDepth; s, depth = b.m.superScope(s), depth+1 {
		if m, ok := s.syms[key(sym.Name)]; ok && m.Kind == sym.Kind {
			return m
		}
	}
	return sym
}

// propertyLvalue is property sym of o, or the static property sym, as an
// assignment target.
func (it *interp) propertyLvalue(at ast.Expr, sym *Symbol, o *object) (*lval, bool) {
	t := it.b.typeOfSymbol(sym)
	if isStaticProperty(sym) {
		if _, ok := it.b.staticValue(at, sym); !ok {
			return nil, false
		}
		return &lval{sym: sym, static: true, leafT: t}, true
	}
	if o == nil {
		return nil, it.fail("8.5", at, "property %q needs an object", sym.Name)
	}
	if _, ok := o.fields[sym]; !ok {
		return nil, it.fail("8.5", at, "the object has no property %q", sym.Name)
	}
	return &lval{sym: sym, obj: o, leafT: t}, true
}

// memberLvalue is "h.p" as an assignment target, with h of class cl.
func (it *interp) memberLvalue(sc *Scope, e *ast.MemberSelect, cl *Class) (*lval, bool) {
	sym := it.b.classMember(cl, e.Member)
	if sym == nil || !isProperty(sym) {
		return nil, it.fail("8.5", e, "class %s has no property %q", cl, e.Member)
	}
	if isStaticProperty(sym) {
		return it.propertyLvalue(e, sym, nil)
	}
	v, ok := it.evalIn(sc, e.X, nil)
	if !ok {
		return nil, false
	}
	if v.Kind != ConstObject {
		return nil, it.fail("8.4", e, "property %q is written through a null handle", e.Member)
	}
	return it.propertyLvalue(e, sym, v.obj)
}
