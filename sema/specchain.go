package sema

import (
	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
)

// A member of a specialization ("C #(1)::A") is resolved in an environment
// of its own, with caches of its own, since its type differs from one
// specialization to the next (LRM 8.25). The marks that find a cycle (see
// typeCache.working and Env.active) are kept in those caches, so a member
// whose declaration leads back to itself through a specialization meets no
// mark of its own: each round starts with fresh ones, without end. A
// specChain is what the environments made on the way from one question share
// instead: which references into specializations are being followed.
//
// What a reference needs is settled by the source text, not by the values:
// everything is bound, both arms of a conditional included, and a parameter's
// default is needed only where the "#(...)" leaves the parameter out. So
// meeting the same text again, in the same setting, while it is being followed
// never ends, even if the values differ every time ("typedef C#(i+1)::A A;"),
// and nothing else goes on without end, since a file has only so many
// references. That is why there is no limit on the depth here.

// specChain is the references being followed, outermost first. It belongs to
// the one goroutine that asked, as the environments that share it do, and is
// dropped with them, so nothing in it is published.
type specChain struct {
	open []specStep
	// first is where open starts: most chains are no longer.
	first [1]specStep
	*specLoops
	// probe is set by the name check: every type is then worked out anew,
	// and none taken from the model's cache, so that the answer does not
	// depend on what was asked before.
	probe bool
}

// specLoops is what only a long chain or one with a cycle has. Every
// specialization is made on a chain, so a chain is kept small.
type specLoops struct {
	// index finds the steps of open once there are many of them.
	index map[specRef]int
	// closed holds the members met on a cycle. They have no type or value
	// for the rest of the chain, which keeps a type with several ways round
	// a cycle ("struct { C#(2*i)::S x; C#(2*i+1)::S y; } S") from being
	// followed along every one of them.
	closed map[*Symbol]bool
	// looped holds those of closed whose own declaration is part of the
	// cycle, and not only the parameters of the class they are in. It is
	// what the name check reports (see specializationRules).
	looped map[*Symbol]bool
}

// specRef is one reference into a specialization, or one parameter of it whose
// type or default is needed to make it.
type specRef struct {
	sym  *Symbol  // the member, parameter or class it names
	site specSite // the values it gives
	from specSite // the values given where it is written
	// spec and value are set for a member of a specialization already made,
	// a *Class with a value for every parameter: which values, and whether
	// the member's value is asked for rather than its type. A value may
	// depend on the parameters through a constant function that takes one
	// branch or another, so here the parameters tell a cycle.
	spec  string
	value bool
}

// specSite says which parameters an environment gives values, as a place in
// the source: the "#(...)" written, by its first value, or a class all of
// whose parameters have one. step counts those given so far while the
// environment is being made. The zero specSite gives none.
type specSite struct {
	at    *ast.ParamOverride
	class *Class
	step  int
}

// specPlace is where on a chain an environment was made, and which parameters
// it gives values.
type specPlace struct {
	chain *specChain
	site  specSite
}

// newSpecEnv is an empty environment made on the chain c. Nearly every Env is
// made on none, so an Env holds only a pointer, and the two are made together.
func newSpecEnv(c *specChain, site specSite) *Env {
	e := &struct {
		env   Env
		place specPlace
	}{place: specPlace{chain: c, site: site}}
	e.env.spec = &e.place
	return &e.env
}

type specStep struct {
	ref specRef
	// made is set once the parameters are worked out and what is being
	// followed is the member's own declaration.
	made bool
}

// indexSteps is how many steps are looked through before index is made.
const indexSteps = 16

// follow adds r to the chain. It reports false, with r not added, if r is
// being followed already or its member is known to be on a cycle; a caller
// told true calls done when it has the answer.
func (c *specChain) follow(r specRef) bool {
	if c.specLoops != nil && c.closed[r.sym] {
		return false
	}
	if i := c.find(r); i >= 0 {
		if c.specLoops == nil {
			c.specLoops = &specLoops{}
		}
		if c.closed == nil {
			c.closed, c.looped = map[*Symbol]bool{}, map[*Symbol]bool{}
		}
		for _, on := range c.open[i:] {
			c.closed[on.ref.sym] = true
			if on.made {
				c.looped[on.ref.sym] = true
			}
		}
		return false
	}
	c.open = append(c.open, specStep{ref: r})
	switch n := len(c.open); {
	case c.indexed():
		c.index[r] = n - 1
	case n > indexSteps:
		if c.specLoops == nil {
			c.specLoops = &specLoops{}
		}
		c.index = make(map[specRef]int, 2*n)
		for i, s := range c.open {
			c.index[s.ref] = i
		}
	}
	return true
}

func (c *specChain) indexed() bool { return c.specLoops != nil && c.index != nil }

// find is where r is in open, or -1.
func (c *specChain) find(r specRef) int {
	if c.indexed() {
		if i, ok := c.index[r]; ok {
			return i
		}
		return -1
	}
	for i := range c.open {
		if c.open[i].ref == r {
			return i
		}
	}
	return -1
}

// made says that the parameters of the innermost reference are worked out.
func (c *specChain) made() { c.open[len(c.open)-1].made = true }

func (c *specChain) done() {
	n := len(c.open) - 1
	if c.indexed() {
		delete(c.index, c.open[n].ref)
	}
	c.open = c.open[:n]
}

// chain is the chain b is on, or a new one if it is on none. An environment
// made on the way to an answer is given it.
func (b *binder) chain() *specChain {
	if b.env != nil && b.env.spec != nil {
		return b.env.spec.chain
	}
	return newSpecChain()
}

func newSpecChain() *specChain {
	c := &specChain{}
	c.open = c.first[:0]
	return c
}

// site is which parameters b's environment gives values.
func (b *binder) site() specSite {
	if b.env == nil || b.env.spec == nil {
		return specSite{}
	}
	return b.env.spec.site
}

// onChain puts nb, a binder with no environment, on the chain c, if anything
// is being followed there: it would otherwise start one of its own.
func onChain(nb *binder, c *specChain) *binder {
	if c != nil && len(c.open) > 0 {
		nb.env = newSpecEnv(c, specSite{})
		if c.probe {
			nb.tc = nb.env.types()
		}
	}
	return nb
}

// probing reports whether b works for the name check's probe (see
// specChain.probe).
func (b *binder) probing() bool { return b.env != nil && b.env.spec != nil && b.env.spec.chain.probe }

// specializationRules reports the typedef or class parameter sym, declared at
// at in a class, if it is defined in terms of itself through a specialization
// in a way the declarations of the typedefs alone do not show
// (selfReferenceRules): through a parameter the specialization leaves at its
// default, as in "class C #(int i, int W = $bits(C#(i+1)::A)); typedef logic
// [W:0] A;", or the type of a variable or function. A type is declared before
// it is referred to (LRM 6.18), so one that needs itself is none. Whether a
// default is needed depends on what each reference gives a value, so once the
// declarations show that there may be a cycle, the type is worked out to see.
func (c *nameChecker) specializationRules(sym *Symbol, at ast.Position) {
	if sym.Scope == nil || sym.Scope.Kind != ScopeClass || !c.mayLoop(sym) {
		return
	}
	chain := newSpecChain()
	chain.probe = true
	env := newSpecEnv(chain, specSite{})
	b := &binder{m: c.m, scope: sym.Scope, env: env, tc: env.types(), quiet: true}
	what := "type " + sym.Name
	if p, ok := sym.Decl.(*ast.Parameter); ok {
		what = "parameter " + sym.Name
		chain.follow(specRef{sym: sym})
		chain.made()
		if p.Type.Name == "type" {
			b.typeFromName(p.DefaultExpr)
		} else {
			b.varType(&p.Type, p.UnpackedDims)
		}
	} else {
		b.typedefType(sym)
	}
	if chain.specLoops != nil && chain.looped[sym] {
		c.set.Add(diag.Diagnostic{Code: diag.CodeInvalidType, Clause: "6.18", Severity: diag.Error, Range: at,
			Message: what + " is defined in terms of itself"})
	}
}

// classParamLoops is specializationRules for the parameter p of the class of
// scope s, whose type, or default as a type parameter, a specialization needs:
// "class C #(int i, type T = C#(i+1)::A);".
func (c *nameChecker) classParamLoops(s *Scope, p *ast.Parameter) {
	if s == nil || s.Kind != ScopeClass || c.suppress > 0 || p.Type.Name == "type" && p.DefaultExpr == nil {
		return
	}
	if sym, ok := s.Own(p.Name); ok && sym.Decl == ast.Decl(p) {
		c.specializationRules(sym, p.Pos())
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
	for _, ref := range references(sym.Scope, sym.Decl) {
		r = c.mayLoop(ref) || r
	}
	c.loops[sym] = r
	return r
}
