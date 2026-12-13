package elab

import (
	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
	"github.com/jfetkotto/svparse/v2/sema"
)

// A member read through an interface ("b.id", "$bits(b.id)", "typedef b.id_t
// t") has the type the parameters of the interface instance there give it (LRM
// 25.3, 6.18). sema asks for that instance's environment when it meets such a
// name (sema.Env.Interface), which can be before the instance reading it has
// its ports bound, or its own interface instances made: a localparam may be
// computed from either. So the answer is worked out from the source when
// there is no node to take it from yet.

// maxLookAhead bounds how many interface instances can be looked into ahead
// of one another. A real design needs one or two; an interface that computes a
// parameter from an instance of itself would never stop.
const maxLookAhead = 8

// interfaceLookup is sema.Env.Interface for the environment of n.
func (e *elaborator) interfaceLookup(n *Node) func(*sema.Symbol) *sema.Env {
	return func(sym *sema.Symbol) *sema.Env {
		for _, m := range interfaceScopes(n) {
			if m.Scope != sym.Scope {
				continue
			}
			if e.looking >= maxLookAhead {
				return nil
			}
			switch sym.Kind {
			case sema.SymPort:
				return e.portInterfaceEnv(m, sym)
			case sema.SymInstance:
				return e.instanceInterfaceEnv(m, sym)
			}
		}
		return nil
	}
}

// blockLookup is sema.Env.Block for the environment of n.
func blockLookup(n *Node) func(string) (*sema.Env, *sema.Scope) {
	return func(name string) (*sema.Env, *sema.Scope) {
		for _, c := range n.Children {
			if c.Kind == KindBlock && c.Name == name && c.Env != nil {
				return c.Env, c.Scope
			}
		}
		return nil, nil
	}
}

// portInterfaceEnv is the environment of the interface instance connected to
// the interface port sym of the instance m, the first element's for an array
// (the elements of one instance array share their parameters), or nil.
func (e *elaborator) portInterfaceEnv(m *Node, sym *sema.Symbol) *sema.Env {
	for i := range m.Ports {
		if b := &m.Ports[i]; b.Port == sym {
			ifc := b.Interface
			if ifc == nil && len(b.Elements) > 0 {
				ifc = b.Elements[0].Interface
			}
			if ifc == nil {
				return nil
			}
			return ifc.Env
		}
	}
	// The ports are not bound yet: find what the connection names.
	in, ok := m.Decl.(*ast.Instance)
	if !ok || m.Ports != nil || m.Parent == nil || m.connScope == nil || m.Parent.Env == nil {
		return nil
	}
	x := connectionOf(in, portSymbols(m.Scope), sym)
	if x == nil {
		return nil
	}
	var env *sema.Env
	e.quietly(func() {
		if ifc := e.namedInterface(m.Parent, m.connScope, x); ifc != nil {
			env = ifc.Env
		}
	})
	return env
}

// connectionOf is what the instantiation in connects to the port sym: by name,
// by position, ".name" or ".*".
func connectionOf(in *ast.Instance, ports []*sema.Symbol, sym *sema.Symbol) ast.Expr {
	named := func() ast.Expr {
		id := &ast.Ident{Name: sym.Name}
		id.SetPos(in.Pos())
		return id
	}
	pos, wildcard := 0, false
	for i := range in.Connections {
		switch c := &in.Connections[i]; {
		case c.Wildcard:
			wildcard = true
		case c.Name == "":
			if pos < len(ports) && ports[pos] == sym {
				return c.ConnExpr
			}
			pos++
		case c.Name == sym.Name:
			if c.Implicit {
				return named()
			}
			return c.ConnExpr
		}
	}
	if wildcard {
		return named()
	}
	return nil
}

// namedInterface is the interface instance a connection written in parent
// names, or one of them when it names an array or part of one. It checks
// nothing: binding the port does, and reports what is wrong.
func (e *elaborator) namedInterface(parent *Node, sc *sema.Scope, x ast.Expr) *Node {
	x = unparen(x)
	if s, ok := x.(*ast.RangeSelect); ok {
		x = s.X
	}
	in, base, idx, _, ok, reached := e.interfaceRef(parent, sc, x)
	if !ok || !reached {
		return nil
	}
	at, ok := e.evalIndices(parent, sc, base, idx)
	if !ok {
		return nil
	}
	if ifc := e.siblingInterface(in, indexedName(base, at)); ifc != nil {
		return ifc
	}
	arr := findInterfaceArray(in, base)
	if arr == nil {
		return nil
	}
	dims, ok := e.arrayIndexes(arr)
	if !ok || len(at) >= len(dims) {
		return nil
	}
	names := elementNames(indexedName(base, at), dims[len(at):])
	if len(names) == 0 {
		return nil
	}
	return arr.elem(names[0])
}

// instanceInterfaceEnv is the environment of the interface instance that m
// declares as sym, or nil if sym is not one.
func (e *elaborator) instanceInterfaceEnv(m *Node, sym *sema.Symbol) *sema.Env {
	for _, c := range m.Children {
		if c.Decl == sym.Decl && isInterfaceInstance(c) {
			return c.Env
		}
	}
	// Not made yet. Its parameters alone are worked out, on a node that is
	// not part of the design.
	if env, ok := m.declared[sym]; ok {
		return env // nil while it is being worked out: it depends on itself
	}
	inst := instantiationOf(nodeBody(m), sym.Decl)
	if inst == nil {
		return nil
	}
	def, ok := e.lookup(inst.ModuleType)
	if !ok || def.Kind != sema.DefInterface {
		return nil
	}
	for p := m; p != nil; p = p.Parent {
		if p.Def == def {
			return nil // inside itself: elaboration deals with that
		}
	}
	scope, ok := e.model.DefinitionScope(def)
	if !ok {
		return nil
	}
	if m.declared == nil {
		m.declared = map[*sema.Symbol]*sema.Env{}
	}
	m.declared[sym] = nil
	shadow := &Node{Kind: KindInstance, Name: sym.Name, Parent: m, Def: def, Scope: scope, Decl: sym.Decl, connScope: m.Scope}
	e.quietly(func() {
		e.resolveParams(shadow, scope, e.overridesOf(m, m.Scope, def, scope, inst))
	})
	m.declared[sym] = shadow.Env
	return shadow.Env
}

// instantiationOf finds the statement that declares the instance decl.
func instantiationOf(decls []ast.Decl, decl any) *ast.Instantiation {
	for _, d := range decls {
		switch d := d.(type) {
		case *ast.Instantiation:
			for i := range d.Instances {
				if any(&d.Instances[i]) == decl {
					return d
				}
			}
		case *ast.GenerateRegion:
			if found := instantiationOf(d.Body, decl); found != nil {
				return found
			}
		}
	}
	return nil
}

// quietly looks ahead: it runs f and drops what it reports, since f works
// something out before the pass over the same source that reports its
// problems.
func (e *elaborator) quietly(f func()) {
	saved := e.set
	e.set = diag.Set{}
	e.looking++
	defer func() { e.set, e.looking = saved, e.looking-1 }()
	f()
}
