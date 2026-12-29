package elab

import (
	"slices"
	"strings"

	"github.com/jfetkotto/svparse/v2/ast"

	"github.com/jfetkotto/svparse/v2/diag"
	"github.com/jfetkotto/svparse/v2/sema"
)

// Reusing the instances of an earlier elaboration (Options.Previous).
//
// An editor elaborates again after each change, and a change is usually to one
// module. Most of the design below the tops is what it was: an instance whose
// definition (and every definition below it) is the same object (see
// sema.NewCompilationFrom), whose parameters and connections are the same and
// that sits where it sat has the same body, so its nodes are taken over as they
// are, instead of being built or copied again. That is what makes the work of an
// edit follow the edit, not the design.
//
// Only the nodes above a change are built again, and what hangs from them is
// matched by name with what hung from the node before: a match is taken over
// when
//   - it is an instance of the same definition given the same parameter values
//     (the inputs share.go compares), connected to the same interface instances
//     if it has interface ports, and inheriting the same genvars;
//   - every definition its build looked up, by name (an instance of a module
//     that was not defined counts), is the same definition with the scope it had,
//     which holds for all of them unless a file that declared one changed;
//   - its ancestors are instances of the same definitions with the same
//     parameters, so that recursion and the depth limit are as they were, and
//     it fits in what is left of the instance limit;
//   - it was built without meeting recursion, a limit or a defparam from above,
//     and no bind directive applies to the design (binds are added to the
//     finished tree);
//   - nothing in its body or below, nor the parameters or port types of an
//     instance below it or its own port types, named something in another
//     instance (LRM 23.6, 23.8) other than through instances the bodies
//     declare themselves whose definitions name nothing outside them, which
//     are noted as looked up (see buildNamed and contained).
//
// The new node (its parent, port connections, declaration and environment, which
// were worked out where it is) takes over the children of the old, which are
// given it as their parent when elaboration has finished, so that a run that is
// stopped leaves the earlier design as it was. Once it has finished the earlier
// design is used up: some of its nodes belong to the new one (Design.consumed).
// What the body of the taken-over node reported is reported again.

// frame is what building the body of one instance read and reported, and the
// frames of the instances in it, which it was given if it was copied or taken
// over.
type frame struct {
	refs  map[string]defRef // the definitions looked up by name; nil if there was none
	subs  []*frame
	diags []diag.Diagnostic
	all   map[string]defRef // refs of this and every frame below, once worked out
	defs  map[*sema.Definition]bool
	hasD  int8 // 1 if any frame below reported anything, -1 if none
	// hier is set when the build of this body bound a name leading into
	// another instance (LRM 23.6, 23.8) that is not one downward allows: a
	// port connection "top.c.pc", an override or array bound "$bits(c.pc)",
	// or the type of one of the instance's own ports, bound as it is
	// connected.
	// What such a name is depends on definitions refs does not hold or on
	// where the body sits, so the body is built again rather than taken over
	// (see buildNamed). params is
	// set when the instance's own parameters did: they are worked out again
	// for the instance itself, but not for a body that holds it or copies it.
	hier   bool
	params bool
	hierD  int8 // 1 if hier is set here, or hier or params in any frame below; -1 if not
}

// usedHierarchy says whether the body of f or anything below it was built
// with a hierarchical name, so that taking it over could keep what the rest
// of the design has since changed.
func (f *frame) usedHierarchy() bool {
	if f.hierD == 0 {
		f.hierD = -1 // frames form no cycle; this only guards the walk
		if f.hier || slices.ContainsFunc(f.subs, func(g *frame) bool { return g.params || g.usedHierarchy() }) {
			f.hierD = 1
		}
	}
	return f.hierD > 0
}

// buildNamed is the sema.Env.Named of an instance while the design is being
// built: sema calls it for every name that leads into another instance (LRM
// 23.6, 23.8), written in s. Before setHierarchy there is no hierarchy, so such
// a name is typed from the definitions it reaches by name (Scope.LookupPath),
// or left for checkUpward. A name into an instance the body declares itself
// depends on nothing but those definitions, which are noted like any other
// lookup (see downward). Any other depends on where the body sits, or on
// things a frame cannot record, so the frame being built is marked and the
// body is built again rather than taken over. A node the look-ahead makes
// keeps the hook and is bound from the checks' goroutines: once the tree is
// built (built), it does nothing.
func (e *elaborator) buildNamed(env *sema.Env, s *sema.Scope, path []string) {
	if e.built || e.downward(s, path) {
		return
	}
	if env != nil && env == e.connEnv {
		// The instance being connected binds its own ports while its parent's
		// frame is current: what it reads is its own (see instance).
		e.connHier = true
		return
	}
	e.hierHits++
	if e.fr != nil {
		e.fr.hier = true
	}
}

// downward reports whether the hierarchical name path, written in s, starts
// at an instance or block of the design element s belongs to (found from s,
// LRM 23.8) and goes on only through instances that are not arrays and through
// blocks, and if so notes every definition it crosses. Before setHierarchy,
// sema reads such a name from the scopes of those definitions alone
// (Scope.LookupPath), and every scope it passes belongs to one of them or to
// the element itself, so noting them is everything the name depends on: it
// says the same wherever the body sits, built or not. An upward or absolute
// name, an element of an array, and an instance array are not followed:
// false.
func (e *elaborator) downward(s *sema.Scope, path []string) bool {
	if s == nil || len(path) < 2 {
		return false
	}
	for _, p := range path {
		if strings.ContainsRune(p, '[') {
			return false // an element of an array, or an escaped name like one
		}
	}
	sym := s.Lookup(path[0]).Symbol
	if sym == nil || sym.Scope == nil || definitionOf(sym.Scope) == nil || definitionOf(sym.Scope) != definitionOf(s) {
		return false
	}
	if sym.Kind != sema.SymInstance && sym.Child == nil {
		return false
	}
	// Follow LookupPath: a symbol with a scope of its own opens it, an
	// instance the scope of its definition.
	for i := 1; ; i++ {
		child := sym.Child
		if sym.Kind == sema.SymInstance {
			if !plainInstance(sym) {
				return false
			}
			def, ok := e.comp.Lookup(sym.Target)
			if !ok {
				def = nil
			}
			e.note(sym.Target, def) // harmless if the name is not followed after all
			if def != nil && !e.contained(def) {
				return false
			}
			if child == nil && def != nil {
				child, _ = e.model.DefinitionScope(def)
			}
		}
		if child == nil || i >= len(path) {
			break
		}
		next, ok := child.Own(path[i])
		if !ok {
			break // missing from the scope, which is noted
		}
		sym = next
	}
	return true
}

// contained reports whether what the declarations of def say, read from its
// definition alone as Scope.LookupPath does, depends on nothing outside the
// definitions noted: def itself, and those of the instances it names in a
// hierarchical name (LRM 23.6), which must be contained too. The types and
// values a downward name reaches are bound with no environment, so a
// hierarchical name met while binding them tells no frame; and they are kept
// for the whole Model, so whether it is met at all depends on what was bound
// first. contained looks at the text instead, so that the answer is the same
// in every build: it refuses any name of more than one component whose first
// does not name a variable, net, parameter, argument, loop variable, type,
// generate block, port with a direction (not an interface port, LRM 25.3)
// or instance that is not an array, looked up from the scope the name is
// written in. A name in a scope sema makes while binding (the iterator of an
// array method's "with") is looked up from the scope around it, and may be
// refused though it is harmless: that only costs the takeover.
func (e *elaborator) contained(def *sema.Definition) bool {
	if c, ok := e.containedDefs[def]; ok {
		for _, r := range c.refs {
			e.note(r, e.lookupQuiet(r))
		}
		return c.ok
	}
	if e.containedDefs == nil {
		e.containedDefs = map[*sema.Definition]*containment{}
	}
	c := &containment{} // not ok while it is worked out: a cycle refuses
	e.containedDefs[def] = c
	scope, ok := e.model.DefinitionScope(def)
	if !ok || def.Decl == nil {
		return false
	}
	ok = true
	// A name is looked up from the scope it is written in (LRM 23.8), as sema
	// does: a generate block, subroutine, named block or class may declare
	// its first component again. opened says, for each node descended into,
	// whether it opened the scope on top of scopes.
	scopes, opened := []*sema.Scope{scope}, []bool(nil)
	ast.Inspect(def.Decl, func(n ast.Node) bool {
		if n == nil {
			if opened[len(opened)-1] {
				scopes = scopes[:len(scopes)-1]
			}
			opened = opened[:len(opened)-1]
			return false
		}
		if !ok {
			return false
		}
		descend := func() bool {
			inner, has := e.model.ScopeOf(n)
			opened = append(opened, has)
			if has {
				scopes = append(scopes, inner)
			}
			return true
		}
		ms, isSel := n.(*ast.MemberSelect)
		if !isSel {
			return descend()
		}
		root, indexed := ms.X, false
		for {
			switch x := root.(type) {
			case *ast.MemberSelect:
				root = x.X
				continue
			case *ast.Index:
				root, indexed = x.X, true
				continue
			case *ast.RangeSelect:
				root, indexed = x.X, true
				continue
			}
			break
		}
		id, isID := root.(*ast.Ident)
		if !isID {
			return descend() // a member of a call's result, a cast and so on
		}
		sym := scopes[len(scopes)-1].Lookup(id.Name).Symbol
		switch {
		case sym == nil:
			ok = false
		case sym.Kind == sema.SymInstance:
			if indexed || !plainInstance(sym) {
				ok = false
				break
			}
			c.refs = append(c.refs, sym.Target)
			if d := e.lookupQuiet(sym.Target); d != nil && d != def {
				ok = e.contained(d)
				c.refs = append(c.refs, e.containedDefs[d].refs...)
			}
		case sym.Kind == sema.SymBlock:
			ok = !indexed
		case sym.Kind == sema.SymPort:
			ok = sym.Port != nil && sym.Port.Direction != ast.DirUnspecified
		case sym.Kind == sema.SymVariable, sym.Kind == sema.SymNet, sym.Kind == sema.SymParameter,
			sym.Kind == sema.SymGenvar, sym.Kind == sema.SymEnumMember, sym.Kind == sema.SymArg,
			sym.Kind == sema.SymLoopVar, sym.Kind.IsType():
		default:
			ok = false
		}
		if !ok {
			return false
		}
		return descend()
	})
	c.ok = ok
	for _, r := range c.refs {
		e.note(r, e.lookupQuiet(r))
	}
	return ok
}

// containment is what contained found for one definition: the answer and the
// definitions it named, directly or through those it named, to be noted again
// wherever the answer is used.
type containment struct {
	ok   bool
	refs []string
}

// lookupQuiet is comp.Lookup's definition, or nil.
func (e *elaborator) lookupQuiet(name string) *sema.Definition {
	if def, ok := e.comp.Lookup(name); ok {
		return def
	}
	return nil
}

// plainInstance reports whether sym is an instance that is not an array.
func plainInstance(sym *sema.Symbol) bool {
	if sym == nil || sym.Kind != sema.SymInstance || sym.Scope == nil {
		return false
	}
	in, ok := sym.Decl.(*ast.Instance)
	return ok && len(in.UnpackedDims) == 0
}

// note records that name was looked up and found def, in the frame being
// built and, while the parameters of an instance are worked out, in the
// instance's own frame too (paramRefs): a body that copies the instance takes
// its parameters, not the frame that worked them out.
func (e *elaborator) note(name string, def *sema.Definition) {
	if e.fr == nil && !e.inParams {
		return
	}
	r := defRef{def: def}
	if def != nil {
		r.scope, _ = e.model.DefinitionScope(def)
	}
	if e.inParams {
		if e.paramRefs == nil {
			e.paramRefs = map[string]defRef{}
		}
		e.paramRefs[name] = r
	}
	if e.fr == nil {
		return
	}
	if e.fr.refs == nil {
		e.fr.refs = map[string]defRef{}
	}
	e.fr.refs[name] = r
}

// lookup is comp.Lookup that notes what the answer depends on.
func (e *elaborator) lookup(name string) (*sema.Definition, bool) {
	def, ok := e.comp.Lookup(name)
	e.note(name, def)
	return def, ok
}

// flatten is the definitions looked up in f and below it.
func (f *frame) flatten() map[string]defRef {
	if f.all != nil {
		return f.all
	}
	out := map[string]defRef{}
	seen := map[*frame]bool{}
	var walk func(g *frame)
	walk = func(g *frame) {
		if seen[g] {
			return
		}
		seen[g] = true
		for k, v := range g.refs {
			out[k] = v
		}
		for _, s := range g.subs {
			walk(s)
		}
	}
	walk(f)
	f.all = out
	f.defs = make(map[*sema.Definition]bool, len(out))
	for _, r := range out {
		if r.def != nil {
			f.defs[r.def] = true
		}
	}
	return out
}

// reported says whether f or a frame below it reported anything.
func (f *frame) reported() bool {
	if f.hasD != 0 {
		return f.hasD > 0
	}
	f.hasD = -1
	if len(f.diags) > 0 {
		f.hasD = 1
		return true
	}
	for _, s := range f.subs {
		if s.reported() {
			f.hasD = 1
			return true
		}
	}
	return false
}

// replayFrame reports again what the build of f's body reported.
func (e *elaborator) replayFrame(f *frame) {
	if !f.reported() {
		return
	}
	seen := map[*frame]bool{}
	var walk func(g *frame)
	walk = func(g *frame) {
		if seen[g] || !g.reported() {
			return
		}
		seen[g] = true
		for _, d := range g.diags {
			e.emit(d)
		}
		for _, s := range g.subs {
			walk(s)
		}
	}
	walk(f)
}

// reuseInfo is what a later elaboration needs to take an instance over.
type reuseInfo struct {
	inputs []inputEntry
	uses   *ifaceUses
	frame  *frame
	size   int // nodes below the instance
	// holders are the nodes below it whose ports are connected to its own
	// interface ports' instances, worked out when first needed.
	holders *holderList
}

type holderList struct {
	done bool
	list []*Node
}

// adoption is an instance whose children were taken from an earlier node.
type adoption struct {
	n, old *Node
	uses   *ifaceUses
}

// oldChild finds the child of old with the kind and name.
func (e *elaborator) oldChild(old *Node, kind NodeKind, name string) *Node {
	idx := e.oldIdx[old]
	if idx == nil {
		if e.oldIdx == nil {
			e.oldIdx = map[*Node]map[string]*Node{}
		}
		idx = make(map[string]*Node, len(old.Children))
		for _, c := range old.Children {
			k := string(rune('0'+c.Kind)) + c.Name
			if _, dup := idx[k]; !dup {
				idx[k] = c
			}
		}
		e.oldIdx[old] = idx
	}
	return idx[string(rune('0'+kind))+name]
}

// startReuse finds the design to take nodes from, if it can be used.
func (e *elaborator) startReuse(binds bool) {
	p := e.opts.Previous
	if p == nil || p.consumed || binds || e.opts.DisableSharing || e.before == nil {
		return
	}
	e.prevD = p
	e.prevTop = map[string]*Node{}
	for _, t := range p.Tops {
		if t != nil {
			e.prevTop[t.Name] = t
		}
	}
	e.used = map[*Node]bool{}
	e.right = map[*frame]bool{}
}

// sameVars reports whether the genvars two nodes inherit that the instances
// below can see are the same. A loop outside belongs to the definition around
// it, which a name in another definition cannot refer to, so only the loops of
// definitions in the frame count: an edit to a module gives its loops new
// symbols, and the instances it makes would otherwise never be taken over.
func sameVars(a, b *sema.Genvars, f *frame) bool {
	f.flatten()
	for k, v := range a.All() {
		if !f.defs[definitionOf(k.Scope)] {
			continue
		}
		if w, ok := b.Lookup(k); !ok || !v.Identical(w) {
			return false
		}
	}
	for k := range b.All() {
		if _, ok := a.Lookup(k); !ok && f.defs[definitionOf(k.Scope)] {
			return false
		}
	}
	return true
}

// sameAncestors reports whether n and old have the same instances above them.
func sameAncestors(n, old *Node) bool {
	p, q := n.Parent, old.Parent
	for p != nil && q != nil {
		if p.Kind != q.Kind || p.Kind == KindInstance && (p.Def != q.Def || p.sig != q.sig) {
			return false
		}
		p, q = p.Parent, q.Parent
	}
	return p == nil && q == nil
}

// stillRight reports whether every definition f looked up is the one the
// current compilation has.
func (e *elaborator) stillRight(f *frame) bool {
	if ok, done := e.right[f]; done {
		return ok
	}
	ok := true
	for name, r := range f.flatten() {
		cur, found := e.comp.Lookup(name)
		if r.def == nil {
			if found {
				ok = false
				break
			}
			continue
		}
		if !found || cur != r.def {
			ok = false
			break
		}
		if s, has := e.model.DefinitionScope(cur); !has || s != r.scope {
			ok = false
			break
		}
	}
	e.right[f] = ok
	return ok
}

// tryTakeOver gives n, an instance whose parameters and ports are set, the
// children of the node it replaces in the earlier design, if they are what
// building them would give.
func (e *elaborator) tryTakeOver(n *Node, in *paramInputs, forwarded []defparam) bool {
	old := n.old
	if e.prevD == nil || old == nil || len(forwarded) > 0 || e.cancelled() || e.used[old] {
		return false
	}
	ri := old.ri
	if ri == nil || old.Kind != KindInstance || old.Def != n.Def || old.sig != n.sig || old.Env == nil || n.Env == nil || isInterfaceInstance(old) {
		return false
	}
	if !sameInputs(ri.inputs, inputsOf(in)) || !sameVars(old.Env.Genvars, n.Env.Genvars, ri.frame) {
		return false
	}
	var uses *ifaceUses
	if ri.uses != nil || hasInterfacePort(n) {
		if uses = interfaceUsesOf(n); !sameUses(ri.uses, uses) {
			return false
		}
	}
	if !sameAncestors(n, old) || e.count+ri.size > e.opts.MaxInstances || !e.stillRight(ri.frame) || ri.frame.usedHierarchy() {
		return false
	}
	e.used[old] = true
	n.Children = old.Children
	n.ImplicitNets = slices.Clone(old.ImplicitNets)
	n.defparams = append(n.defparams, old.defparams...)
	cp := *ri
	cp.uses = uses
	n.ri = &cp
	e.count += ri.size
	e.adopt(ri.frame)
	e.replayFrame(ri.frame)
	e.pending = append(e.pending, adoption{n, old, uses})
	e.taken++
	return true
}

// adopt makes f part of what the frame being built read.
func (e *elaborator) adopt(f *frame) {
	if e.fr != nil {
		e.fr.subs = append(e.fr.subs, f)
	}
}

// commitTakeovers gives the children taken over their new parents, unless the
// context ended: that design is not wanted, and the earlier one stays whole. A
// design that stopped at a limit is a result like any other. The earlier design is used up from here.
func (e *elaborator) commitTakeovers() {
	if len(e.pending) == 0 || e.prevD == nil || e.ctx != nil && e.ctx.Err() != nil {
		return // nothing taken, or cancelled, when the design is not wanted
	}
	e.prevD.consumed = true
	for _, a := range e.pending {
		for _, c := range a.n.Children {
			c.Parent = a.n
		}
		instanceBelow(a.n.Children, a.n.Env)
		if a.old.ri.uses != nil && a.uses != nil {
			now := withNested(a.uses.targets)
			to := make(map[*Node]*Node, len(now))
			for i, x := range withNested(a.old.ri.uses.targets) {
				to[x] = now[i]
			}
			for _, h := range a.old.ri.holdersOf(a.old) {
				h.Ports = mapPorts(h.Ports, func(p *Node) *Node {
					if q, ok := to[p]; ok {
						return q
					}
					return p
				})
			}
		}
	}
}

// instanceBelow points the generate blocks among nodes, and in them, at the
// environment of the instance that holds them.
func instanceBelow(nodes []*Node, env *sema.Env) {
	for _, c := range nodes {
		if c.Kind != KindBlock {
			continue
		}
		if c.Env != nil {
			c.Env.Instance = env
		}
		instanceBelow(c.Children, env)
	}
}

// holdersOf lists the nodes below old whose ports are connected to the
// instances old's own interface ports are.
func (ri *reuseInfo) holdersOf(old *Node) []*Node {
	if ri.holders == nil {
		ri.holders = &holderList{}
	}
	if !ri.holders.done {
		ext := map[*Node]bool{}
		for _, x := range withNested(ri.uses.targets) {
			ext[x] = true
		}
		var walk func(n *Node)
		walk = func(n *Node) {
			for _, c := range n.Children {
				if refsExternal(c.Ports, ext) {
					ri.holders.list = append(ri.holders.list, c)
				}
				walk(c)
			}
		}
		walk(old)
		ri.holders.done = true
	}
	return ri.holders.list
}

func refsExternal(ports []PortBinding, ext map[*Node]bool) bool {
	for i := range ports {
		b := &ports[i]
		if b.Interface != nil && ext[b.Interface] {
			return true
		}
		for _, el := range b.Elements {
			if el.Interface != nil && ext[el.Interface] {
				return true
			}
		}
	}
	return false
}

// release lets go of what building the design needed and the design does not.
// Every node's environment holds the elaborator (it answers hierarchical
// names), so whatever the elaborator holds lives as long as the design: the
// templates it copied from, and, if this were not done, the whole of the earlier
// design and the one before it.
func (e *elaborator) release(d *Design) {
	for _, n := range e.matched {
		n.old = nil
	}
	e.matched = nil
	e.templates, e.ifaceDefs, e.outerIDs, e.outers = nil, nil, nil, nil
	e.prevD, e.prevTop, e.used, e.oldIdx, e.right, e.pending, e.before = nil, nil, nil, nil, nil, nil, nil
	e.opts.Previous = nil
	e.fr = nil
	e.captured, e.binds, e.boundNames, e.nestedUsed, e.ignored = nil, nil, nil, nil, nil
	e.bindIn, e.boundBy, e.binding, e.cut = nil, nil, nil, nil
}
