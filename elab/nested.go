package elab

import (
	"slices"
	"strings"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
	"github.com/jfetkotto/svparse/v2/internal/ident"
	"github.com/jfetkotto/svparse/v2/sema"
)

// A module, interface or program declared inside another (LRM 23.4) is a design
// element of its own. The names in it are looked up from its own scope (LRM
// 23.9) and its parameters have the values of its own instances, so what works
// through the body of a node leaves it out (see Node.Body) and comes to it
// through its instances. One that nothing instantiates has an instance all the
// same, or is not part of the design at all: see implicitInstance.

// Body is the declarations that n elaborates: those of its generate block or
// definition, without the design elements declared among them, whose bodies are
// those of their own instances (LRM 23.4). It is nil for an unresolved instance.
func (n *Node) Body() []ast.Decl {
	if x, ok := n.Decl.(*ast.GenerateBlock); ok {
		return withoutElements(x.Body)
	}
	if c, ok := nodeContainer(n); ok {
		return withoutElements(c.Body)
	}
	return nil
}

// withoutElements is decls without the modules, interfaces and programs in it,
// and is decls itself if there are none, as nearly always. A generate region
// that has some gives way to its items: it is no scope (LRM 27.3).
func withoutElements(decls []ast.Decl) []ast.Decl {
	if !slices.ContainsFunc(decls, holdsElement) {
		return decls
	}
	out := make([]ast.Decl, 0, len(decls))
	for _, d := range decls {
		if !holdsElement(d) {
			out = append(out, d)
		} else if r, ok := d.(*ast.GenerateRegion); ok {
			out = append(out, withoutElements(r.Body)...)
		}
	}
	return out
}

func holdsElement(d ast.Decl) bool {
	switch d := d.(type) {
	case *ast.Container:
		return true
	case *ast.GenerateRegion:
		return slices.ContainsFunc(d.Body, holdsElement)
	}
	return false
}

// eachElement calls f for the modules, interfaces and programs declared
// directly in decls.
func eachElement(decls []ast.Decl, f func(c *ast.Container)) {
	for _, d := range decls {
		switch d := d.(type) {
		case *ast.Container:
			f(d)
		case *ast.GenerateRegion:
			eachElement(d.Body, f)
		}
	}
}

// implicitInstance elaborates the instance that c, declared in n, has without
// being instantiated: a nested module or program with no ports that is "not
// explicitly instantiated" has one, named as it is (LRM 23.4, 24.3). An
// interface never has (LRM 25.3), nor has an element with a parameter that has
// no default (LRM 6.20.1). One that has ports is ignored.
func (e *elaborator) implicitInstance(n *Node, sc *sema.Scope, c *ast.Container) {
	if e.standalone || e.boundNames[ident.Canon(c.Name)] || !e.implicit(sc, c) {
		return // see boundImplicit for a name in a bind directive
	}
	e.makeImplicit(n, sc, c)
}

func (e *elaborator) makeImplicit(n *Node, sc *sema.Scope, c *ast.Container) *Node {
	def, _ := e.model.NestedDefinition(sc, c.Name)
	return e.instance(def, c.Name, n, nil, nil, forwardedFor(n, c.Name), sc, nil)
}

// implicit reports whether c, declared in sc, has an implicit instance as far as
// the text of the elements around it says.
func (e *elaborator) implicit(sc *sema.Scope, c *ast.Container) bool {
	def, ok := e.model.NestedDefinition(sc, c.Name)
	if !ok || def.Decl != ast.Decl(c) {
		return false // declared twice, which is reported
	}
	return e.model.ImplicitlyInstantiable(def) && !e.instantiated(def)
}

// instantiated reports whether an instantiation statement names the nested
// definition def. One in a generate block that is not selected counts, as it
// does for a top-level module (LRM 23.3.1), and so does one in a module that has
// no instance, or in def itself.
func (e *elaborator) instantiated(def *sema.Definition) bool {
	scope, ok := e.model.DefinitionScope(def)
	if !ok {
		return false
	}
	root := definitionOf(scope)
	used, ok := e.nestedUsed[root]
	if !ok {
		used = e.model.NestedInstantiations(root)
		if e.nestedUsed == nil {
			e.nestedUsed = map[*sema.Definition]map[*sema.Definition][]*sema.Scope{}
		}
		e.nestedUsed[root] = used
	}
	return len(used[def]) > 0
}

// boundImplicit makes the implicit instances that implicitInstance left: those
// of elements with the name of a module that a bind directive instantiates. The
// directive instantiates one only in its targets, as if it were written there
// (LRM 23.11), and they are known by now. Where it made no instance of an element
// the element is not explicitly instantiated. The nodes made may be targets
// themselves, and hold more such elements, so it is asked again until there are
// none. It reports whether it made one.
func (e *elaborator) boundImplicit(d *Design, places map[*ast.Bind]bindPlace) bool {
	type place struct {
		def *sema.Definition
		n   *Node
	}
	bound := map[place]bool{}
	type element struct {
		n *Node
		c *ast.Container
	}
	var left []element
	d.Walk(func(n *Node) bool {
		if e.cut[n] {
			return false // nothing of its body is there
		}
		if n.Def != nil {
			if out := outerNode(n); out != nil {
				bound[place{n.Def, out}] = true
			}
		}
		var decls []ast.Decl
		if x, ok := n.Decl.(*ast.GenerateBlock); ok {
			decls = x.Body
		} else if c, ok := nodeContainer(n); ok {
			decls = c.Body
		}
		eachElement(decls, func(c *ast.Container) {
			if n.Scope != nil && e.boundNames[ident.Canon(c.Name)] {
				left = append(left, element{n, c})
			}
		})
		return !e.cancelled()
	})
	left = slices.DeleteFunc(left, func(x element) bool {
		def, ok := e.model.NestedDefinition(x.n.Scope, x.c.Name)
		return !ok || bound[place{def, x.n}] || !e.implicit(x.n.Scope, x.c)
	})
	// What is itself a target comes first: the directive may make an instance of
	// another of these in it. So does what holds a directive not applied yet.
	isTarget := func(x element) bool {
		held := false
		ast.Inspect(x.c, func(n ast.Node) bool {
			b, ok := n.(*ast.Bind)
			held = held || ok && b.Inst != nil && places[b].absent()
			return !held
		})
		return held || slices.ContainsFunc(e.binds, func(b *ast.Bind) bool {
			return slices.ContainsFunc(append([]string{b.Target}, b.Instances...), func(t string) bool {
				path := splitPath(strings.TrimSpace(t))
				return len(path) > 0 && ident.Same(path[len(path)-1], x.c.Name)
			})
		})
	}
	if slices.ContainsFunc(left, isTarget) {
		left = slices.DeleteFunc(left, func(x element) bool { return !isTarget(x) })
	}
	made := false
	for _, x := range left {
		made = e.makeImplicit(x.n, x.n.Scope, x.c) != nil || made
	}
	return made
}

// ignored is a nested design element that has no instance in the design, and its
// scope.
type ignored struct {
	decl  *ast.Container
	scope *sema.Scope
	// within is the scope of the element the design elaborates that it is
	// declared in, itself or through others that have no instance either, and
	// around are the instances of that.
	within *sema.Scope
	around []*Node
}

// missing reports whether the hierarchical name path leads nowhere from x,
// wherever an instance of it were: no instance of what is around it has the
// name, and nothing declared inside that is called path[0] and has a path[1]
// (LRM 23.6, 23.8).
func (x ignored) missing(e *elaborator, path []string) bool {
	if path[0] == "$root" {
		// The same from anywhere.
		return len(x.around) > 0 && x.around[0].Env != nil && x.around[0].Env.Missing(path)
	}
	if len(path) < 2 || len(e.binds) > 0 || e.topHas(path) {
		return false // a bind may add the name anywhere (LRM 23.11)
	}
	named, has := e.placesNamed(x.within, path, 0)
	return !has && !slices.ContainsFunc(x.around, func(n *Node) bool {
		if startOfPath(n, path[0]) == nil {
			return !named || !onlyPlaces(n, path[0])
		}
		return n.Env == nil || !n.Env.Missing(path)
	})
}

// placesNamed looks for the design elements, instances and generate blocks
// declared in s that are called path[0], s included: named says there is one,
// and has that one may have a path[1].
func (e *elaborator) placesNamed(s *sema.Scope, path []string, depth int) (named, has bool) {
	if depth > 64 {
		return true, true
	}
	look := func(at *sema.Scope) {
		named = true
		if at == nil {
			has = true // not known
		} else if _, ok := at.Own(path[1]); ok {
			has = true
		}
	}
	if ident.Same(s.Name, path[0]) {
		look(s)
	}
	for _, sym := range s.Symbols() {
		same := ident.Same(sym.Name, path[0])
		switch c := sym.Child; {
		case sym.Kind == sema.SymInstance:
			if !same {
				continue
			}
			def, ok := e.model.NestedDefinition(s, sym.Target)
			if !ok {
				def = e.lookupQuiet(sym.Target)
			}
			var at *sema.Scope // nil for a module there is none of
			if def != nil {
				at, _ = e.model.DefinitionScope(def)
			}
			look(at)
		case c != nil && c != s && (c.Kind == sema.ScopeModule || c.Kind == sema.ScopeInterface || c.Kind == sema.ScopeProgram || c.Kind == sema.ScopeGenerate):
			n, h := e.placesNamed(c, path, depth+1)
			named, has = named || n, has || h
			if same {
				look(c)
			}
		case same && s.Kind != sema.ScopeGenerate && depth == 0:
			// Declared in the element itself: what is around x has it too.
		case same:
			look(nil)
		}
		if has {
			return named, has
		}
	}
	return named, has
}

// onlyPlaces reports whether nothing called name that is no design element or
// instance is declared in n or above it.
func onlyPlaces(n *Node, name string) bool {
	for at := n; at != nil; at = at.Parent {
		if at.Scope == nil {
			continue
		}
		if sym, ok := at.Scope.Own(name); ok {
			switch sym.Kind {
			case sema.SymModule, sema.SymProgram, sema.SymInterface, sema.SymInstance:
			default:
				return false
			}
		}
	}
	return true
}

// items is what the element declares, but for the elements nested in it.
func (x ignored) items() []ast.Node {
	var out []ast.Node
	for i := range x.decl.Params {
		out = append(out, &x.decl.Params[i])
	}
	for i := range x.decl.Ports {
		out = append(out, &x.decl.Ports[i])
	}
	for _, d := range withoutElements(x.decl.Body) {
		out = append(out, d)
	}
	return out
}

// ignoredElements lists the elements declared in those the design elaborates
// that have no instance: with ports, or a parameter that has no default, and
// instantiated nowhere, or only where nothing is elaborated. Those declared in
// one that has none have none either.
func (e *elaborator) ignoredElements(d *Design) []ignored {
	any := false
	for _, def := range e.comp.Definitions() {
		c, ok := def.Decl.(*ast.Container)
		any = any || ok && slices.ContainsFunc(c.Body, holdsElement)
	}
	if !any {
		return nil // as nearly always
	}
	made := map[*sema.Definition][]*Node{}
	var order []*sema.Definition
	d.Walk(func(n *Node) bool {
		if n.Def != nil {
			if made[n.Def] == nil {
				order = append(order, n.Def)
			}
			made[n.Def] = append(made[n.Def], n)
		}
		return !e.cancelled()
	})
	var out []ignored
	var find func(within *sema.Definition, top, s *sema.Scope, decls []ast.Decl)
	find = func(within *sema.Definition, top, s *sema.Scope, decls []ast.Decl) {
		eachElement(decls, func(c *ast.Container) {
			scope, ok := e.model.ScopeOf(c)
			if !ok {
				return
			}
			if def, ok := e.model.NestedDefinition(s, c.Name); ok && made[def] == nil {
				out = append(out, ignored{c, scope, top, made[within]})
				find(within, top, scope, c.Body)
			}
		})
	}
	for _, def := range order {
		c, isContainer := def.Decl.(*ast.Container)
		if s, ok := e.model.DefinitionScope(def); ok && isContainer {
			find(def, s, s, c.Body)
		}
	}
	return out
}

// checkIgnored has check look into each nested element that has no instance,
// and reports what is wrong in it whatever its parameters and those around it
// are. check is asked twice: with an instance that has the defaults, and with
// one that has no values at all, for which open is set.
func (e *elaborator) checkIgnored(check func(x ignored, inst *sema.Instance, open bool) []diag.Diagnostic) {
	for _, x := range e.ignored {
		if e.cancelled() {
			return
		}
		found := check(x, e.model.NewInstance(e.newEnv(nil, nil, nil)), false)
		e.addAll(e.model.Always(found, func(inst *sema.Instance) []diag.Diagnostic { return check(x, inst, true) }))
	}
}
