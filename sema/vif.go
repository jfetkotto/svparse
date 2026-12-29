package sema

import (
	"slices"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/internal/ident"
)

// virtualInterface is the type "virtual name #(...)" (LRM 25.9), with the
// values its parameter overrides give, worked out where the type is written.
// An override that cannot be worked out drops them all: the interface's
// members then have the types of its defaults, which says nothing sure.
func (b *binder) virtualInterface(name string, t *ast.Type) *VirtualInterface {
	vi := &VirtualInterface{Interface: name, Modport: t.Modport, written: t.Virtual}
	if len(t.ParamOverrides) == 0 {
		return vi
	}
	// Until all are worked out, it is partial; vi is not published before.
	vi.partial = true
	def, ok := b.m.comp.Lookup(name)
	if !ok || def.Kind != DefInterface {
		return vi
	}
	is, ok := b.m.defs[def]
	cont, isCont := def.Decl.(*ast.Container)
	if !ok || !isCont {
		return vi
	}
	sub := &binder{m: b.m, scope: b.scope, env: b.env, tc: b.tc, quiet: true, building: b.building, outer: b.around()}
	defer sub.evaluation()()
	formal := b.m.headerOf(is, cont).Params
	params := map[*Symbol]Const{}
	types := map[*Symbol]Type{}
	for i, po := range t.ParamOverrides {
		pname := po.Name
		if pname == "" {
			if i >= len(formal) {
				return vi
			}
			pname = formal[i].Name
		}
		var decl *ast.Parameter
		for j := range formal {
			if ident.Same(formal[j].Name, pname) {
				decl = &formal[j]
			}
		}
		sym := is.syms[key(pname)]
		if decl == nil || sym == nil || po.ValueExpr == nil {
			return vi
		}
		if decl.Type.Name == "type" {
			v := sub.typeFromName(po.ValueExpr)
			if unknownType(v) {
				return vi
			}
			types[sym] = v
			continue
		}
		be := sub.bindSelf(po.ValueExpr)
		if be == nil || IsInvalid(be.Type()) {
			return vi
		}
		v, ok := sub.evalText(be)
		if !ok || len(sub.diags()) != 0 {
			return vi
		}
		params[sym] = v
	}
	vi.params, vi.types, vi.partial = params, types, false
	return vi
}

// inVirtualInterface runs f, which finds the type of sym, a member of the
// interface that the virtual interface type t names, named at at: with the
// parameter values t was written with, and the defaults for the rest (LRM 25.9).
// Like a member of a specialization of a class it is a step on the chain of the
// question: an interface can name itself, or a class that names it, with ever
// new values, "virtual bus #(W+1)", which nothing else ends.
func (b *binder) inVirtualInterface(t Type, sym *Symbol, at ast.Position, f func() Type) Type {
	vi, ok := Resolve(t).(*VirtualInterface)
	if !ok || vi.partial {
		return f()
	}
	def, ok := b.m.comp.Lookup(vi.Interface)
	if !ok || len(vi.params)+len(vi.types) == 0 && b.around() == nil && !(vi.written && hasTypeParam(def)) {
		return f()
	}
	of := given{params: vi.params, types: vi.types, iface: b.m.defs[def], port: !vi.written}
	return b.withGiven(of, sym, false, at, func() specResult { return specResult{typ: f()} }).typ
}

// hasTypeParam reports whether def has a type parameter.
func hasTypeParam(def *Definition) bool {
	c, ok := def.Decl.(*ast.Container)
	return ok && slices.ContainsFunc(c.Params, func(p ast.Parameter) bool { return p.Type.Name == "type" })
}
