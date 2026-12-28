package elab

import (
	"slices"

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
	if e.standalone || c.ContainerKind == ast.KindInterface {
		return
	}
	def, ok := e.model.NestedDefinition(sc, c.Name)
	if !ok || def.Decl != ast.Decl(c) {
		return // declared twice, which is reported
	}
	scope, ok := e.model.DefinitionScope(def)
	if !ok || len(c.Ports) > 0 || len(portSymbols(scope)) > 0 || needsOverride(def) || e.instantiated(def) {
		return
	}
	e.instance(def, c.Name, n, nil, nil, forwardedFor(n, c.Name), sc, nil)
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
	if root == nil || e.nestedUsed[root] == nil {
		e.findInstantiated(root)
	}
	return e.nestedUsed[root][def]
}

// findInstantiated notes which of the elements nested in root are
// instantiated. Only what is written in root can name them, or a bind
// directive, whose instantiation is as if written in its target (LRM 23.11).
func (e *elaborator) findInstantiated(root *sema.Definition) {
	used := map[*sema.Definition]bool{}
	if e.nestedUsed == nil {
		e.nestedUsed = map[*sema.Definition]map[*sema.Definition]bool{}
	}
	e.nestedUsed[root] = used
	if root == nil {
		return
	}
	bound := map[string]bool{} // by a bind whose target is not known by name alone
	for _, b := range e.binds {
		at := e.lookupQuiet(b.Target)
		if at == nil {
			bound[ident.Canon(b.Inst.ModuleType)] = true
		} else if s, ok := e.model.DefinitionScope(at); ok {
			if def, ok := e.model.NestedDefinition(s, b.Inst.ModuleType); ok {
				used[def] = true
			}
		}
	}
	var walk func(s *sema.Scope, x ast.Node)
	walk = func(s *sema.Scope, x ast.Node) {
		ast.Inspect(x, func(x ast.Node) bool {
			switch x := x.(type) {
			case *ast.Bind:
				return false
			case *ast.Instantiation:
				if def, ok := e.model.NestedDefinition(s, x.ModuleType); ok {
					used[def] = true
				}
				return false
			case *ast.Container:
				if def, ok := e.model.NestedDefinition(s, x.Name); ok && def.Decl == ast.Decl(x) && bound[ident.Canon(x.Name)] {
					used[def] = true
				}
			}
			if inner, ok := e.model.ScopeOf(x); ok && inner != s {
				for _, d := range elementItems(x) {
					walk(inner, d)
				}
				return false
			}
			return true
		})
	}
	if scope, ok := e.model.DefinitionScope(root); ok {
		for _, d := range elementItems(root.Decl) {
			walk(scope, d)
		}
	}
}

// elementItems is the items of the design element or generate block x, or
// nothing for any other node with a scope: nothing in those is an instance of a
// module.
func elementItems(x ast.Node) []ast.Decl {
	switch x := x.(type) {
	case *ast.Container:
		return x.Body
	case *ast.GenerateBlock:
		return x.Body
	}
	return nil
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
	if len(path) < 2 || path[0] == "$root" || len(e.binds) > 0 {
		return false // a bind may add the name anywhere (LRM 23.11)
	}
	named, has := e.placesNamed(x.within, path, 0)
	return !has && !slices.ContainsFunc(x.around, func(n *Node) bool {
		if startOfPath(n, path[0]) == nil {
			return !named || !onlyPlaces(n, path[0])
		}
		return !e.hierarchyMissing(n)(path)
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
