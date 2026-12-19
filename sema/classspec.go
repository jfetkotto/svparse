package sema

import (
	"sort"
	"strings"

	"github.com/jfetkotto/svparse/v2/ast"
)

// specialize makes the specialization of the class sym that the type
// reference t names, "Box #(8)" or "Box #(string, 4)" (LRM 8.25): a class of
// its own, with the values of every parameter, given or by default. Each
// specialization is one type, and two with different values are different
// types. Where a value cannot be worked out here, because it names a
// parameter of an enclosing class or a design element, or the reference is
// inside the class itself, the declared class is returned, which stands for
// any specialization of it.
func (b *binder) specialize(sym *Symbol, base Type, t *ast.Type) Type {
	cl, ok := base.(*Class)
	decl, isDecl := sym.Decl.(*ast.Class)
	if !ok || !isDecl || len(decl.Params) == 0 || sym.Child == nil || cl.Generic != nil {
		return base
	}
	for s := b.scope; s != nil; s = s.Parent {
		if s.Node == ast.Node(decl) {
			return base // inside the class, its own name is the specialization being written
		}
		if d, ok := s.Node.(*ast.Class); ok && len(d.Params) > 0 {
			return base // inside another parameterized class: its parameters may be the values
		}
	}
	var formal []*ast.Parameter
	for i := range decl.Params {
		if !decl.Params[i].IsLocal {
			formal = append(formal, &decl.Params[i])
		}
	}
	given := map[string]ast.Expr{}
	for i, po := range t.ParamOverrides {
		name := po.Name
		if name == "" {
			if i >= len(formal) {
				return base
			}
			name = formal[i].Name
		}
		given[canonName(name)] = po.ValueExpr
	}
	here := &binder{m: b.m, scope: b.scope, env: b.env, tc: b.tc, quiet: true, building: b.building}
	defer here.evaluation()()
	inside := &binder{m: b.m, scope: sym.Child, quiet: true, building: b.building}
	defer inside.evaluation()()
	params := map[*Symbol]Const{}
	types := map[*Symbol]Type{}
	var parts []string
	for _, p := range formal {
		psym := sym.Child.syms[key(p.Name)]
		if psym == nil {
			return base
		}
		src, at := given[canonName(p.Name)], here
		if src == nil {
			src, at = p.DefaultExpr, inside
		}
		if src == nil {
			return base
		}
		if p.Type.Name == "type" {
			v := at.typeFromName(src)
			if unknownType(v) || isTypeParam(Resolve(v)) || len(at.diags()) != 0 {
				return base
			}
			types[psym] = v
			parts = append(parts, p.Name+"="+v.String())
			continue
		}
		be := at.bindSelf(src)
		if be == nil || IsInvalid(be.Type()) {
			return base
		}
		v, ok := at.eval(be)
		if !ok || v.Invalid() || len(at.diags()) != 0 {
			return base
		}
		params[psym] = v
		parts = append(parts, p.Name+"="+v.String())
	}
	sort.Strings(parts)
	spec := *cl
	spec.Generic, spec.key, spec.params, spec.types = cl, strings.Join(parts, ","), params, types
	return &spec
}

// inSpecialization runs f with the parameter values of the specialization t,
// so that the members of the class are typed for them (LRM 8.25).
func (b *binder) inSpecialization(t *Class, f func()) {
	if len(t.params)+len(t.types) == 0 {
		f()
		return
	}
	ie := &Env{Params: t.params, Types: t.types}
	if b.env != nil {
		ie.MaxSteps = b.env.MaxSteps
	}
	env, tc := b.env, b.tc
	b.env, b.tc = ie, ie.types()
	defer func() { b.env, b.tc = env, tc }()
	f()
}

// ownedType is t, the type of sym reached through the instance path owner, as
// the type of that instance: a struct, union or enum type declared inside the
// design element of sym is a type of each instance of it, so the same
// declaration reached through two instances is two types (LRM 6.22.1, 6.22.2).
func (b *binder) ownedType(t Type, sym *Symbol, owner string) Type {
	def := definitionScope(sym.Scope)
	if def == nil || def.Node == nil {
		return t
	}
	declaredIn := func(n ast.Node) bool {
		ct, ok := def.Node.(*ast.Container)
		if n == nil || !ok {
			return false
		}
		at, from := n.Pos(), ct.Pos()
		return at.File == from.File && (at.Line > from.Line || at.Line == from.Line && at.Character >= from.Character) &&
			(at.Line < ct.EndLine || at.Line == ct.EndLine && at.Character < ct.EndCharacter)
	}
	switch s := Resolve(t).(type) {
	case *Struct:
		if declaredIn(s.decl) {
			return &Struct{Name: s.Name, Packed: s.Packed, Signed: s.Signed, Members: s.Members, decl: s.decl, owner: owner}
		}
	case *Union:
		if declaredIn(s.decl) {
			return &Union{Name: s.Name, Packed: s.Packed, Signed: s.Signed, Tagged: s.Tagged, Members: s.Members, decl: s.decl, owner: owner}
		}
	case *Enum:
		if declaredIn(s.decl) {
			return &Enum{Name: s.Name, Base: s.Base, Members: s.Members, decl: s.decl, owner: owner}
		}
	}
	return t
}
