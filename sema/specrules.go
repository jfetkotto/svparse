package sema

import (
	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
)

// What the name check reports of typedefs of a class that need themselves
// through a specialization (see specChain): only what the declarations show,
// for every value the parameters may be given.

// specializationRules reports the typedef sym, declared at at in a class, if it
// is defined in terms of itself through a specialization in a way the
// declarations of the typedefs alone do not show (selfReferenceRules): through
// a parameter the specialization leaves at its default, or the type of a
// variable or function. A type is declared before it is referred to (LRM
// 6.18), so one whose own declaration names it is none. That does not settle two
// classes, one of them declared forward: a typedef may refer to a type of it
// (LRM 6.18, 8.23), a "?:" evaluates only the operand it needs (LRM 11.3.5), and
// the LRM says nothing of a specialization that so ends a recursion. Such a
// cycle is reported by decision, as the conservative reading. Nothing is said of
// a parameter whose default needs itself, "class C #(int i, int W =
// $bits(C#(i+1)::A));": every use may give W a value. Whether a default is needed depends on what each
// reference gives a value, so once the declarations show that there may be a
// cycle, the binder is asked to follow them (binder.probing). It decides, so
// what is reported is what it would run into itself.
func (c *nameChecker) specializationRules(sym *Symbol, at ast.Position) {
	if sym.Scope == nil || sym.Scope.Kind != ScopeClass || !c.mayLoop(sym) {
		return
	}
	if c.m.loopsItself(sym, false) {
		c.set.Add(diag.Diagnostic{Code: diag.CodeInvalidType, Clause: "6.18", Severity: diag.Error, Range: at,
			Message: "type " + sym.Name + " is defined in terms of itself"})
	}
}

// probeParam works out the type of the class parameter sym, declared as p, or
// its default if it is a type parameter, and the types that the default
// of a value parameter names.
func (b *binder) probeParam(sym *Symbol, p *ast.Parameter) {
	if !b.env.chain.probe.follow(probeRef{sym: sym}, true) {
		return
	}
	defer b.env.chain.probe.done()
	if p.Type.Name != "type" {
		b.varType(&p.Type, p.UnpackedDims)
		if p.DefaultExpr != nil && !ParamIsLocal(sym) {
			b.bindSelf(p.DefaultExpr)
		}
	} else if p.DefaultExpr != nil {
		b.typeFromName(p.DefaultExpr)
	}
}

// mayLoop reports whether the declaration of sym leads to a cycle through
// types, parameters, variables or functions, whatever the parameters are
// given. Each declaration is looked at once.
func (c *nameChecker) mayLoop(sym *Symbol) bool {
	if r, ok := c.loops[sym]; ok {
		return r
	}
	if c.loops == nil {
		c.loops = map[*Symbol]bool{}
	}
	c.loops[sym] = true // what it says to a walk that comes back to it
	r := false
	for _, ref := range c.m.references(sym.Scope, sym.Decl) {
		r = c.mayLoop(ref) || r
	}
	c.loops[sym] = r
	return r
}
