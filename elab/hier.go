package elab

import (
	"slices"
	"strings"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
	"github.com/jfetkotto/svparse/v2/internal/ident"
	"github.com/jfetkotto/svparse/v2/sema"
)

// HierRef is the result of resolving a hierarchical name.
type HierRef struct {
	// Node is the instance or generate block the name reaches, or, when it ends
	// at a signal, the one that declares the signal.
	Node *Node
	// Sym is the declaration the name ends at (a signal, parameter, ...), or nil
	// if it ends at an instance or block.
	Sym *sema.Symbol
	// Rest holds the components after a symbol with no hierarchy of its own: the
	// field names of "s.a.b".
	Rest []string
}

// ResolveHier resolves a hierarchical name "a.b.c", given as []string{"a", "b",
// "c"} with array and loop indices kept in the component ("g[1]", "u[0]"), as
// seen from n (LRM 23.6, 23.8). The first component is searched upward: among n's
// own children and declarations, then its parent's, out to the tops; "$root"
// starts at the tops. Each later component is looked up inside the node the
// previous one reached.
func (n *Node) ResolveHier(path []string) (HierRef, bool) {
	if n == nil || len(path) == 0 {
		return HierRef{}, false
	}
	if path[0] == "$root" {
		// Only the top n belongs to is reachable from a node; Design.ResolveHier
		// reaches the others.
		root := n
		for root.Parent != nil {
			root = root.Parent
		}
		if len(path) < 2 || !ident.SamePath(root.Name, path[1]) {
			return HierRef{}, false
		}
		return resolveInside(root, path[2:])
	}
	var cur *Node
	rest := path
	for scope := n; scope != nil && cur == nil; scope = scope.Parent {
		switch {
		case ident.SamePath(scope.Name, path[0]) && scope.Kind == KindInstance:
			cur, rest = scope, path[1:]
		case scope.Child(path[0]) != nil:
			cur, rest = scope.Child(path[0]), path[1:]
		case scope.Scope != nil:
			if sym, ok := scope.Scope.Own(path[0]); ok && !isHierarchical(sym.Kind) {
				return HierRef{Node: scope, Sym: sym, Rest: path[1:]}, true
			}
		}
	}
	if cur == nil {
		return HierRef{}, false
	}
	return resolveInside(cur, rest)
}

// isHierarchical reports whether a symbol names a place with a scope of its own,
// which the node tree represents as a child instead.
func isHierarchical(k sema.SymKind) bool {
	return k == sema.SymInstance || k == sema.SymGenerateBlock
}

// resolveInside follows the remaining components inside a node.
func resolveInside(cur *Node, rest []string) (HierRef, bool) {
	for len(rest) > 0 {
		if c := cur.Child(rest[0]); c != nil {
			cur, rest = c, rest[1:]
			continue
		}
		if cur.Scope != nil {
			if sym, ok := cur.Scope.Own(rest[0]); ok && !isHierarchical(sym.Kind) {
				return HierRef{Node: cur, Sym: sym, Rest: rest[1:]}, true
			}
		}
		return HierRef{}, false
	}
	return HierRef{Node: cur}, true
}

// ResolveHier resolves an absolute hierarchical name starting at a top, with or
// without "$root" before it.
func (d *Design) ResolveHier(path []string) (HierRef, bool) {
	if len(path) > 0 && path[0] == "$root" {
		path = path[1:] // the tops are where it starts (LRM 23.3.1)
	}
	if len(path) == 0 {
		return HierRef{}, false
	}
	for _, t := range d.Tops {
		if ident.SamePath(t.Name, path[0]) {
			return resolveInside(t, path[1:])
		}
	}
	return HierRef{}, false
}

// maxBindRounds is how often the implicit instances left for the bind directives
// to decide on are looked for. A round finds those declared in what the last one
// made, so it takes as many as modules that binds name are nested in each other;
// more come only of a design that instantiates itself without end.
const maxBindRounds = 16

// applyBinds elaborates every bind directive that is in the design (LRM 23.11):
// its instantiation is added to each instance the directive targets, as if
// instantiated at the end of that instance's body, with its connections written in
// the target's scope. Nothing is bound underneath an instance that a bind made,
// which is an error: so what a directive targets does not depend on the others, nor
// on their order, and no two of them can go on making targets for each other.
//
// A directive written in a module is in the design if an instance of the module is,
// which another directive may make. So those that are there are applied, then those
// that this puts there, until there are no more: two that would each need the other
// are neither of them there.
func (e *elaborator) applyBinds(d *Design) {
	if len(e.binds) == 0 {
		return
	}
	e.boundBy = map[*Node]*ast.Bind{}
	names := map[boundName]*ast.Bind{}
	done := map[boundInto]bool{}
	applied := map[*ast.Bind]int{} // how often each was there when last applied
	places := e.bindPlaces(d)
	for round := 0; !e.cancelled(); round++ {
		if round == maxBindRounds {
			e.events++
			e.errorf(diag.CodeInstantiationDepth, "", e.binds[0].Pos(), "nested modules named by bind directives are nested more than %d deep", maxBindRounds)
			break
		}
		// A body built so far may get an instance of its own from here on, and
		// is none to copy for another instance.
		e.templates = nil
		for again := true; again && !e.cancelled(); {
			again = false
			for _, b := range e.binds {
				p := places[b]
				if p.absent() || applied[b] == p.times() {
					continue
				}
				applied[b] = p.times()
				targets, _ := e.bindTargets(d, b, p)
				for _, t := range targets {
					if e.cancelled() {
						return
					}
					if n := t.node; !done[boundInto{n, b}] && n.Scope != nil && n.Env != nil && !e.cut[n] && e.boundAbove(n) == nil {
						done[boundInto{n, b}] = true
						again = e.bindIn != nil
						e.bindInto(n, b, names, places)
					}
				}
			}
			if again {
				places = e.bindPlaces(d)
			}
		}
		if !e.boundImplicit(d, places) {
			break
		}
		places = e.bindPlaces(d)
		clear(applied) // what was made may be a target of each
	}
	for _, b := range e.binds {
		if e.cancelled() {
			return
		}
		if !places[b].absent() {
			e.checkBind(d, b, places)
		}
	}
}

// boundInto is a node that a directive was applied to.
type boundInto struct {
	n *Node
	b *ast.Bind
}

// boundName is a name that bind directives gave an instance in a node.
type boundName struct {
	in   *Node
	name string
}

// bindInto adds what b instantiates to t. The name of an instance shall not clash
// with that of another bind, or with one the target has (LRM 23.11). Where the
// target is named as a module its own names are checked by sema.CheckNames.
func (e *elaborator) bindInto(t *Node, b *ast.Bind, names map[boundName]*ast.Bind, places map[*ast.Bind]bindPlace) {
	_, byModule := e.boundModule(b) // as CheckNames does
	for i := range b.Inst.Instances {
		in := &b.Inst.Instances[i]
		if in.Name == "" {
			continue
		}
		k := boundName{t, ident.Canon(in.Name)}
		if other := names[k]; other != nil && places[b].certain && places[other].certain {
			e.errorf(diag.CodeDuplicateDeclaration, "23.11", in.Pos(), "the bound instance %s clashes with another that is bound into %s", in.Name, t.Def.Name)
		} else if t.Scope.Names(in.Name) && !byModule && places[b].certain {
			e.errorf(diag.CodeDuplicateDeclaration, "23.11", in.Pos(), "the bound instance %s clashes with a name in %s", in.Name, t.Def.Name)
		}
		names[k] = b
	}
	had := len(t.Children)
	e.binding = t
	e.instantiate(t, t.Scope, b.Inst)
	e.binding = nil
	for _, c := range t.Children[had:] {
		e.boundBy[c] = b
	}
}

// checkBind reports a directive with a target that is not there, or that is
// underneath what a bind made (LRM 23.11), and one that is in the design more than
// once, whose instances then clash with each other. Each is reported once,
// however many targets there are.
func (e *elaborator) checkBind(d *Design, b *ast.Bind, places map[*ast.Bind]bindPlace) {
	targets, missing := e.bindTargets(d, b, places[b])
	for _, name := range missing {
		e.errorf(diag.CodeUnknownBindTarget, "23.11", b.Pos(), "bind target %q matches no module or instance", name)
	}
	if !places[b].certain {
		return
	}
	if len(missing) == 0 && e.wrongInInterface(b, targets) {
		e.errorf(diag.CodeInvalidInstance, "23.11", b.Inst.Pos(), "only an interface or a checker can be bound into an interface, not %s", b.Inst.ModuleType)
	}
	if i := slices.IndexFunc(targets, func(t bindTarget) bool { return t.times > 1 }); i >= 0 {
		e.errorf(diag.CodeDuplicateDeclaration, "23.11", b.Inst.Pos(), "the directive binds into %s %d times, and its instances clash", targets[i].node.Path(), targets[i].times)
	}
	for i := range b.Inst.Instances {
		in := &b.Inst.Instances[i]
		if t := slices.IndexFunc(targets, func(t bindTarget) bool { return t.node.impliesNet(in.Name) }); t >= 0 {
			e.errorf(diag.CodeDuplicateDeclaration, "23.11", in.Pos(), "the bound instance %s clashes with a net that is implicitly declared in %s", in.Name, targets[t].node.Def.Name)
		}
	}
	for _, t := range targets {
		if by := e.boundAbove(t.node); by != nil && places[by].certain {
			e.errorf(diag.CodeInvalidInstance, "23.11", b.Pos(), "the bind target %s is underneath an instance that a bind directive made", t.node.Path())
			return
		}
	}
}

// impliesNet reports whether name is an implicit net of n itself (LRM 6.10), which
// may be one that the connections of a bound instance imply.
func (n *Node) impliesNet(name string) bool {
	return name != "" && slices.ContainsFunc(n.ImplicitNets, func(net ImplicitNet) bool { return ident.Same(net.Name, name) })
}

// wrongInInterface reports whether b binds a module or program into an interface
// (LRM 23.11, footnote 4 of Syntax 23-9). The name of what is bound is looked for
// from the target (LRM 23.11).
func (e *elaborator) wrongInInterface(b *ast.Bind, targets []bindTarget) bool {
	into, ok := e.boundModule(b)
	if !ok && len(targets) > 0 {
		into, ok = targets[0].node.Def, true
	}
	if !ok || into == nil || into.Kind != sema.DefInterface {
		return false
	}
	s, _ := e.model.DefinitionScope(into)
	def, ok := e.model.NestedDefinition(s, b.Inst.ModuleType)
	if !ok {
		if e.comp.IsChecker(b.Inst.ModuleType) {
			return false // one declared there hides a module elsewhere
		}
		def, ok = e.comp.Lookup(b.Inst.ModuleType)
	}
	return ok && (def.Kind == sema.DefModule || def.Kind == sema.DefProgram)
}

// boundAbove is the directive that made n or an instance around it, or nil.
func (e *elaborator) boundAbove(n *Node) *ast.Bind {
	for ; n != nil && len(e.boundBy) > 0; n = n.Parent {
		if b := e.boundBy[n]; b != nil {
			return b
		}
	}
	return nil
}

// stopAt records that nothing of n's body is elaborated: it recurs, or is too
// deep, and what is added below it would only do so again.
func (e *elaborator) stopAt(n *Node) {
	if len(e.binds) == 0 {
		return
	}
	if e.cut == nil {
		e.cut = map[*Node]bool{}
	}
	e.cut[n] = true
}

// bindPlace says where a bind directive is in the design: it may be written in a
// module, an interface or a generate block of one (LRM 23.11, A.1.4), and is there
// as often as that is. One in what is not there is not applied (LRM 23.4, 27.5).
type bindPlace struct {
	// unit is set for one written in a compilation unit, in is what of the
	// design holds any other.
	unit bool
	in   []*Node
	// certain is set for one that is there and whose target can only be the one
	// found: a name declared around it may stand for another.
	certain bool
}

func (p bindPlace) absent() bool { return !p.unit && len(p.in) == 0 }

func (p bindPlace) times() int {
	if p.unit {
		return 1
	}
	return len(p.in)
}

func (e *elaborator) bindPlaces(d *Design) map[*ast.Bind]bindPlace {
	out := map[*ast.Bind]bindPlace{}
	holders := map[ast.Node][]*Node{}
	for _, in := range e.bindIn {
		holders[in] = nil
	}
	if len(holders) > 0 {
		d.Walk(func(n *Node) bool {
			decl := ast.Node(n.Decl)
			if n.Def != nil {
				decl = n.Def.Decl
			}
			if in, ok := holders[decl]; ok {
				holders[decl] = append(in, n)
			}
			return !e.cancelled()
		})
	}
	for _, b := range e.binds {
		in := e.bindIn[b]
		if in == nil {
			out[b] = bindPlace{unit: true, certain: true}
			continue
		}
		p := bindPlace{in: holders[in]}
		scope, ok := e.model.ScopeOf(in)
		p.certain = ok && len(p.in) > 0
		for _, t := range append([]string{b.Target}, b.Instances...) {
			path := splitPath(strings.TrimSpace(t))
			if !p.certain || len(path) == 0 {
				p.certain = false
				break
			}
			if sym := scope.Lookup(path[0]).Symbol; sym != nil {
				p.certain = len(path) == 1 && (sym.Kind == sema.SymModule || sym.Kind == sema.SymInterface)
			}
		}
		out[b] = p
	}
	return out
}

// bindDirectives lists the bind directives of the compilation, but for those that
// the parser reported: a list of instances goes with the name of a module.
func (e *elaborator) bindDirectives() []*ast.Bind {
	var binds []*ast.Bind
	for _, f := range e.comp.Files() {
		var open []ast.Node
		ast.Inspect(f, func(n ast.Node) bool {
			if n == nil {
				open = open[:len(open)-1]
				return true
			}
			if b, ok := n.(*ast.Bind); ok && b.Inst != nil && (len(b.Instances) == 0 || !hierarchical(b.Target)) {
				binds = append(binds, b)
				for i := len(open) - 1; i >= 0; i-- {
					switch open[i].(type) {
					case *ast.Container, *ast.GenerateBlock:
						if e.bindIn == nil {
							e.bindIn = map[*ast.Bind]ast.Node{}
						}
						e.bindIn[b] = open[i]
						i = 0
					}
				}
			}
			open = append(open, n)
			return true
		})
	}
	return binds
}

// hierarchical reports whether the target name is more than one identifier: "a.b"
// or "a[0]".
func hierarchical(name string) bool {
	if strings.HasPrefix(name, "\\") { // an escaped one ends at white space (LRM 5.6.1)
		if i := strings.IndexAny(name, " \t\r\n"); i >= 0 {
			name = name[i:]
		} else {
			return false
		}
	}
	return strings.ContainsAny(name, ".[")
}

// boundModule is the module that the target of b names where b is written, if
// it names one.
func (e *elaborator) boundModule(b *ast.Bind) (*sema.Definition, bool) {
	var s *sema.Scope
	if in := e.bindIn[b]; in != nil {
		s, _ = e.model.ScopeOf(in)
	}
	return e.model.BindTarget(s, b)
}

// bindTarget is an instance that a directive binds into, and how often: more than
// once if what holds the directive is there several times for it.
type bindTarget struct {
	node  *Node
	times int
}

// bindTargets finds the nodes a bind directive adds its instance to. The target
// is a module name (all its instances) or a hierarchical instance name; with
// "bind m : top.a, top.b ..." it is those of the instances of m that the names
// reach (LRM 23.11). The name of a module nested where the directive cannot see
// it means nothing there (LRM 3.13), and that of one it does see is the one
// declared in the instance around the directive (LRM 23.4), so each place of the
// directive has targets of its own. A name that reaches none is looked for in
// each instance of m, which the LRM does not say. missing are the names of b that
// lead nowhere.
func (e *elaborator) bindTargets(d *Design, b *ast.Bind, place bindPlace) (targets []bindTarget, missing []string) {
	def, visible := e.boundModule(b)
	var base []*Node
	d.Walk(func(n *Node) bool {
		if n.Kind == KindInstance && visible && n.Def == def {
			base = append(base, n)
		}
		return true
	})
	if len(base) == 0 && len(b.Instances) == 0 {
		if ref, ok := d.ResolveHier(splitPath(b.Target)); ok && ref.Sym == nil && ref.Node.Kind == KindInstance {
			return []bindTarget{{ref.Node, place.times()}}, nil
		}
	}
	if len(base) == 0 && !visible {
		return nil, []string{b.Target}
	}
	from, nested := e.nestedFrom(def, place)
	if !nested {
		targets, missing = listed(d, b, base)
		for i := range targets {
			targets[i].times *= place.times()
		}
		return targets, missing
	}
	around := map[*Node][]*Node{} // the instances of m by the node m is declared in
	for _, n := range base {
		out := outerNode(n)
		around[out] = append(around[out], n)
	}
	at := map[*Node]int{}
	for _, out := range from {
		ts, none := listed(d, b, around[out])
		for _, name := range none {
			if !slices.Contains(missing, name) {
				missing = append(missing, name)
			}
		}
		for _, t := range ts {
			i, ok := at[t.node]
			if !ok {
				i = len(targets)
				at[t.node] = i
				targets = append(targets, bindTarget{t.node, 0})
			}
			targets[i].times += t.times
		}
	}
	return targets, missing
}

// nestedFrom is, for each place of a directive whose target is the module def
// nested around it, the node that def is declared in. nested is false for a module
// that is not nested, which is the same everywhere.
func (e *elaborator) nestedFrom(def *sema.Definition, place bindPlace) (from []*Node, nested bool) {
	s, ok := e.model.DefinitionScope(def)
	if !ok || definitionOf(s.Parent) == nil {
		return nil, false
	}
	for _, n := range place.in {
		for n != nil && n.Scope != s.Parent {
			if n.Kind == KindBlock {
				n = n.Parent
			} else {
				n = outerNode(n)
			}
		}
		if n != nil {
			from = append(from, n)
		}
	}
	return from, true
}

// listed is which of base, the instances of its target, b binds into: all, which
// may be none, or those it lists, one listed twice being there twice.
func listed(d *Design, b *ast.Bind, base []*Node) (targets []bindTarget, missing []string) {
	if len(b.Instances) == 0 {
		for _, n := range base {
			targets = append(targets, bindTarget{n, 1})
		}
		return targets, nil
	}
	is := make(map[*Node]bool, len(base))
	for _, n := range base {
		is[n] = true
	}
	at := map[*Node]int{}
	add := func(n *Node) {
		i, ok := at[n]
		if !ok {
			i = len(targets)
			at[n] = i
			targets = append(targets, bindTarget{n, 0})
		}
		targets[i].times++
	}
	for _, name := range b.Instances {
		path := splitPath(strings.TrimSpace(name))
		if ref, ok := d.ResolveHier(path); ok && ref.Sym == nil && is[ref.Node] {
			add(ref.Node)
			continue
		}
		found := false
		for _, n := range base {
			if t := n.Find(strings.TrimSpace(name)); t != nil && t.Kind == KindInstance {
				add(t)
				found = true
			}
		}
		if !found {
			missing = append(missing, name)
		}
	}
	return targets, missing
}
