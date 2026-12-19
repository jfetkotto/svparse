package sema

import (
	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/internal/ident"
)

// virtualInterface is the type "virtual name #(...)" (LRM 25.9), with the
// values its parameter overrides give, worked out where the type is written.
// An override that cannot be worked out drops them all: the interface's
// members then have the types of its defaults, which says nothing sure.
func (b *binder) virtualInterface(name string, t *ast.Type) *VirtualInterface {
	vi := &VirtualInterface{Interface: name, Modport: t.Modport}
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
	sub := &binder{m: b.m, scope: b.scope, env: b.env, tc: b.tc, quiet: true, building: b.building}
	defer sub.evaluation()()
	params := map[*Symbol]Const{}
	types := map[*Symbol]Type{}
	for i, po := range t.ParamOverrides {
		pname := po.Name
		if pname == "" {
			if i >= len(cont.Params) {
				return vi
			}
			pname = cont.Params[i].Name
		}
		var decl *ast.Parameter
		for j := range cont.Params {
			if ident.Same(cont.Params[j].Name, pname) {
				decl = &cont.Params[j]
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
		v, ok := sub.eval(be)
		if !ok || len(sub.diags()) != 0 {
			return vi
		}
		params[sym] = v
	}
	vi.params, vi.types, vi.partial = params, types, false
	return vi
}

// inVirtualInterface runs f with the parameter values of the virtual
// interface type t, if it has any.
func (b *binder) inVirtualInterface(t Type, f func()) {
	vi, ok := Resolve(t).(*VirtualInterface)
	if !ok || len(vi.params)+len(vi.types) == 0 {
		f()
		return
	}
	ie := &Env{Params: vi.params, Types: vi.types}
	if b.env != nil {
		ie.MaxSteps = b.env.MaxSteps
	}
	env, tc := b.env, b.tc
	b.env, b.tc = ie, ie.types()
	defer func() { b.env, b.tc = env, tc }()
	f()
}
