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
// interface type t: those it was written with, and the defaults for the rest
// (LRM 25.9).
//
// In a specialization of a class the environment made here stays on the chain
// of the question: an interface and a class can each name the other with ever
// new values, "virtual bus #(W+1)" and "C #(W)::A", which nothing else ends.
func (b *binder) inVirtualInterface(t Type, f func()) {
	var chain *specChain
	if b.env != nil && b.probing() == nil {
		chain = b.env.chain
	}
	vi, ok := Resolve(t).(*VirtualInterface)
	if !ok || vi.partial || len(vi.params)+len(vi.types) == 0 && chain == nil {
		f()
		return
	}
	ie := &Env{Params: vi.params, Types: vi.types}
	if chain != nil {
		ie.chain = chain
		if def, ok := b.m.comp.Lookup(vi.Interface); ok {
			ie.ofClasses().defaults = b.m.defs[def]
		}
	}
	if b.env != nil {
		ie.MaxSteps = b.env.MaxSteps
	}
	defer b.useEnv(ie)()
	f()
}
