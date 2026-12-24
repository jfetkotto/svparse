package elab

import (
	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/internal/ident"
	"github.com/jfetkotto/svparse/v2/sema"
)

// A member read through an interface ("b.id", "$bits(b.id)", "typedef b.id_t
// t") has the type the parameters of the interface instance there give it (LRM
// 25.3, 6.18). sema asks for that instance's environment when it meets such a
// name (sema.Env.Interface), which can be before the instance reading it has
// its ports bound, or its own interface instances made: a localparam may be
// computed from either. So the answer is worked out from the source when
// there is no node to take it from yet.

// lookAhead is what the look-ahead of a node worked out: the environments of
// the interface instances it declares that are not made (nil while one is
// being worked out), and, for an instance whose ports were never bound (one
// that instantiates itself, or one made by a look-ahead), those of the
// interface instances its ports are connected to, which freeze works out.
// shadows are the nodes, not part of the design, made for declared. Most
// nodes have none of it, so it is kept apart from Node.
type lookAhead struct {
	declared map[*sema.Symbol]*sema.Env
	ports    map[*sema.Symbol]*sema.Env
	shadows  []*Node
}

// aheadOf is m's lookAhead, made on first use.
func aheadOf(m *Node) *lookAhead {
	if m.ahead == nil {
		m.ahead = &lookAhead{}
	}
	return m.ahead
}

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
			if c.Kind == KindBlock && ident.SamePath(c.Name, name) && c.Env != nil {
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
	if m.frozen {
		if m.ahead == nil {
			return nil
		}
		return m.ahead.ports[sym]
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
		if ifc := e.namedInterface(m, x); ifc != nil && !ownInstance(m, ifc) {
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
		case ident.SamePath(c.Name, sym.Name):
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

// namedInterface is the interface instance the connection x of inst names, or
// one of them when it names an array or part of one. It checks nothing: binding
// the port does, and reports what is wrong.
func (e *elaborator) namedInterface(inst *Node, x ast.Expr) *Node {
	parent, sc := inst.Parent, inst.connScope
	x = unparen(x)
	if s, ok := x.(*ast.RangeSelect); ok {
		x = s.X
	}
	in, base, idx, _, ok, reached := e.interfaceRef(parent, sc, inst, x)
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
	if m.ahead != nil {
		if env, ok := m.ahead.declared[sym]; ok {
			return env // nil while it is being worked out: it depends on itself
		}
	}
	if m.frozen {
		return nil // freeze worked out every one there is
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
	ahead := aheadOf(m)
	if ahead.declared == nil {
		ahead.declared = map[*sema.Symbol]*sema.Env{}
	}
	ahead.declared[sym] = nil
	shadow := &Node{Kind: KindInstance, Name: sym.Name, Parent: m, Def: def, Scope: scope, Decl: sym.Decl, connScope: m.Scope}
	ahead.shadows = append(ahead.shadows, shadow)
	e.quietly(func() {
		e.resolveParams(shadow, scope, e.overridesOf(m, m.Scope, def, scope, inst))
	})
	ahead.declared[sym] = shadow.Env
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
// problems (emit drops what is reported while looking is above 0).
func (e *elaborator) quietly(f func()) {
	e.looking++
	defer func() { e.looking-- }()
	f()
}

// freeze works out everything the look-ahead of a node of d could still be
// asked once the design is built, and marks each node frozen, so that what
// asks later only reads. The assignment checks and the lint rules bind with
// these environments on several goroutines at once, and a fork made by
// sema.EnvForks forks the environment its Interface returns, not the work of
// finding it: a look-ahead that ran then would write the elaborator, the nodes
// and the environments of the design from all of them (AGENTS.md, Concurrent
// Model). It runs once the tree and its hierarchy lookups are final, so each
// answer is the one a later ask would have worked out.
//
// setHierarchy, which walks the whole design just before, passes each node
// to note, which freezes at once the nodes with nothing to work out (nearly
// all of them); freeze then does the rest. A design can have hundreds of
// thousands of nodes, and a walk of them all costs more than what is done.
func (e *elaborator) freeze(d *Design, f *freezer) {
	for _, n := range f.pending {
		f.node(n)
	}
	for _, u := range d.Unrooted {
		u.Walk(func(n *Node) bool {
			f.node(n)
			return true
		})
	}
	for _, n := range f.thaw {
		f.again(n)
	}
}

// note freezes n if its look-ahead has nothing to work out, and otherwise
// keeps it for freeze. A node that arrives frozen was taken over from an
// earlier design, and so were the nodes its look-ahead made, which found what
// their ports are connected to in that design: the ports of the instances
// around them now are connected to this one's (commitTakeovers), so those are
// worked out again. When the context ended, commitTakeovers left the earlier
// design whole, and it is not consumed.
func (f *freezer) note(n *Node) {
	if n.frozen {
		if n.ahead != nil && len(n.ahead.shadows) > 0 && f.e.prevD != nil && f.e.prevD.consumed {
			f.thaw = append(f.thaw, n)
		}
		return
	}
	if n.ahead == nil && (n.Scope == nil || len(f.ifcsOf(n)) == 0 && !portsUnbound(n)) {
		n.frozen = true
		return
	}
	f.pending = append(f.pending, n)
}

// portsUnbound reports whether n is an instance whose ports were never bound,
// whose look-ahead finds what they are connected to (portInterfaceEnv).
func portsUnbound(n *Node) bool {
	_, ok := n.Decl.(*ast.Instance)
	return ok && n.Ports == nil && n.Parent != nil && n.connScope != nil && n.Parent.Env != nil
}

// freezer is what freeze keeps while the design is walked: the instances of
// an interface each scope declares, which every node of the scope shares,
// those of the scope it met last, which is most often the next one's too, and
// the nodes with something to work out.
type freezer struct {
	e        *elaborator
	ifcs     map[*sema.Scope][]*sema.Symbol
	last     *sema.Scope
	lastIfcs []*sema.Symbol
	pending  []*Node
	thaw     []*Node
}

// again works out once more what the nodes m's look-ahead made found through
// their ports, outer ones before those inside them, whose ports are connected
// through the outer ones'. Each gets a new lookAhead, so that the map the
// earlier design handed out is never written.
func (f *freezer) again(m *Node) {
	for _, s := range m.ahead.shadows {
		if s.ahead == nil {
			continue
		}
		if s.ahead.ports != nil {
			a := *s.ahead
			a.ports = nil
			s.ahead = &a
			s.frozen = false
			f.node(s)
		}
		f.again(s)
	}
}

// node works out the answers of m's look-ahead that are not there yet, those
// instanceInterfaceEnv and portInterfaceEnv would work out on the spot, and
// then marks m frozen. The nodes m's look-aheads made, during the build and
// here, are frozen too: their environments are what was handed out. Each is
// an instance of an interface none of the nodes above it is, so this goes no
// deeper than interfaces are nested.
func (f *freezer) node(m *Node) {
	if m.frozen {
		return // taken over from an earlier design, which froze it
	}
	if m.Scope != nil {
		e := f.e
		if ifcs := f.ifcsOf(m); len(ifcs) > 0 {
			made := map[any]bool{}
			for _, c := range m.Children {
				if isInterfaceInstance(c) {
					made[c.Decl] = true
				}
			}
			for _, sym := range ifcs {
				if !made[sym.Decl] {
					e.instanceInterfaceEnv(m, sym)
				}
			}
		}
		if portsUnbound(m) {
			for _, sym := range portSymbols(m.Scope) {
				if env := e.portInterfaceEnv(m, sym); env != nil {
					ahead := aheadOf(m)
					if ahead.ports == nil {
						ahead.ports = map[*sema.Symbol]*sema.Env{}
					}
					ahead.ports[sym] = env
				}
			}
		}
	}
	m.frozen = true
	if m.ahead != nil {
		for _, s := range m.ahead.shadows {
			f.node(s)
		}
	}
}

// ifcsOf lists the instances of an interface that m's scope declares.
func (f *freezer) ifcsOf(m *Node) []*sema.Symbol {
	if m.Scope == f.last {
		return f.lastIfcs
	}
	out, ok := f.ifcs[m.Scope]
	if !ok {
		out = f.e.interfaceInstancesOf(m)
		f.ifcs[m.Scope] = out
	}
	f.last, f.lastIfcs = m.Scope, out
	return out
}

// interfaceInstancesOf lists the instances of an interface that m's scope
// declares, in its body or a generate region of it.
func (e *elaborator) interfaceInstancesOf(m *Node) []*sema.Symbol {
	ifc := map[any]bool{}
	var find func(decls []ast.Decl)
	find = func(decls []ast.Decl) {
		for _, d := range decls {
			switch d := d.(type) {
			case *ast.Instantiation:
				if def, ok := e.comp.Lookup(d.ModuleType); ok && def.Kind == sema.DefInterface {
					for i := range d.Instances {
						ifc[&d.Instances[i]] = true
					}
				}
			case *ast.GenerateRegion:
				find(d.Body)
			}
		}
	}
	find(nodeBody(m))
	if len(ifc) == 0 {
		return nil
	}
	var out []*sema.Symbol
	for _, sym := range m.Scope.Symbols() {
		if sym.Kind == sema.SymInstance && ifc[sym.Decl] {
			out = append(out, sym)
		}
	}
	return out
}
