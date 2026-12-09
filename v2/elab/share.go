package elab

import (
	"hash/maphash"
	"slices"

	"github.com/jfetkotto/svparse/v2/sema"
)

// Sharing the body of an instance.
//
// What an instance contains below itself (the parameters it evaluates, the
// generate blocks it selects or loops over, the instances it makes and how it
// connects them) follows from its definition and the values its parameters were
// given: LRM 23.10 lets a parameter be set only from outside, and nothing else
// reaches into a body when it is built. A design of many cores, tiles or lanes
// instantiates the same few definitions with the same few sets of values over
// and over, so the first of them is built and the rest are copied from it.
//
// What stays with the instance and is never copied: its name, parent,
// declaration, port connections (written in the parent, and checked against the
// parent's scope), its genvars inherited from the loops around it and its
// diagnostics about those. The copy is a full set of nodes with their own
// environments, so a consumer sees the design it would have seen if every
// instance had been built from scratch (Options.DisableSharing builds it that
// way, and the tests require the two to be identical).
//
// A body is not copied when it could differ with where it sits:
//   - a defparam from above reaches it (len(forwarded) > 0);
//   - it, or something in it, is an interface or has an interface port, whose
//     connections are pointers to other nodes (see interfaces.go);
//   - building it met recursion, the depth limit, the instance limit or a stop,
//     which depend on the ancestors and on how much has been built (see
//     elaborator.events);
//   - its copy would meet the depth or instance limit, or would instantiate a
//     definition that an ancestor of the copy is already an instance of with the
//     same parameters (recursion shows only from there).
//
// Those are built the long way.

// templateKey finds the templates of one definition whose inputs hash alike.
type templateKey struct {
	def *sema.Definition
	h   uint64
}

// typeID says which type: its text, and a hash of what it is made of, since two
// types of one name can differ and two of different names can be the same.
type typeID struct {
	text string
	fp   uint64
}

func identify(t sema.Type) *typeID { return &typeID{t.String(), sema.Fingerprint(t)} }

// inputEntry is what one parameter is given from outside.
type inputEntry struct {
	overridden bool
	c          *sema.Const // the evaluated override
	typ        *typeID     // an overriding type
	valueType  *typeID     // the type an untyped parameter takes from its override
}

// inputsOf lists what the instance is given, in the parameters' order.
func inputsOf(in *paramInputs) []inputEntry {
	out := make([]inputEntry, len(in.syms))
	for i, sym := range in.syms {
		x := &out[i]
		x.overridden = in.overridden[sym]
		if c, ok := in.params[sym]; ok {
			x.c = &c
		}
		if t, ok := in.typeOverrides[sym]; ok {
			if sym.Kind == sema.SymTypeParam {
				x.typ = identify(t)
			} else {
				x.valueType = identify(t)
			}
		}
	}
	return out
}

var hashSeed = maphash.MakeSeed()

func hashInputs(def *sema.Definition, xs []inputEntry) templateKey {
	var h maphash.Hash
	h.SetSeed(hashSeed)
	word := func(v uint64) {
		var b [8]byte
		for i := range b {
			b[i] = byte(v >> (8 * i))
		}
		h.Write(b[:])
	}
	for _, x := range xs {
		switch {
		case x.c != nil:
			word(x.c.Hash())
		case x.typ != nil:
			word(x.typ.fp)
		case x.valueType != nil:
			word(x.valueType.fp ^ 1)
		default:
			word(0)
		}
		if x.overridden {
			word(1)
		}
	}
	return templateKey{def, h.Sum64()}
}

func sameID(a, b *typeID) bool {
	return a == nil && b == nil || a != nil && b != nil && *a == *b
}

// sameInputs is exact: the hash only finds the candidates.
func sameInputs(a, b []inputEntry) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		x, y := &a[i], &b[i]
		if x.overridden != y.overridden || !sameID(x.typ, y.typ) || !sameID(x.valueType, y.valueType) || (x.c == nil) != (y.c == nil) {
			return false
		}
		if x.c != nil && !x.c.Identical(*y.c) {
			return false
		}
	}
	return true
}

// template is a body to copy. It starts as the first instance built (live), and
// becomes a snapshot of it (root) when a second instance wants it, so that a
// definition instantiated once costs nothing.
type template struct {
	inputs []inputEntry
	live   *Node
	dead   bool
	// root is the snapshot: the instance as the body left it, and the nodes
	// below.
	root   *Node
	size   int                 // nodes below the root
	height int                 // levels below the root
	sigs   map[string]struct{} // signatures of the instances below the root
}

// templateFor finds a template for an instance of def given in, that can be
// used for n, which has depth ancestors; nil if there is none.
func (e *elaborator) templateFor(def *sema.Definition, in *paramInputs, n *Node, depth int) *template {
	if e.opts.DisableSharing || def.Kind == sema.DefInterface || e.noShare[def] {
		return nil
	}
	inputs := inputsOf(in)
	for _, t := range e.templates[hashInputs(def, inputs)] {
		if t.dead || !sameInputs(t.inputs, inputs) {
			continue
		}
		if t.root == nil && !e.snapshot(t) {
			continue
		}
		if e.fits(t, n, depth) {
			return t
		}
		return nil // built where it is, which says what happens there
	}
	return nil
}

// fits reports whether a copy of t at n, with depth ancestors, is what building
// it there would give: the limits are not met and no ancestor is the same
// instance as one below.
func (e *elaborator) fits(t *template, n *Node, depth int) bool {
	if e.cancelled() || depth+t.height >= e.opts.MaxDepth || e.count+t.size > e.opts.MaxInstances {
		return false
	}
	for p := n.Parent; p != nil; p = p.Parent {
		if p.Kind == KindInstance {
			if _, clash := t.sigs[p.sig]; clash {
				return false
			}
		}
	}
	return true
}

// useTemplate gives n the parameters and environment that building them would.
func (e *elaborator) useTemplate(n *Node, t *template) {
	n.Env = e.newEnv(t.root.Env.Params, nil, t.root.Env.Types)
	n.Env.Interface = e.interfaceLookup(n)
	if n.Parent != nil {
		n.Env.Vars = copyVars(n.Parent.Env)
	}
	n.Params = t.root.Params
	n.sig = t.root.sig
}

// dropTemplate stops t being used.
func (e *elaborator) dropTemplate(t *template) { t.dead = true }

// keepTemplate offers n, a body just built the long way, for reuse, unless it
// met something that depends on where it is or is of a kind that is not shared.
func (e *elaborator) keepTemplate(n *Node, in *paramInputs, startEvents int) {
	if e.opts.DisableSharing || e.noShare[n.Def] || n.Def.Kind == sema.DefInterface || e.events != startEvents || e.stop || n.Env == nil || n.Scope == nil {
		return
	}
	if hasInterfacePort(n) {
		if e.noShare == nil {
			e.noShare = map[*sema.Definition]bool{}
		}
		e.noShare[n.Def] = true
		return
	}
	inputs := inputsOf(in)
	key := hashInputs(n.Def, inputs)
	for _, t := range e.templates[key] {
		if sameInputs(t.inputs, inputs) {
			return // one is there, which this was not made from: it did not fit here
		}
	}
	if e.templates == nil {
		e.templates = map[templateKey][]*template{}
	}
	e.templates[key] = append(e.templates[key], &template{inputs: inputs, live: n})
}

// hasInterfacePort reports whether the instance n has a port that is an
// interface, or an array of them, however it is connected.
func hasInterfacePort(n *Node) bool {
	for i := range n.Ports {
		b := &n.Ports[i]
		if b.Interface != nil || len(b.Elements) > 0 || b.Failed {
			return true
		}
		if b.PortType != nil {
			if _, ok := sema.Resolve(b.PortType).(*sema.VirtualInterface); ok || interfaceArrayType(b.PortType) != nil {
				return true
			}
		}
	}
	return false
}

// varsAdded is what a generate block's environment sets on top of the genvars
// it inherits from its parent's.
func varsAdded(parent, env *sema.Env) []loopVar {
	var out []loopVar
	for sym, v := range env.Vars {
		if pv, ok := parent.Vars[sym]; !ok || !pv.Identical(v) {
			out = append(out, loopVar{sym, v})
		}
	}
	return out
}

// snapshot turns the live body of t into a root to copy from. It reports false,
// and marks t unusable, if the body holds anything that points at another node.
func (e *elaborator) snapshot(t *template) bool {
	live := t.live
	t.live = nil
	sigs := map[string]struct{}{}
	size, height := 0, 0
	ok := true
	var copyNode func(src, parent *Node, level int) *Node
	copyNode = func(src, parent *Node, level int) *Node {
		if isInterfaceInstance(src) || src.declared != nil || (src.Kind == KindInstance && hasInterfacePort(src)) {
			ok = false
			return nil
		}
		c := &Node{
			Kind: src.Kind, Name: src.Name, Index: src.Index, HasIndex: src.HasIndex, Parent: parent,
			Def: src.Def, ModuleName: src.ModuleName, Overrides: src.Overrides, Scope: src.Scope,
			Params: src.Params, Ports: src.Ports, Decl: src.Decl,
			ImplicitNets: slices.Clone(src.ImplicitNets), defparams: slices.Clip(src.defparams),
			connScope: src.connScope, sig: src.sig,
		}
		if src.Env != nil {
			c.Env = &sema.Env{Params: src.Env.Params, Types: src.Env.Types}
		}
		if parent != nil {
			size++
			height = max(height, level)
			if src.Kind == KindInstance {
				sigs[src.sig] = struct{}{}
			}
			if src.Kind == KindBlock && src.Env != nil && src.Parent != nil && src.Parent.Env != nil {
				c.delta = varsAdded(src.Parent.Env, src.Env)
			}
		}
		c.Children = make([]*Node, 0, len(src.Children))
		for _, ch := range src.Children {
			cc := copyNode(ch, c, level+1)
			if !ok {
				return nil
			}
			c.Children = append(c.Children, cc)
		}
		return c
	}
	root := copyNode(live, nil, 0)
	if !ok {
		t.dead = true
		return false
	}
	t.root, t.size, t.height, t.sigs = root, size, height, sigs
	return true
}

// cloneBelow gives n, an instance whose parameters and ports are set, the nodes
// that t's body made below its root, as building them would have.
func (e *elaborator) cloneBelow(n *Node, t *template) {
	e.shared++
	e.count += t.size
	n.ImplicitNets = slices.Clone(t.root.ImplicitNets)
	n.defparams = append(n.defparams, t.root.defparams...)
	n.Children = make([]*Node, 0, len(t.root.Children))
	for _, c := range t.root.Children {
		e.cloneNode(c, n)
	}
}

// cloneNode makes a copy of src, a node of a template, as a child of parent, and
// of everything below it. The copy has the environment that elaborating it
// where it is would give: its own, since an Env is not safe to share, with the
// parameters and types of the template (never changed once built) and the
// genvars of its parent and of its own loop.
func (e *elaborator) cloneNode(src, parent *Node) {
	c := &Node{
		Kind: src.Kind, Name: src.Name, Index: src.Index, HasIndex: src.HasIndex, Parent: parent,
		Def: src.Def, ModuleName: src.ModuleName, Overrides: src.Overrides, Scope: src.Scope,
		Params: src.Params, Ports: src.Ports, Decl: src.Decl,
		ImplicitNets: slices.Clone(src.ImplicitNets), defparams: slices.Clip(src.defparams),
		connScope: src.connScope, sig: src.sig,
	}
	parent.Children = append(parent.Children, c)
	if src.Env != nil {
		env := &sema.Env{Params: src.Env.Params, Types: src.Env.Types, MaxSteps: e.opts.MaxSteps}
		if src.Kind == KindBlock {
			if base := parent.Env.Vars; len(base)+len(src.delta) > 0 {
				env.Vars = make(map[*sema.Symbol]sema.Const, len(base)+len(src.delta))
				for k, v := range base {
					env.Vars[k] = v
				}
				for _, lv := range src.delta {
					env.Vars[lv.sym] = lv.val
				}
			}
			env.Instance = instanceEnv(parent.Env)
		} else {
			env.Vars = copyVars(parent.Env)
		}
		env.Interface = e.interfaceLookup(c)
		c.Env = env
	}
	if len(src.Children) > 0 {
		c.Children = make([]*Node, 0, len(src.Children))
		for _, ch := range src.Children {
			e.cloneNode(ch, c)
		}
	}
}
