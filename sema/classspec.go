package sema

import (
	"fmt"
	"maps"
	"slices"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
	"github.com/jfetkotto/svparse/v2/internal/ident"
)

// specializeWith makes the specialization of the class sym, declared as base,
// that a reference "Box #(8)" or "Box #(string, 4)" at at names, with the
// values ovs (LRM 8.25): a class of its own, with the values of every
// parameter, given or by default. Each specialization is one type, and two
// with different values are different types. The name alone, other than before
// "::", is the default specialization, inside the class too (LRM 8.25).
//
// The values are worked out by args, which has the environment of the
// reference. It is b itself, but for a class that is a member of another
// specialization: b then has the environment of that one, which gives sym the
// values around it. Where a value rests on a parameter of a class that is only
// looked at as it is declared, the declared class is returned, which stands
// for any specialization of it.
func (b *binder) specializeWith(sym *Symbol, base Type, ovs []ast.ParamOverride, at ast.Position, args *binder) Type {
	cl, ok := base.(*Class)
	decl, isDecl := sym.Decl.(*ast.Class)
	if !ok || !isDecl || sym.Child == nil || cl.Generic != nil {
		return base
	}
	if len(decl.Params) == 0 {
		return b.specialization(cl, sym, map[*Symbol]Const{}, map[*Symbol]Type{})
	}
	if b.probing() != nil {
		for s := b.scope; s != nil; s = s.Parent {
			if d, ok := s.nodeClass(); ok && len(d.Params) > 0 {
				b.notSure()
				return base // which values is not what the declarations say
			}
		}
	} else if args.ungiven(ovs) || len(ovs) == 0 && b.making(sym.Child) {
		b.notSure()
		return base
	}
	spec, ok, bad := b.specializeArgs(sym, cl, decl, ovs, at, args)
	switch {
	case len(bad) > 0:
		// A value that cannot be assigned to its parameter makes no
		// specialization (LRM 6.20.2); it is reported where it is written
		// (checkClassOverrides), and nothing else is said of the type.
		return Invalid
	case !ok:
		return base
	}
	return spec
}

// specializeArgs makes the specialization of the class cl, declared as decl by
// sym, that the values ovs give, written where args is (see specializeWith), by
// the reference at at.
// ok is false when a value cannot be worked out here. bad holds the values that
// definitely cannot be assigned to their parameter (LRM 6.20.2), the first of
// them: then there is no specialization.
func (b *binder) specializeArgs(sym *Symbol, cl *Class, decl *ast.Class, ovs []ast.ParamOverride, at ast.Position, args *binder) (spec *Class, ok bool, bad []diag.Diagnostic) {
	var formal []*ast.Parameter
	for i := range decl.Params {
		if !decl.Params[i].IsLocal {
			formal = append(formal, &decl.Params[i])
		}
	}
	given := map[string]ast.Expr{}
	for i, po := range ovs {
		name := po.Name
		if name == "" {
			if i >= len(formal) {
				return nil, false, nil
			}
			name = formal[i].Name
		}
		given[canonName(name)] = po.ValueExpr
	}
	here := &binder{m: b.m, scope: args.scope, env: args.env, tc: args.tc, quiet: true, building: b.building, outer: b.around()}
	defer here.evaluation()()
	chain, starts := b.chain()
	if starts {
		defer func() { b.answered(chain, sym, at) }()
	}
	if !chain.enter() {
		return nil, false, nil
	}
	defer chain.leave()
	site := specSite{class: cl}
	if p := chain.probe; p != nil {
		if len(ovs) > 0 {
			site.at = &ovs[0]
		}
		if !p.follow(probeRef{sym: sym, site: site, from: p.sites[b.env]}, false) {
			return nil, false, nil
		}
		defer p.done()
	}
	inside := onChain(&binder{m: b.m, scope: sym.Child, quiet: true, building: b.building, outer: b.around()}, chain)
	defer inside.evaluation()()
	params := map[*Symbol]Const{}
	types := map[*Symbol]Type{}
	lacks := b.surroundings(sym, params, types)
	if len(lacks) > 0 && b.tc == nil {
		return nil, false, nil
	}
	var spenv *Env // the values so far, for a type or default that names them
	so := func() *Env {
		if spenv == nil {
			spenv = chain.newEnv()
			if chain.probe != nil {
				chain.probe.sites[spenv] = site
			}
			spenv.Params, spenv.Types, spenv.Unset, spenv.MaxSteps = params, types, lacks, here.environment().MaxSteps
		}
		return spenv
	}
	// tell reports why a parameter has no value or type, which is said here, as
	// nothing is made for a use to say it of: what is wrong with the one that
	// is written, or a default that needs itself.
	tell := func(by *binder) {
		for _, d := range by.diags() {
			if (d.Code == diag.CodeCircularParameter || d.Severity == diag.Error && by == here) && chain.reports && !chain.unsure {
				b.set.Add(d)
			}
		}
	}
	for _, p := range formal {
		psym := sym.Child.syms[key(p.Name)]
		if psym == nil {
			return nil, false, nil
		}
		src, by := given[canonName(p.Name)], here
		byDefault := src == nil
		if byDefault {
			src, by = p.DefaultExpr, inside
			if src != nil && chain.probe == nil && len(b.m.defaultDependsOn(sym.Child, p).params) > 0 {
				// It has the values given to the parameters before it, and
				// those around the class (LRM 6.20.3, 8.25).
				by = &binder{m: b.m, scope: sym.Child, env: so(), tc: so().types(), quiet: true, building: b.building, outer: b.around()}
				defer by.evaluation()()
			}
		}
		if src == nil {
			return nil, false, nil
		}
		if p.Type.Name == "type" {
			var v Type
			if byDefault && chain.probe == nil {
				so()
				v = by.followParam(psym, &binder{m: b.m, env: spenv, building: b.building, outer: b.around()}, func() Type { return by.typeFromName(src) })
			} else {
				v = by.typeFromName(src)
			}
			if unknownType(v) || isTypeParam(Resolve(v)) || len(by.diags()) != 0 {
				tell(by)
				return nil, false, nil
			}
			types[psym] = v
			continue
		}
		chain.probe.step(so())
		// A default is taken as the same value written as an override would
		// be, so that C#() and C#(5) of "parameter P = 5" are one
		// specialization (LRM 8.25 b): the same value of the same type.
		if byDefault && chain.probe != nil {
			// The default is what the parameter's own declaration is asked for.
			if !chain.probe.follow(probeRef{sym: psym, from: site, value: true}, true) {
				return nil, false, nil
			}
		}
		first := byDefault && chain.atDefault()
		if first && b.m.gaveUp(chain, psym, true, params, types) {
			return nil, false, nil
		}
		follow := byDefault && by != inside
		if follow {
			// What its default leads to may need it again, with other values.
			if _, open := chain.follow(b, psym, true, maps.Clone(params), maps.Clone(types)); !open {
				return nil, false, nil
			}
		}
		v, vt, ok, bad := by.classValueOverride(inside, psym, p, src, spenv)
		if follow {
			chain.done(specResult{})
		}
		if first {
			b.m.giveUpDefault(chain, psym, true, params, types)
		}
		if byDefault && chain.probe != nil {
			chain.probe.done()
		}
		if len(bad) > 0 && by == here {
			// The rule broken is that an override be assignment compatible
			// with the parameter's type (LRM 6.20.2).
			d := bad[0]
			d.Clause = "6.20.2"
			d.Message = fmt.Sprintf("parameter %q of class %q: %s", p.Name, decl.Name, d.Message)
			return nil, false, []diag.Diagnostic{d}
		}
		if !ok || len(by.diags()) != 0 {
			tell(by)
			return nil, false, nil
		}
		if vt != nil {
			// The final value, of the type the parameter takes from it, so
			// that values of one type are compared alike (LRM 8.25 b).
			v = inside.conv(v, vt)
			types[psym] = vt
		}
		params[psym] = v
	}
	sp := *cl
	sp.Generic, sp.scope, sp.params, sp.types, sp.lacks = cl, sym.Child, params, types, lacks
	sp.remember()
	return &sp, true, nil
}

// making reports whether b works out a default of the class with scope cs, for
// a specialization of it that is being made. The class's own name there,
// "class S #(type T = S);", is left alone.
func (b *binder) making(cs *Scope) bool {
	if b.env == nil || b.env.chain == nil {
		return false
	}
	for s := b.scope; s != nil; s = s.Parent {
		if s != cs {
			continue
		}
		cl, _ := s.nodeClass()
		for i := range cl.Params {
			if p, ok := cs.Own(cl.Params[i].Name); ok && !ParamIsLocal(p) && !b.env.gives(p) {
				return true
			}
		}
	}
	return false
}

// classValueOverride evaluates e, written where b is, as the value given to
// the value parameter psym, declared as p in the class scope cs. A parameter
// with an explicit type is given its value as by an assignment to that type
// (LRM 6.20.2, 10.8): e is evaluated in the context of the type (LRM 11.6.1),
// so "'1" is all ones of it and "8'hFF + 8'h01" is 256 for an int, and then
// converted. One with no type, or only a signing, keeps the value, and takes
// a type from it, which is returned as vt (nil for a typed parameter): a
// vector of the value's size, signed as declared (LRM 6.20.2). inside is a
// quiet binder in the class's scope with no environment; env holds the
// values of the parameters before psym, for a type that names them.
func (b *binder) classValueOverride(inside *binder, psym *Symbol, p *ast.Parameter, e ast.Expr, env *Env) (c Const, vt Type, ok bool, bad []diag.Diagnostic) {
	cs := inside.scope
	if p.Type.Name != "" || len(p.Type.PackedDims) > 0 {
		var target Type
		if len(p.Type.PackedDims) == 0 && len(p.UnpackedDims) == 0 && p.Type.PackageQualifier == "" && p.Type.Inline == nil && !p.Type.Plain && ident.Keyword(p.Type.Name) {
			// A built-in type, which no other parameter can change: from
			// the model's cache. An enum or struct written here is not one.
			target = inside.typeOfSymbol(psym)
		} else {
			at := &binder{m: b.m, scope: cs, env: env, tc: env.types(), quiet: true, building: b.building, outer: b.around()}
			defer at.evaluation()()
			target = at.typeOfParam(psym)
			if len(at.diags()) != 0 {
				return Const{}, nil, false, nil
			}
		}
		if IsInvalid(target) || len(inside.diags()) != 0 {
			return Const{}, nil, false, nil
		}
		// What binding reports is kept apart, to find in it a value that
		// cannot be assigned to the parameter's type (LRM 6.20.2).
		ab := &binder{m: b.m, scope: b.scope, env: b.env, tc: b.tc, quiet: true, building: b.building, hierarchical: b.hierarchical, outer: b.around()}
		be := ab.bindAssign(target, e)
		ds := ab.diags()
		b.set.AddAll(ds)
		if bad = incompatibleOverride(ds, e); bad != nil && mentionsUntypedParam(b.scope, e) {
			bad = nil // its type is that of its final value, not known here
		}
		if be == nil || IsInvalid(be.Type()) || bad != nil {
			return Const{}, nil, false, bad
		}
		c, ok = b.evalText(be)
		if !ok || c.Invalid() {
			return Const{}, nil, false, nil
		}
		c = b.convAssign(c, target)
		if _, ok = b.keepText(e, c); !ok {
			return Const{}, nil, false, nil
		}
		return c, nil, true, nil
	}
	be := b.bindSelf(e)
	if be == nil || IsInvalid(be.Type()) {
		return Const{}, nil, false, nil
	}
	c, ok = b.evalText(be)
	if !ok || c.Invalid() {
		return Const{}, nil, false, nil
	}
	if _, ok = b.keepText(e, c); !ok {
		return Const{}, nil, false, nil
	}
	return c, signedAs(&p.Type, inside.overrideType(p, be.Type())), len(inside.diags()) == 0, nil
}

// typeOfParam is the declared type of the class parameter psym, for a
// specialization that b's environment gives the values worked out so far.
func (b *binder) typeOfParam(psym *Symbol) Type {
	if b.env.chain == nil {
		return b.typeOfSymbol(psym)
	}
	// If the question ends here, answered says so.
	return b.followParam(psym, b, func() Type { return b.typeOfSymbol(psym) })
}

// incompatibleOverride picks from ds, what binding the value e of a class
// parameter as an assignment to the parameter's type reported, the finding
// that e itself cannot be assigned to it, or needs a cast (LRM 6.22.3); nil
// if there is none.
func incompatibleOverride(ds []diag.Diagnostic, e ast.Expr) []diag.Diagnostic {
	at := e.Pos()
	for _, d := range ds {
		if (d.Code == diag.CodeIncompatibleTypes || d.Code == diag.CodeCastRequired) && d.Range == at {
			return []diag.Diagnostic{d}
		}
	}
	return nil
}

// mentionsUntypedParam reports whether e, looked up from s, names a parameter
// declared with no type: its type is that of its final value (LRM 6.20.2),
// which an override elsewhere may change, so what e can be assigned to is not
// known here.
func mentionsUntypedParam(s *Scope, e ast.Expr) bool {
	found := false
	ast.Inspect(e, func(n ast.Node) bool {
		var sym *Symbol
		switch x := n.(type) {
		case *ast.Ident:
			sym = s.Lookup(x.Name).Symbol
		case *ast.ScopedName:
			if path, ok := scopedPath(x); ok {
				sym = s.LookupQualifiedAt(path, x.Pos()).Symbol
			}
		}
		if sym != nil && sym.Kind == SymParameter {
			if p, ok := sym.Decl.(*ast.Parameter); ok && p.Type.Name == "" && len(p.Type.PackedDims) == 0 {
				found = true
			}
		}
		return !found
	})
	return found
}

// inSpecialization runs f with the parameter values of the specialization t,
// so that the members of the class are typed for them (LRM 8.25), to find the
// type of the member sym named at at or, if value is set, its value. f is not
// run if that has been found for the same question, or is what is being found: a
// parameter that so depends on itself is reported here. The type is unfollowed
// if it has to be given up.
func (b *binder) inSpecialization(t *Class, sym *Symbol, value bool, at ast.Position, f func() specResult) (r specResult) {
	if !t.specialized() {
		return f()
	}
	of := given{params: t.params, types: t.types, lacks: t.lacks}
	if b.probing() != nil {
		of.class = t.declared()
	}
	return b.withGiven(of, sym, value, at, f)
}

// given is what a specialization of a class, or a virtual interface type,
// gives the parameters its members see.
type given struct {
	params map[*Symbol]Const
	types  map[*Symbol]Type
	lacks  map[*Symbol]bool
	// class is the class as declared, for a probe of the name check, and iface
	// the scope of the interface.
	class *Class
	iface *Scope
	port  bool // iface is that of a port, whose types are not known here
}

// withGiven is inSpecialization for the values of.
func (b *binder) withGiven(of given, sym *Symbol, value bool, at ast.Position, f func() specResult) (r specResult) {
	none := specResult{typ: unfollowed}
	chain, starts := b.chain()
	if starts {
		defer b.question(chain, sym, at)()
	}
	if !chain.enter() {
		return none
	}
	defer chain.leave()
	if p := chain.probe; p != nil {
		// A value may depend on the parameters through a constant function
		// that takes one branch or another, and the types may differ, but
		// what is written of the class is the same.
		if !p.follow(probeRef{sym: sym, site: specSite{class: of.class, iface: of.iface}, value: value}, true) {
			return none
		}
		defer p.done()
	} else {
		if starts || chain.atDefault() {
			if b.m.gaveUp(chain, sym, value, of.params, of.types) {
				return none
			}
			defer b.m.giveUp(chain, sym, value, of.params, of.types)
		}
		var open bool
		if r, open = chain.follow(b, sym, value, of.params, of.types); !open {
			if r.typ == unfollowed && !chain.ended() && sym.Kind == SymParameter && chain.reports && !chain.unsure {
				b.dependsOnItself(sym)
			}
			return r
		}
		n := b.set.Len()
		defer func() {
			if b.set.Len() != n || r.typ != nil && IsInvalid(r.typ) {
				chain.done(specResult{}) // for the next one to say why
				return
			}
			chain.done(r)
		}()
	}
	ie := chain.newEnv()
	ie.Params, ie.Types, ie.Unset = of.params, of.types, of.lacks
	if of.iface != nil {
		ie.ofClasses().defaults, ie.classes.port = of.iface, of.port
	}
	if chain.probe != nil {
		chain.probe.sites[ie] = specSite{class: of.class, iface: of.iface}
	}
	if b.env != nil {
		ie.MaxSteps = b.env.MaxSteps
	}
	defer b.useEnv(ie)()
	if chain.probe == nil {
		// How deep the reference is in an expression says nothing of what the
		// member is made of, and the chain has bounds of its own.
		depth, refusing := b.depth, b.refusing
		b.depth = 0
		if !value {
			b.refusing = nil // a type is no operand
		}
		defer func() { b.depth, b.refusing = depth, refusing }()
	}
	if r = f(); chain.failed(starts) {
		return none
	}
	return r
}

// instancePath is the instance of a design element that a hierarchical name
// reaches, written from the element that the name is in: "g.u" for "g.u.x", and
// for "u.x" in the generate block g. A generate loop around the name gives no
// index, as it is one for each iteration.
type instancePath struct {
	names []string
	// upward is set where the first name is not one that is declared around it
	// (LRM 23.8): it starts further up, at a place that is not known. With no
	// names it is an instance that is not known.
	upward bool
	in     *Scope // the element it is an instance of
}

// instanceOf is the instance that the hierarchical name path, written in s,
// reaches sym in, or nil if that is the one s is in: the blocks, clocking blocks
// and subroutines in it are no instances, nor is it another one by its own name.
func instanceOf(s *Scope, path []string, sym *Symbol) *instancePath {
	n := len(path) - 1
	for at := sym.Scope; at != sym.Scope.element(); at = at.Parent {
		n--
	}
	if n <= 0 {
		return nil
	}
	path = path[:n]
	if path[0] == "$root" {
		return &instancePath{names: path[1:], upward: true}
	}
	at := s
	first := s.Lookup(ident.Name(path[0])).Symbol
	if first == nil || first.Kind == SymModule || first.Kind == SymInterface || first.Kind == SymProgram {
		for at != nil && !at.elementNamed(path[0]) {
			at = at.Parent
		}
		if at != nil {
			if path = path[1:]; len(path) == 0 {
				return nil
			}
		} else if first == nil {
			return &instancePath{names: path, upward: true}
		}
	}
	if at == nil || at == s && first != nil {
		at = first.Scope
	}
	var around []string
	for ; at != nil && at.Kind == ScopeGenerate; at = at.Parent {
		around = append(around, at.Name)
	}
	slices.Reverse(around)
	return &instancePath{names: append(around, path...)}
}

// elementNamed reports whether s is the scope of a design element called name.
func (s *Scope) elementNamed(name string) bool {
	return s.Def != nil && ident.Same(s.Def.Name, name) || s.nestedDef != nil && ident.Same(s.nestedDef.Name, name)
}

// sameInstance reports whether a and b may be one instance. In doubt they are, so
// that no error is made of two names of it.
func sameInstance(a, b *instancePath) bool {
	switch {
	case a == b:
		return true
	case a == nil:
		return b.upward
	case b == nil:
		return a.upward
	case !a.upward && !b.upward && len(a.names) != len(b.names):
		return false
	}
	for i, j := len(a.names)-1, len(b.names)-1; i >= 0 && j >= 0; i, j = i-1, j-1 {
		x, y := a.names[i], b.names[j]
		if x != "" && y != "" && !ident.SamePath(x, y) && !ident.ElemOf(x, y) && !ident.ElemOf(y, x) {
			return false
		}
	}
	return true
}

// ownedType is t, the type of sym reached by the hierarchical name path or of a
// part of it, as the type of the instance reached: a struct, union or enum type
// declared inside the design element of sym is a type of each instance of it, so
// the same declaration reached through two instances is two types (LRM 6.22,
// 6.22.2).
func (b *binder) ownedType(t Type, sym *Symbol, path []string) Type {
	switch Resolve(t).(type) {
	case *Struct, *Union, *Enum, *UnpackedArray, *DynamicArray, *Queue, *AssocArray:
	default:
		return t
	}
	in := sym.Scope.element()
	if in == nil {
		return t
	}
	owner := instanceOf(b.scope, path, sym)
	if owner == nil {
		return t
	}
	owner.in = in
	return owned(t, owner)
}

// own is ownedType for the type of x, which rest selects from sym.
func (b *binder) own(x BoundExpr, sym *Symbol, path, rest []string) {
	switch x := x.(type) {
	case *BName:
		x.typ = b.ownedType(x.typ, sym, path[:len(path)-len(rest)])
	case *BMember:
		x.typ = b.ownedType(x.typ, sym, path[:len(path)-len(rest)])
	}
}

// throughHandle is t, the type of sym or of a formal argument of it, as it is where
// sym is a member of an object. A class declared in a design element is of an
// instance of it, which a handle from outside does not tell (LRM 6.22).
func (b *binder) throughHandle(t Type, sym *Symbol) Type {
	if in := sym.Scope.element(); sym.Scope.Kind == ScopeClass && in != nil && !in.around(b.scope) {
		return owned(t, &instancePath{upward: true, in: in})
	}
	return t
}

// owned is t with the types declared in the element that owner is an instance of
// as those of owner. One declared around that element, which is a nested module
// (LRM 23.4), is of an instance further out, which owner does not tell.
func owned(t Type, owner *instancePath) Type {
	if owner == nil {
		return t
	}
	of := func(decl ast.Node, has *instancePath) *instancePath {
		if decl == nil || owner.in == nil || has != nil && len(has.names) > 0 {
			return has
		}
		if declaredIn(decl, owner.in) {
			return owner
		}
		if out := owner.in.Parent.element(); out != nil && declaredIn(decl, out) {
			return &instancePath{upward: true}
		}
		return has
	}
	switch s := Resolve(t).(type) {
	case *Struct:
		if o := of(s.decl, s.owner); o != s.owner {
			return &Struct{Name: s.Name, Packed: s.Packed, Signed: s.Signed, Members: s.Members, decl: s.decl, owner: o}
		}
	case *Union:
		if o := of(s.decl, s.owner); o != s.owner {
			return &Union{Name: s.Name, Packed: s.Packed, Signed: s.Signed, Tagged: s.Tagged, Members: s.Members, decl: s.decl, owner: o}
		}
	case *Enum:
		if o := of(s.decl, s.owner); o != s.owner {
			return &Enum{Name: s.Name, Base: s.Base, Members: s.Members, index: s.index, decl: s.decl, owner: o}
		}
	case *UnpackedArray:
		if e := owned(s.Elem, owner); e != s.Elem {
			return &UnpackedArray{Elem: e, Range: s.Range}
		}
	case *DynamicArray:
		if e := owned(s.Elem, owner); e != s.Elem {
			return &DynamicArray{Elem: e}
		}
	case *Queue:
		if e := owned(s.Elem, owner); e != s.Elem {
			return &Queue{Elem: e, Bound: s.Bound}
		}
	case *AssocArray:
		if e := owned(s.Elem, owner); e != s.Elem {
			return &AssocArray{Elem: e, Index: s.Index}
		}
	}
	return t
}

// declaredIn reports whether n is written in the design element with scope in.
func declaredIn(n ast.Node, in *Scope) bool {
	ct, ok := in.Node.(*ast.Container)
	if !ok {
		return false
	}
	at, from := n.Pos(), ct.Pos()
	return at.File == from.File && (at.Line > from.Line || at.Line == from.Line && at.Character >= from.Character) &&
		(at.Line < ct.EndLine || at.Line == ct.EndLine && at.Character < ct.EndCharacter)
}
