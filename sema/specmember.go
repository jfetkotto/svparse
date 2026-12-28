package sema

import (
	"slices"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
)

// A member of a class with parameters has the type and value that the
// specialization it is reached through gives it (LRM 8.25), whichever way it
// is reached: "C #(4)::P", a handle, a typedef of the specialization, or by
// inheritance, in which case the class that declares it is the one the extends
// clause makes with the values of the class that inherits it ("class D3
// #(type P = real) extends C #(P); // T is P"). This file finds that
// specialization.
//
// A class can also be looked at as it is declared, with no values: by the name
// check, or by an editor that shows it. A member of another class whose
// specialization rests on a parameter then has no value, as any that is worked
// out from the defaults may not be the one a use has.

// inClass runs f, which finds the type of sym, a member the class t declares or
// inherits, or its value if value is set, with the values that t gives it. at
// is where it is named.
func (b *binder) inClass(t *Class, sym *Symbol, value bool, at ast.Position, f func() specResult) specResult {
	if b.probing() != nil {
		return b.inSpecialization(t, sym, value, at, f) // by the text alone
	}
	f = b.unasked(f)
	if b.m.dependsOn(sym, value).fixed() {
		return f()
	}
	if sym.Kind == SymClass {
		// Which specialization a nested class is, "C #(1)::D #(2)", is not a
		// question about C #(1) and D alone, so it is not one to remember.
		if env := b.memberEnv(t, sym, 0); env != nil {
			defer b.useEnv(env)()
			return f()
		}
		if b.tc == nil {
			return f()
		}
		b.notSure()
		return specResult{typ: Invalid}
	}
	run := f
	if cs, ds := b.scopeOfClass(t), declaringClass(sym); cs != nil && ds != cs && b.m.inherits(cs, ds) {
		run = func() specResult {
			base := b.baseOf(cs)
			if c := b.onChain(); c != nil && c.ended() {
				return specResult{typ: unfollowed} // the base may be only what stands for it
			}
			return b.inClass(base, sym, value, at, f)
		}
		if !t.specialized() {
			return run()
		}
	}
	if b.looksAt(t) {
		return run() // the environment is that of t
	}
	if t.specialized() {
		return b.inSpecialization(t, sym, value, at, run)
	}
	if !b.m.openIn(sym, value) || !value && b.tc == nil {
		return f()
	}
	if c := b.onChain(); c != nil && c.failed(true) {
		return specResult{typ: unfollowed}
	}
	// Which specialization t is is not known here.
	b.notSure()
	if value {
		b.noValue()
	}
	return specResult{typ: Invalid}
}

// ask runs f, which finds what the name written at at, that stands for sym, is:
// first the class it is reached through and then the member of that. The two
// are one question (see specChain), which answered reports on.
func (b *binder) ask(sym *Symbol, at ast.Position, f func() Type) Type {
	if b.env != nil && b.env.chain != nil || b.asked != nil {
		return f()
	}
	c, _ := b.chain()
	b.asked = c
	defer b.question(c, sym, at)()
	t := f()
	b.asked = nil
	if c.failed(true) {
		return unfollowed
	}
	return t
}

// question gathers what is found on c, a chain that starts here, and reports
// it, and what c met, when what it returns is called.
func (b *binder) question(c *specChain, sym *Symbol, at ast.Position) func() {
	outer := b.set
	b.set = diag.Set{}
	return func() {
		ds := b.diags()
		b.set = outer
		for _, d := range ds {
			// What has no value on the way to a type given up has none
			// for want of it.
			if d.Code != diag.CodeNotConstant || !c.failed(true) {
				b.set.Add(d)
			}
		}
		b.answered(c, sym, at)
	}
}

// unasked is f, run as no part of the question being answered: with no
// environment of a specialization, it asks its own.
func (b *binder) unasked(f func() specResult) func() specResult {
	if b.asked == nil {
		return f
	}
	return func() specResult {
		asked, outer := b.asked, b.outer
		b.asked, b.outer = nil, b.around()
		defer func() { b.asked, b.outer = asked, outer }()
		return f()
	}
}

// reached is the type f finds for sym, which the type reference t names.
func (b *binder) reached(t *ast.Type, sym *Symbol, f func() Type) Type {
	if sym.Scope == nil || sym.Scope.Kind != ScopeClass || b.probing() != nil {
		return f()
	}
	return b.ask(sym, t.Position, func() Type {
		if in := b.classOver(t, sym); in != nil {
			return b.typeIn(in, sym, t.Position, f)
		}
		return b.unasked(func() specResult { return specResult{typ: f()} })().typ
	})
}

// declaringClass is the scope of the class that declares sym, a member of it
// or a formal argument of a method of it.
func declaringClass(sym *Symbol) *Scope {
	if sym.Scope != nil && sym.Scope.Kind == ScopeSubroutine {
		return sym.Scope.Parent
	}
	return sym.Scope
}

// looksAt reports whether what t gives its members is what b's environment has
// already: t is a class around b.scope (see currentClass), or has no parameters
// of its own and those around it have these values.
func (b *binder) looksAt(t *Class) bool {
	if !t.specialized() || len(t.lacks) > 0 {
		return false
	}
	if b.env != nil && b.env.classes != nil && b.env.classes.current[t.scope] == t {
		return true
	}
	if cl, ok := t.scope.nodeClass(); !ok || len(cl.Params) > 0 {
		return false
	}
	// In the design element that declares the class, the environment has the
	// values if it is not that of a specialization. A handle can be reached from
	// anywhere else, by a hierarchical name or through an interface (LRM 23.6,
	// 25.9), where the parameters of that element have no value or another one.
	here := func(p *Symbol) bool {
		return p.Scope.Kind != ScopeClass && (b.env == nil || b.env.chain == nil && !b.env.gives(p)) && b.env.sees(p.Scope)
	}
	for p, v := range t.params {
		if !here(p) {
			if w, ok := b.env.valueOf(p); !ok || !v.Identical(w) {
				return false
			}
		}
	}
	for p, u := range t.types {
		if !here(p) {
			if b.env == nil || b.env.Types[p] == nil || !Identical(u, b.env.Types[p]) {
				return false
			}
		}
	}
	return true
}

// sees reports whether s is in no design element, or in the one that env is known
// to be of an instance of.
func (env *Env) sees(s *Scope) bool {
	e, d := s.element(), env.instanceOf()
	return e == nil || d != nil && (d == e.Def || d == e.nestedDef)
}

// valueOf is the value env gives the parameter or genvar sym.
func (env *Env) valueOf(sym *Symbol) (Const, bool) {
	if env == nil {
		return Const{}, false
	}
	if v, ok := env.Params[sym]; ok {
		return v, true
	}
	return env.Genvars.Lookup(sym)
}

// callClass is the class to run the method sym in that is reached through in,
// or nil if b's environment is the one to run it in.
func (b *binder) callClass(in *Class, sym *Symbol) *Class {
	if in == nil || sym.Scope == b.scopeOfClass(in) && (b.looksAt(in) || !in.specialized() && !b.m.openIn(sym, true)) {
		return nil
	}
	return in
}

// memberEnv is the environment in which the class t evaluates the member sym
// that it declares or inherits, nil if it is not known. It is kept, so that a
// loop that calls a method makes it once.
func (b *binder) memberEnv(t *Class, sym *Symbol, depth int) *Env {
	env := b.environment()
	if t.specialized() && !b.looksAt(t) {
		e, ok := env.ofClasses().members[t]
		if own := env.chain == nil; ok && own && e.chain.idle() {
			// Of an earlier question, which this one does not go on with.
			ok, e.chain.specBudget = !e.chain.failed(true), specBudget{}
			e.chain.within(b.around())
		}
		if !ok {
			chain, _ := b.chain()
			e = chain.newEnv()
			e.Params, e.Types, e.Unset, e.MaxSteps = t.params, t.types, t.lacks, env.MaxSteps
			if b.asked == nil {
				env.classes.members[t] = e
			}
		}
		env = e
	}
	cs := b.scopeOfClass(t)
	switch {
	case cs == sym.Scope:
		if !t.specialized() && b.m.openIn(sym, true) {
			return nil
		}
		return env
	case cs == nil || depth > maxDepth || !b.m.inherits(cs, sym.Scope):
		return nil
	}
	defer b.useEnv(env)()
	base := (*Class)(nil)
	csym := classSymbol(cs)
	if csym == nil || env.chain == nil || !t.specialized() {
		base = b.baseOf(cs)
	} else if r, open := env.chain.follow(b, csym, false, t.params, t.types); !open {
		if base, _ = r.typ.(*Class); base == nil {
			return nil
		}
	} else {
		base = b.baseOf(cs)
		env.chain.done(specResult{typ: base})
	}
	return b.memberEnv(base, sym, depth+1)
}

// useEnv makes env the environment of b until what it returns is called.
func (b *binder) useEnv(env *Env) func() {
	e, tc, outer := b.env, b.tc, b.outer
	if env == e {
		return func() {}
	}
	b.outer = b.around()
	b.env, b.tc = env, env.types()
	return func() { b.env, b.tc, b.outer = e, tc, outer }
}

// takeCount gives env, in which a call made in from is run, what from has used
// of the bounds on one evaluation, and back.
func (env *Env) takeCount(from *Env) {
	env.steps, env.depth, env.objects, env.limit = from.steps, from.depth, from.objects, from.limit
	if from.text != nil {
		t := env.textRun()
		t.made, t.filling = from.text.made, slices.Clip(from.text.filling)
	}
}

// openIn reports whether sym depends on a parameter of a class that a
// specialization gives a value.
func (m *Model) openIn(sym *Symbol, value bool) bool {
	for _, p := range m.dependsOn(sym, value).params {
		if p.Scope.Kind == ScopeClass {
			return true
		}
	}
	return false
}

// typeIn is the type f finds for sym as a member of the class t; see inClass.
func (b *binder) typeIn(t *Class, sym *Symbol, at ast.Position, f func() Type) Type {
	find := func() Type {
		return b.inClass(t, sym, false, at, func() specResult { return specResult{typ: f()} }).typ
	}
	// With all its values, t alone decides what a member is, other than a class
	// that is given values of its own. A body names the same few many times.
	if t.memo == nil || b.env != nil && b.env.chain != nil || b.asked != nil || sym.Kind == SymClass || b.m.dependsOn(sym, false).fixed() {
		return find()
	}
	if typ, ok := t.memo.Load(sym); ok {
		return typ.(Type)
	}
	said := b.set.Len()
	typ := find()
	if !unknownType(typ) && unfinished(typ) == nil && b.set.Len() == said {
		t.memo.Store(sym, typ)
	}
	return typ
}

// classSymbol is the symbol of the class whose scope is cs, or nil.
func classSymbol(cs *Scope) *Symbol {
	cl, ok := cs.nodeClass()
	if !ok || cs.Parent == nil {
		return nil
	}
	if sym, ok := cs.Parent.Own(cl.Name); ok && sym.Child == cs {
		return sym
	}
	return nil
}

// baseOf is the class that the extends clause of the class with scope cs names,
// with the values it has where b has those of the class itself. It is the base
// as declared if they are not known, and cs has a base.
func (b *binder) baseOf(cs *Scope) *Class {
	sup := b.m.superScope(cs)
	ssym := classSymbol(sup)
	if ssym == nil {
		return &Class{Name: sup.Name}
	}
	declared, _ := b.classType(ssym).(*Class)
	decl, _ := cs.nodeClass()
	if decl == nil || len(decl.ExtendsTypes) == 0 {
		return declared
	}
	ext := &decl.ExtendsTypes[0]
	tc := b.cache()
	if t, ok := cached(b, tc, byNode, ast.Node(ext)); ok {
		return t.(*Class)
	}
	defer b.claim(tc)()
	if t, ok := cached(b, tc, byNode, ast.Node(ext)); ok {
		return t.(*Class)
	}
	busy := tc.working()
	if busy[ext] {
		return declared
	}
	busy[ext] = true
	defer delete(busy, ext)
	sub := &binder{m: b.m, scope: cs, env: b.env, tc: b.tc, quiet: true, building: b.building, asked: b.asked, outer: b.around()}
	base := declared
	if t, ok := Resolve(sub.resolveType(ext)).(*Class); ok && b.scopeOfClass(t) == sup {
		base = t // the name means the same as it does to the lookup of members
	}
	b.takeCircular(sub)
	if c := sub.onChain(); c == nil || !c.failed(true) {
		keep(b, tc, byNode, ast.Node(ext), Type(base))
	}
	return base
}

// takeCircular adds the parameters that sub, whose other findings are dropped,
// found to need themselves: nothing has their value for a use to say so of.
func (b *binder) takeCircular(sub *binder) {
	for _, d := range sub.diags() {
		if d.Code == diag.CodeCircularParameter {
			b.set.Add(d)
		}
	}
}

// currentClass is the class with scope cs, which is around b.scope, as b looks
// at it: the specialization whose values the environment has, or the class as
// declared if it has none.
func (b *binder) currentClass(cs *Scope) *Class {
	sym := classSymbol(cs)
	if sym == nil {
		return &Class{Name: cs.Name}
	}
	if b.env != nil && b.env.classes != nil {
		if t, ok := b.env.classes.current[cs]; ok {
			return t
		}
	}
	declared, _ := b.classType(sym).(*Class)
	decl, _ := cs.nodeClass()
	params, types := map[*Symbol]Const{}, map[*Symbol]Type{}
	for i := range decl.Params {
		p, ok := cs.Own(decl.Params[i].Name)
		if !ok || !b.env.gives(p) {
			if ok && ParamIsLocal(p) {
				continue
			}
			return declared
		}
		if v, ok := b.env.Params[p]; ok {
			params[p] = v
		}
		if t, ok := b.env.Types[p]; ok {
			types[p] = t
		}
	}
	t := b.specialization(declared, sym, params, types)
	if b.env != nil {
		b.env.ofClasses().current[cs] = t
	}
	return t
}

// gives reports whether env has a value or type for the parameter or genvar
// sym.
func (env *Env) gives(sym *Symbol) bool {
	if env == nil {
		return false
	}
	if _, ok := env.Params[sym]; ok {
		return true
	}
	if _, ok := env.Types[sym]; ok {
		return true
	}
	_, ok := env.Genvars.Lookup(sym)
	return ok
}

// specialization is the class cl, declared by sym, with the values params and
// types of its own parameters and those that b's environment gives the
// parameters around it. It is cl itself if there are none, or if one has no value
// where a class is only looked at as it is declared.
func (b *binder) specialization(cl *Class, sym *Symbol, params map[*Symbol]Const, types map[*Symbol]Type) *Class {
	lacks := b.surroundings(sym, params, types)
	if len(params)+len(types)+len(lacks) == 0 || len(lacks) > 0 && b.tc == nil {
		return cl
	}
	sp := *cl
	sp.Generic, sp.scope, sp.params, sp.types, sp.lacks = cl, sym.Child, params, types, lacks
	sp.remember()
	return &sp
}

// surroundings adds to params and types what the class sym takes from the
// scopes around it (see Model.around), as b's environment has it. It returns
// those that have no value there: nothing that needs one of them has one.
func (b *binder) surroundings(sym *Symbol, params map[*Symbol]Const, types map[*Symbol]Type) (lacks map[*Symbol]bool) {
	names := b.m.around(sym)
	if len(names) == 0 || b.probing() != nil {
		return nil
	}
	in := &binder{m: b.m, scope: b.scope, env: b.env, tc: b.tc, quiet: true, building: b.building, outer: b.around()}
	defer in.evaluation()()
	for _, p := range names {
		if !in.surrounding(p, params, types) {
			if lacks == nil {
				lacks = map[*Symbol]bool{}
			}
			lacks[p] = true
			b.notSure()
		}
	}
	return lacks
}

func (b *binder) surrounding(p *Symbol, params map[*Symbol]Const, types map[*Symbol]Type) bool {
	if p.Scope.Kind == ScopeClass && !b.env.gives(p) {
		return false // its default is only what some specializations have
	}
	switch p.Kind {
	case SymGenvar:
		v, ok := b.env.genvar(p)
		if !ok {
			v, ok = b.env.Params[p]
		}
		if ok {
			params[p] = v
		}
		return ok
	case SymTypeParam:
		t := b.typeParamType(p)
		if unknownType(t) || isTypeParam(Resolve(t)) || unfinished(t) != nil {
			return false
		}
		types[p] = t
		return true
	}
	v, ok := b.paramValue(p)
	if !ok || v.Invalid() || hasObject(v) {
		return false
	}
	if d, isParam := p.Decl.(*ast.Parameter); isParam && untyped(d) {
		t := b.typeOfSymbol(p)
		if unknownType(t) {
			return false
		}
		types[p] = t
	}
	params[p] = v
	return true
}

// untyped reports whether the value parameter p takes its type from its value
// (LRM 6.20.2).
func untyped(p *ast.Parameter) bool { return p.Type.Name == "" && len(p.Type.PackedDims) == 0 }

// ungiven reports whether the values ovs, written where b is, name a parameter
// of a class that b's environment gives none: b then looks at the class around
// them as it is declared.
func (b *binder) ungiven(ovs []ast.ParamOverride) bool {
	if len(ovs) == 0 || !inGenericClass(b.scope) {
		return false
	}
	return b.lacksAround() && b.lacksAny(b.m.exprDependsOn(b.scope, ovs).params)
}

// lacksAround reports whether b's environment lacks a parameter of a class
// around b.scope. It is asked first because what a value names is found by
// following every declaration it leads to.
func (b *binder) lacksAround() bool {
	for s := b.scope; s != nil; s = s.Parent {
		if s.Kind != ScopeClass {
			continue
		}
		for _, sym := range s.order {
			if (sym.Kind == SymParameter || sym.Kind == SymTypeParam) && !b.env.gives(sym) && !ParamIsLocal(sym) {
				return true
			}
		}
	}
	return false
}

func (b *binder) lacksAny(params []*Symbol) bool {
	for _, p := range params {
		if p.Scope.Kind == ScopeClass && !b.env.gives(p) {
			return true
		}
	}
	return false
}

// heirOf is the class around b.scope through which the member sym, found by its
// bare name, is inherited, or nil if it is not or means the same for every
// value.
func (b *binder) heirOf(sym *Symbol) *Class {
	if sym.Scope == nil || sym.Scope.Kind != ScopeClass || b.probing() != nil {
		return nil
	}
	cs := b.m.heir(b.scope, sym)
	if cs == nil || b.m.dependsOn(sym, true).fixed() {
		return nil
	}
	return b.currentClass(cs)
}

// scopeClass is the class that qualifies a name written "a::b::name" at at,
// segs being the names before the last, with the values over gives each: nil if
// it is a package, "$unit" or not known. A nil list is a name with no "#(...)",
// which inside its own class is the class being looked at (LRM 8.25.1), also
// with a package or "$unit" in front.
func (b *binder) scopeClass(segs []string, over func(i int) []ast.ParamOverride, at ast.Position) *Class {
	var cur *Class
	for i := range segs {
		sym := lookupPath(b.scope, segs[:i+1], at)
		if i == 0 && b.m.classOf(sym, 0) == nil && b.m.packageScope(segs[0]) {
			continue
		}
		if sym == nil {
			return nil
		}
		var t Type
		if cur == nil {
			t = b.classNamed(sym, over(i), true, at, b)
		} else {
			args := &binder{m: b.m, scope: b.scope, env: b.env, tc: b.tc, quiet: true, building: b.building, outer: b.around()}
			t = b.typeIn(cur, sym, at, func() Type { return b.classNamed(sym, over(i), false, at, args) })
		}
		cl, ok := Resolve(t).(*Class)
		if !ok {
			return nil
		}
		cur = cl
	}
	return cur
}

// classNamed is the type that the class, typedef or type parameter sym names
// as a scope, with the values ovs, written where args is.
func (b *binder) classNamed(sym *Symbol, ovs []ast.ParamOverride, bare bool, at ast.Position, args *binder) Type {
	switch sym.Kind {
	case SymClass:
		decl, ok := sym.Decl.(*ast.Class)
		if ok && ovs == nil && len(decl.Params) > 0 {
			for s := b.scope; bare && s != nil; s = s.Parent {
				if s == sym.Child || s.Kind == ScopeClass && sym.Child != nil && b.m.inherits(s, sym.Child) {
					return b.currentClass(s)
				}
			}
			return b.classType(sym) // which one is not said (LRM 8.25.1)
		}
		return b.specializeWith(sym, b.classType(sym), ovs, at, args)
	case SymTypedef, SymTypeParam:
		return b.namedType(sym, at)
	}
	return Invalid
}

// namedType is the type of the typedef or type parameter sym, found by its bare
// name at at.
func (b *binder) namedType(sym *Symbol, at ast.Position) Type {
	f := func() Type { return b.memberType(sym) }
	if t := b.heirOf(sym); t != nil {
		return b.typeIn(t, sym, at, f)
	}
	return f()
}

// typeScope is scopeClass for the qualifier of the type t.
func (b *binder) typeScope(t *ast.Type) *Class {
	return b.scopeClass(splitQual(t.PackageQualifier), func(i int) []ast.ParamOverride { return qualifierOverrides(t, i) }, t.Position)
}

// qualifierOverrides is the "#(...)" of name i of the qualifier of t: nil if it
// has none, and not nil for "#()".
func qualifierOverrides(t *ast.Type, i int) []ast.ParamOverride {
	switch {
	case i == t.QualifierSegment:
		return t.QualifierOverrides
	case i < len(t.ScopeOverrides):
		return t.ScopeOverrides[i]
	}
	return nil
}

// exprScope is scopeClass for the names before the last of "a::b::name", whose
// names are path.
func (b *binder) exprScope(e *ast.ScopedName, path []string) *Class {
	ovs := scopedOverrides(e)
	return b.scopeClass(path[:len(path)-1], func(i int) []ast.ParamOverride {
		if i < len(ovs) {
			return ovs[i]
		}
		return nil
	}, e.Pos())
}

// receiver is the class of the object x, a handle of class t: for "this" and
// "super", the one being looked at (LRM 8.11, 8.15).
func (b *binder) receiver(x BoundExpr, t *Class) *Class {
	if _, ok := x.(*BThis); ok && b.probing() == nil {
		if cs := enclosingClass(b.scope); cs != nil {
			return b.currentClass(cs)
		}
	}
	return t
}

// memberClass is the class that "a::b::name", whose names are path, reaches sym
// through, or nil if sym is no member of a class or means the same in all of
// them.
func (b *binder) memberClass(e *ast.ScopedName, path []string, sym *Symbol) *Class {
	if ds := declaringClass(sym); ds == nil || ds.Kind != ScopeClass || b.probing() != nil && sym.Kind != SymParameter {
		return nil
	}
	if b.m.dependsOn(sym, true).fixed() && scopedOverrides(e) == nil {
		return nil // a class given values has to be made, whatever is taken from it
	}
	return b.exprScope(e, path)
}

// nameIn is nameOf for a member sym of the class in, or any symbol if in is
// nil.
func (b *binder) nameIn(in *Class, e ast.Expr, sym *Symbol) BoundExpr {
	if in == nil {
		return b.nameOf(e, sym)
	}
	switch {
	case sym.Kind.IsType():
		return &BTypeRef{exprInfo{Invalid, e}, b.typeIn(in, sym, e.Pos(), func() Type { return b.memberType(sym) })}
	case sym.Kind != SymFunction && !isValueKind(sym.Kind):
		return b.nameOf(e, sym)
	}
	typ := b.typeIn(in, sym, e.Pos(), func() Type { return b.nameOf(e, sym).Type() })
	if sym.Kind == SymFunction {
		return &BCall{exprInfo: exprInfo{typ, e}, Name: sym.Name, Sym: sym, Spec: b.callClass(in, sym)}
	}
	if isProperty(sym) && (b.looksAt(in) || !in.specialized()) {
		in = nil // it is the one in hand
	}
	return &BName{exprInfo: exprInfo{typ, e}, Sym: sym, Spec: in}
}

// returnTypeIn is the type the function sym returns when it is reached through
// the class in, which may be nil (see memberClass).
func (b *binder) returnTypeIn(in *Class, sym *Symbol, at ast.Position) Type {
	if in == nil {
		return b.returnType(sym)
	}
	return b.typeIn(in, sym, at, func() Type { return b.returnType(sym) })
}

// classOver is the class that the type reference t reaches sym through, a
// typedef, class or type parameter, or nil as for memberClass.
func (b *binder) classOver(t *ast.Type, sym *Symbol) *Class {
	if sym.Scope == nil || sym.Scope.Kind != ScopeClass || b.probing() != nil {
		return nil
	}
	if t.PackageQualifier == "" {
		return b.heirOf(sym)
	}
	if b.m.dependsOn(sym, true).fixed() && t.QualifierOverrides == nil && t.ScopeOverrides == nil {
		return nil // as for memberClass
	}
	return b.typeScope(t)
}
