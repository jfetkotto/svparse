package sema

import (
	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/internal/ident"
)

// A type named through parameterized classes, "A #(1)::B #(type U)::t", is the
// typedef t of the specialization of B made inside the specialization of A
// (IEEE 1800-2023 8.25, 8.18). A class is one Type per declaration here (see
// Class), so the specialization is carried by an Env that gives each class's
// parameters the values written in the chain, and the typedef is resolved
// under it, as an instance's environment does for its module's parameters.

// overriddenTypedef resolves the typedef sym named by t under the overrides
// the scope of t carries. It reports false when t has none, or when one of
// them does not work out (what is wrong with it is reported where it is
// written), in which case the typedef is left at its defaults.
func (b *binder) overriddenTypedef(t *ast.Type, sym *Symbol) (Type, bool) {
	if len(t.QualifierOverrides) == 0 && len(t.ScopeOverrides) == 0 {
		return nil, false
	}
	if sym.Scope == nil || sym.Scope.Kind != ScopeClass {
		return nil, false
	}
	segs := splitQual(t.PackageQualifier)
	var given *ast.ParamOverride
	if len(t.QualifierOverrides) > 0 {
		given = &t.QualifierOverrides[0]
	} else {
		for _, ov := range t.ScopeOverrides {
			if len(ov) > 0 {
				given = &ov[0]
				break
			}
		}
	}
	if given == nil {
		return nil, false
	}
	chain, starts := b.chain()
	if starts {
		defer func() { b.answered(chain, sym, t.Position) }()
	}
	if !chain.enter() {
		return unfollowed, true
	}
	defer chain.leave()
	env := chain.newEnv()
	if p := chain.probe; p != nil {
		ref := probeRef{sym: sym, site: specSite{at: given}, from: p.sites[b.env]}
		if typ, ok := p.answers[ref]; ok {
			return typ, true
		}
		if !p.follow(ref, false) {
			// The typedef, or a parameter of its class, is defined in terms
			// of itself, which LRM 6.18 forbids.
			return unfollowed, true
		}
		defer p.done()
		p.sites[env] = ref.site
	}
	env.MaxSteps = b.environment().MaxSteps
	for i := range segs {
		var ov []ast.ParamOverride
		switch {
		case i == t.QualifierSegment:
			ov = t.QualifierOverrides
		case i < len(t.ScopeOverrides):
			ov = t.ScopeOverrides[i]
		}
		if len(ov) == 0 {
			continue
		}
		var cs *Symbol
		if i == 0 {
			cs = b.scope.Lookup(segs[0]).Symbol
		} else {
			cs = b.scope.LookupQualified(segs[:i+1]).Symbol
		}
		if cs == nil || cs.Kind != SymClass || cs.Child == nil {
			return nil, false
		}
		if !b.classEnv(env, cs.Child, ov) {
			if chain.ended() {
				return unfollowed, true
			}
			return nil, false
		}
	}
	if chain.probe != nil {
		chain.probe.made()
	} else if starts && b.m.gaveUp(chain, sym, false, env.Params, env.Types) {
		return unfollowed, true
	} else if t, ok := chain.follow(b, sym, false, env.Params, env.Types); !ok {
		return t, true
	}
	nb := &binder{m: b.m, scope: b.scope, env: env, tc: env.types(), quiet: b.quiet, building: b.building}
	typ := nb.typedefType(sym)
	ds := nb.diags()
	if chain.probe != nil {
		chain.probe.remember(typ, b.env, env)
	} else {
		if len(ds) == 0 {
			chain.done(typ)
		} else {
			chain.done(nil)
		}
	}
	if starts {
		b.m.giveUp(chain, sym, false, env.Params, env.Types)
	}
	if chain.failed(starts) {
		return unfollowed, true // what else failed did for want of this
	}
	b.set.AddAll(ds)
	return typ, true
}

// classEnv adds to env the parameter values ov gives the class declared in
// scope cs. It reports false if a name or value does not work out.
func (b *binder) classEnv(env *Env, cs *Scope, ov []ast.ParamOverride) bool {
	cl, ok := cs.Node.(*ast.Class)
	if !ok {
		return false
	}
	env.chain.probe.gives(env, cs)
	for j, po := range ov {
		name := po.Name
		if name == "" {
			if j >= len(cl.Params) {
				return false
			}
			name = cl.Params[j].Name
		}
		var decl *ast.Parameter
		for k := range cl.Params {
			if ident.Same(cl.Params[k].Name, name) {
				decl = &cl.Params[k]
			}
		}
		psym := cs.syms[key(name)]
		if decl == nil || psym == nil || po.ValueExpr == nil {
			return false
		}
		env.chain.probe.step(env)
		if decl.Type.Name == "type" {
			typ := b.typeFromName(po.ValueExpr)
			if IsInvalid(typ) {
				return false
			}
			if env.Types == nil {
				env.Types = map[*Symbol]Type{}
			}
			env.Types[psym] = typ
			continue
		}
		// Evaluated as the specialization's own value is (classValueOverride):
		// in the context of the parameter's type, or giving an untyped one its
		// type (LRM 6.20.2).
		inside := onChain(&binder{m: b.m, scope: cs, quiet: true, building: b.building}, env.chain)
		c, vt, ok, _ := b.classValueOverride(inside, psym, decl, po.ValueExpr, env)
		if !ok {
			return false
		}
		if env.Params == nil {
			env.Params = map[*Symbol]Const{}
		}
		env.Params[psym] = c
		env.chain.given(c)
		if vt != nil {
			if env.Types == nil {
				env.Types = map[*Symbol]Type{}
			}
			env.Types[psym] = vt
		}
	}
	// A type parameter the list leaves out has its default (LRM 8.25.1).
	nb := &binder{m: b.m, scope: cs, env: env, tc: env.types(), quiet: b.quiet, building: b.building}
	for k := range cl.Params {
		d := &cl.Params[k]
		psym := cs.syms[key(d.Name)]
		if d.Type.Name != "type" || d.DefaultExpr == nil || psym == nil {
			continue
		}
		if _, set := env.Types[psym]; set {
			continue
		}
		env.chain.probe.step(env)
		done, ok := b.followParam(psym, env)
		if !ok {
			continue // specializationRules reports it
		}
		typ := nb.typeFromName(d.DefaultExpr)
		done()
		if !IsInvalid(typ) {
			if env.Types == nil {
				env.Types = map[*Symbol]Type{}
			}
			env.Types[psym] = typ
		}
	}
	b.set.AddAll(nb.diags())
	return true
}
