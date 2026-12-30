package elab

import (
	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/sema"
)

// bitsChildLookup makes the type of a direct child member available while
// the parent is still computing parameters (LRM 20.6.2, 23.6). Use the same
// override and parameter evaluation as an ordinary instance. This lookup is
// build-only: subsequent queries use the hierarchy of the finished design.
func (e *elaborator) bitsChildLookup(n *Node) func(*sema.Symbol, string) (*sema.Env, bool) {
	var children map[*sema.Symbol]*sema.Env
	return func(sym *sema.Symbol, member string) (*sema.Env, bool) {
		if e.built || e.standalone || sym.Scope != n.Scope || !plainInstance(sym) {
			return nil, false
		}
		inst := instantiationOf(n.Body(), sym.Decl)
		if inst == nil {
			return nil, false
		}
		if _, nested := e.model.NestedDefinition(n.Scope, inst.ModuleType); nested {
			return nil, false
		}
		def, ok := e.lookup(inst.ModuleType)
		if !ok || def.Kind != sema.DefModule {
			return nil, false
		}
		// Reuse is safe if the target's definition is self-contained
		// and there are no directed overrides to take into account.
		if len(n.defparams) != 0 || !e.downward(n.Scope, []string{sym.Name, member}) {
			e.hierHits++
			if e.fr != nil {
				e.fr.hier = true
			}
		}
		if env, found := children[sym]; found {
			return env, true
		}
		if e.looking >= maxLookAhead || e.cancelled() {
			return nil, true
		}
		// A member's type can itself ask about a child after that
		// child's parameters have been evaluated. The parameter
		// look-ahead counter does not cover that descent.
		for at, depth := n, 1; at != nil; at, depth = at.Parent, depth+1 {
			if depth >= e.opts.MaxDepth {
				return nil, true
			}
		}
		scope, ok := e.model.DefinitionScope(def)
		if !ok {
			return nil, true
		}
		if children == nil {
			children = map[*sema.Symbol]*sema.Env{}
		}
		children[sym] = nil // a request for the same child can depend on itself
		child := &Node{Kind: KindInstance, Name: sym.Name, Parent: n, Def: def, Scope: scope, Decl: sym.Decl, connScope: n.Scope}
		e.quietly(func() {
			overrides := e.overridesOf(n, n.Scope, def, scope, inst)
			// During parameter evaluation the usual body walk has not
			// collected local defparams yet. Include directed overrides
			// from ancestors as well as those in this module (LRM 23.10.1).
			source := &Node{Name: n.Name, Parent: n.Parent, Env: n.Env, defparams: n.defparams}
			if c, ok := n.Def.Decl.(*ast.Container); ok {
				source.defparams = append([]defparam(nil), source.defparams...)
				e.collectDefparams(source, n.Scope, c.Body)
			}
			applyDefparamOverrides(child, overrides, forwardedFor(source, sym.Name))
			in := e.paramInputs(child, scope, overrides)
			for param := range in.overridden {
				_, value := in.params[param]
				_, typ := in.typeOverrides[param]
				if !value && !typ {
					// A pending value can be refused without a diagnostic.
					// It still overrides the default.
					if in.failed == nil {
						in.failed = map[*sema.Symbol]bool{}
					}
					in.failed[param] = true
				}
			}
			e.finishParams(child, scope, in)
		})
		if e.recursive(child) {
			return nil, true
		}
		children[sym] = child.Env
		return child.Env, true
	}
}
