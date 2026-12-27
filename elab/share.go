package elab

import (
	"hash/maphash"
	"slices"

	"github.com/jfetkotto/svparse/v2/internal/ident"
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
//   - an interface port of it is not connected to an interface instance, or one
//     it is connected to has interface ports of its own (see below);
//   - building it met recursion, the depth limit, the instance limit or a stop,
//     which depend on the ancestors and on how much has been built (see
//     elaborator.events);
//   - its copy would meet the depth or instance limit, or would instantiate a
//     definition that an ancestor of the copy is already an instance of with the
//     same parameters (recursion shows only from there).
//
// Those are built the long way.
//
// Interface ports (LRM 25) make the body depend on what is connected: a member
// read through the port ("b.id", "$bits(b.data)") has the type that the
// parameters of the connected interface instance give it, and the children of
// the body are connected to that instance by a pointer. So a definition with an
// interface port is looked up once its ports are connected, and a template is
// used for an instance only if each interface port is connected to an instance
// of the same interface, given the same parameters (the same overrides, which is
// all that the instance's environment holds), through the same modport, with the
// same pattern of ports connected to the one instance. A copy then points at
// the interface instances its own ports are connected to, and at its own copies
// of the interface instances the body declares.

// A module declared inside another reads the parameters of the instance around
// it (LRM 23.4), so what it is given is that too: its template serves the
// instances whose outer instance has the same values (see elaborator.outerID).

// templateKey finds the templates of one definition whose inputs hash alike.
// outer is outerID, which is exact.
type templateKey struct {
	def   *sema.Definition
	h     uint64
	outer int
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

func hashInputs(def *sema.Definition, xs []inputEntry, outer int) templateKey {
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
	return templateKey{def, h.Sum64(), outer}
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
	root *Node
	// uses is how the ports of the interface were connected, for a definition
	// with interface ports; nil for any other.
	uses   *ifaceUses
	defs   map[*sema.Definition]struct{} // the definitions of the instances in the body
	ifaces bool                          // the body holds interface instances or connects to them
	size   int                           // nodes below the root
	height int                           // levels below the root
	sigs   map[string]struct{}           // signatures of the instances below the root
}

// templateFor finds a template for an instance of def given in, that can be
// used for n, which has depth ancestors; nil if there is none.
func (e *elaborator) templateFor(def *sema.Definition, in *paramInputs, n *Node, depth int) *template {
	if e.opts.DisableSharing || def.Kind == sema.DefInterface || e.ifaceDefs[def] {
		return nil
	}
	inputs := inputsOf(in)
	for _, t := range e.templates[hashInputs(def, inputs, e.outerID(n))] {
		if t.dead || t.uses != nil || !sameInputs(t.inputs, inputs) {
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
	n.Env.Interface, n.Env.Block, n.Env.Definition = e.interfaceLookup(n), blockLookup(n), n.Def
	n.Env.Named = e.namedFn
	n.Env.Outer = outerEnv(n)
	if n.Parent != nil {
		n.Env.Genvars = inheritedVars(n.Parent.Env, n.Def)
	}
	n.Params = t.root.Params
	n.sig = t.root.sig
}

// dropTemplate stops t being used.
func (e *elaborator) dropTemplate(t *template) { t.dead = true }

// keepTemplate offers n, a body just built the long way, for reuse, unless it
// met something that depends on where it is or is of a kind that is not shared.
// uses is how its interface ports were connected, if they were looked at.
func (e *elaborator) keepTemplate(n *Node, in *paramInputs, startEvents int, uses *ifaceUses) {
	if e.opts.DisableSharing || n.Def.Kind == sema.DefInterface || e.events != startEvents || e.stop || n.Env == nil || n.Scope == nil {
		return
	}
	if uses == nil && hasInterfacePort(n) {
		e.markInterfaceDef(n.Def)
		uses = interfaceUsesOf(n)
	}
	if e.ifaceDefs[n.Def] && uses == nil {
		return // not connected the way a copy could follow
	}
	inputs := inputsOf(in)
	key := hashInputs(n.Def, inputs, e.outerID(n))
	if uses != nil {
		key = uses.mix(key)
	}
	for _, t := range e.templates[key] {
		if sameInputs(t.inputs, inputs) && sameUses(t.uses, uses) {
			return // one is there, which this was not made from: it did not fit here
		}
	}
	if e.templates == nil {
		e.templates = map[templateKey][]*template{}
	}
	e.templates[key] = append(e.templates[key], &template{inputs: inputs, live: n, uses: uses})
}

func (e *elaborator) markInterfaceDef(def *sema.Definition) {
	if e.ifaceDefs == nil {
		e.ifaceDefs = map[*sema.Definition]bool{}
	}
	e.ifaceDefs[def] = true
}

// templateForInterfaces is templateFor for a definition with interface ports,
// which n has connected: the template must have been connected the same way. It
// also returns how n is connected, nil if it is not in a way a copy can follow.
func (e *elaborator) templateForInterfaces(def *sema.Definition, in *paramInputs, n *Node, depth int) (*template, *ifaceUses) {
	uses := interfaceUsesOf(n)
	if uses == nil {
		return nil, nil
	}
	inputs := inputsOf(in)
	for _, t := range e.templates[uses.mix(hashInputs(def, inputs, e.outerID(n)))] {
		if t.dead || !sameInputs(t.inputs, inputs) || !sameUses(t.uses, uses) {
			continue
		}
		if t.root == nil && !e.snapshot(t) {
			continue
		}
		if t.root.sig == n.sig && e.fits(t, n, depth) {
			return t, uses
		}
		return nil, uses // built where it is, which says what happens there
	}
	return nil, uses
}

// ifaceUse is one interface connection of an instance: the port, or the element
// of a port that is an array, and the instance it is connected to.
type ifaceUse struct {
	port    int    // in the instance's ports
	elem    string // the element of an array port
	def     *sema.Definition
	modport string
	env     *sema.Env // of the interface instance
	sig     string    // of the interface instance, to find candidates by
	alias   int       // the first connection to the same instance
}

// ifaceUses is every interface connection of an instance, in port order, and
// the instances they name.
type ifaceUses struct {
	list    []ifaceUse
	targets []*Node
}

// interfaceUsesOf reads how n's interface ports are connected; nil if one is
// not connected to an interface instance (that was reported already), or one it
// is connected to has interface ports of its own, whose parameters would depend
// on what that is connected to.
func interfaceUsesOf(n *Node) *ifaceUses {
	u := &ifaceUses{}
	add := func(port int, elem, modport string, ifc *Node) bool {
		if ifc == nil || ifc.Env == nil || ifc.Def == nil || hasInterfacePort(ifc) {
			return false
		}
		alias := len(u.list)
		for i, t := range u.targets {
			if t == ifc {
				alias = i
				break
			}
		}
		u.list = append(u.list, ifaceUse{port, elem, ifc.Def, modport, ifc.Env, ifc.sig, alias})
		u.targets = append(u.targets, ifc)
		return true
	}
	for i := range n.Ports {
		b := &n.Ports[i]
		switch {
		case b.Failed:
			return nil
		case b.Interface != nil:
			if !add(i, "", b.Modport, b.Interface) {
				return nil
			}
		case len(b.Elements) > 0:
			for _, el := range b.Elements {
				if !add(i, el.Name, b.Modport, el.Interface) {
					return nil
				}
			}
		case b.PortType != nil:
			if _, ok := sema.Resolve(b.PortType).(*sema.VirtualInterface); ok || interfaceArrayType(b.PortType) != nil {
				return nil // not connected
			}
		}
	}
	return u
}

// mix folds the connections into the key of the template.
func (u *ifaceUses) mix(k templateKey) templateKey {
	var h maphash.Hash
	h.SetSeed(hashSeed)
	var b [8]byte
	for i := range b {
		b[i] = byte(k.h >> (8 * i))
	}
	h.Write(b[:])
	for _, x := range u.list {
		h.WriteString(x.sig)
		h.WriteString(x.modport)
		h.WriteString(x.elem)
	}
	return templateKey{k.def, h.Sum64(), k.outer}
}

func sameUses(a, b *ifaceUses) bool {
	if a == nil || b == nil {
		return a == b
	}
	if len(a.list) != len(b.list) {
		return false
	}
	for i := range a.list {
		x, y := &a.list[i], &b.list[i]
		if x.port != y.port || x.elem != y.elem || x.def != y.def || x.modport != y.modport || x.alias != y.alias || !sameEnv(x.env, y.env) || !sameNested(a.targets[i], b.targets[i]) {
			return false
		}
	}
	return true
}

// sameNested is whether the interface instances and generate blocks inside two
// instances of one interface read the same. A module reads their parameters through a port
// ("p.i.W"), and a defparam or an edit to their definition can change them
// while the outer parameters stay equal (LRM 23.10.1).
func sameNested(a, b *Node) bool {
	if a == b {
		return true
	}
	x, y := nestedIn(a), nestedIn(b)
	if len(x) != len(y) {
		return false
	}
	for i, p := range x {
		q := y[i]
		if !ident.SamePath(p.Name, q.Name) || p.Def != q.Def || (p.Env == nil) != (q.Env == nil) {
			return false
		}
		if p.Env != nil && !sameEnv(p.Env, q.Env) || !sameNested(p, q) {
			return false
		}
	}
	return true
}

// withNested lists each interface instance of targets followed by those inside
// it: a body may connect to any of them ("p.i"), so a copy of it has to be
// moved to the matching one. The lists of targets that sameUses accepts match
// one to one.
func withNested(targets []*Node) []*Node {
	var out []*Node
	var add func(n *Node)
	add = func(n *Node) {
		out = append(out, n)
		for _, c := range nestedIn(n) {
			add(c)
		}
	}
	for _, t := range targets {
		add(t)
	}
	return out
}

// nestedIn lists the interface instances and generate blocks directly in n.
func nestedIn(n *Node) []*Node {
	var out []*Node
	for _, c := range n.Children {
		if c.Kind == KindBlock || isInterfaceInstance(c) {
			out = append(out, c)
		}
	}
	return out
}

// sameEnv is whether two instances of one interface read the same: their
// parameters are the same overrides and their type parameters the same types.
func sameEnv(a, b *sema.Env) bool {
	if a == b {
		return true
	}
	if len(a.Params) != len(b.Params) || len(a.Types) != len(b.Types) {
		return false
	}
	for k, v := range a.Params {
		if w, ok := b.Params[k]; !ok || !v.Identical(w) {
			return false
		}
	}
	for k, t := range a.Types {
		if u, ok := b.Types[k]; !ok || *identify(t) != *identify(u) {
			return false
		}
	}
	return true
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
	for sym, v := range env.Genvars.All() {
		if pv, ok := parent.Genvars.Lookup(sym); !ok || !pv.Identical(v) {
			out = append(out, loopVar{sym, v})
		}
	}
	return out
}

// snapshot turns the live body of t into a root to copy from. It reports false,
// and marks t unusable, if the body points at a node that is neither one of its
// own nor one its ports are connected to.
func (e *elaborator) snapshot(t *template) bool {
	live := t.live
	t.live = nil
	sigs := map[string]struct{}{}
	size, height := 0, 0
	ok := true
	type fix struct{ c, src *Node }
	var fixes []fix
	orig := map[*Node]*Node{} // live node to its snapshot
	var keys Keyer
	defs := map[*sema.Definition]struct{}{}
	var above *sema.Genvars // the genvars the root inherits
	if live.Parent != nil && live.Parent.Env != nil {
		above = live.Parent.Env.Genvars
	}
	var copyNode func(src, parent *Node, level int) *Node
	copyNode = func(src, parent *Node, level int) *Node {
		c := &Node{
			Kind: src.Kind, Name: src.Name, Index: src.Index, HasIndex: src.HasIndex, Parent: parent,
			Def: src.Def, ModuleName: src.ModuleName, Overrides: src.Overrides, Scope: src.Scope,
			Params: src.Params, Ports: src.Ports, Decl: src.Decl,
			ImplicitNets: slices.Clone(src.ImplicitNets), defparams: slices.Clip(src.defparams),
			connScope: src.connScope, sig: src.sig, ri: src.ri,
		}
		if src.Env != nil {
			c.Env = &sema.Env{Params: src.Env.Params, Types: src.Env.Types, Unset: src.Env.Unset, Texts: src.Env.Texts}
		}
		orig[src] = c
		if src.Def != nil {
			defs[src.Def] = struct{}{}
		}
		if parent != nil && src.Env != nil && src.Scope != nil && !ownsOuterVar(src, above) {
			c.key, c.keyed = keys.compute(src), true
		}
		if parent != nil && (isInterfaceInstance(src) || refsInterface(src.Ports)) {
			t.ifaces = true
		}
		if parent != nil && refsInterface(src.Ports) {
			c.refsIfc = true
			fixes = append(fixes, fix{c, src})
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
	if ok {
		// Ports that name interface instances name the snapshot's, or the ones
		// the root's own ports are connected to, which a copy replaces.
		outside := map[*Node]bool{}
		if t.uses != nil {
			for _, x := range withNested(t.uses.targets) {
				outside[x] = true
			}
		}
		find := func(p *Node) *Node {
			switch {
			case p == nil:
				return nil
			case outside[p]:
				return p
			case orig[p] != nil:
				return orig[p]
			}
			ok = false
			return nil
		}
		for _, f := range fixes {
			f.c.Ports = mapPorts(f.src.Ports, find)
		}
	}
	if !ok {
		t.dead = true
		return false
	}
	t.root, t.size, t.height, t.sigs, t.defs = root, size, height, sigs, defs
	return true
}

// ownsOuterVar reports whether n's key would hold a genvar of a loop outside
// the template, one of the definition n is an instance of: a copy placed
// elsewhere may not have it.
func ownsOuterVar(n *Node, outer *sema.Genvars) bool {
	if outer == nil {
		return false
	}
	for ; n != nil && n.Env != nil; n = outerNode(n) { // whose values the key holds too
		own := definitionOf(n.Scope)
		for sym := range n.Env.Genvars.All() {
			if _, ok := outer.Lookup(sym); ok && definitionOf(sym.Scope) == own {
				return true
			}
		}
	}
	return false
}

// refsInterface reports whether any of the ports is connected to an interface
// instance.
func refsInterface(ports []PortBinding) bool {
	for i := range ports {
		if ports[i].Interface != nil || len(ports[i].Elements) > 0 {
			return true
		}
	}
	return false
}

// mapPorts copies ports with the interface instances they are connected to
// replaced by what find gives.
func mapPorts(ports []PortBinding, find func(*Node) *Node) []PortBinding {
	out := slices.Clone(ports)
	for i := range out {
		b := &out[i]
		b.Interface = find(b.Interface)
		if len(b.Elements) > 0 {
			b.Elements = slices.Clone(b.Elements)
			for j := range b.Elements {
				b.Elements[j].Interface = find(b.Elements[j].Interface)
			}
		}
	}
	return out
}

// cloneBelow gives n, an instance whose parameters and ports are set, the nodes
// that t's body made below its root, as building them would have.
//
// uses is how n is connected to interface instances, for a definition with
// interface ports: the copy is connected to those where the template was
// connected to the ones it was built with.
func (e *elaborator) cloneBelow(n *Node, t *template, uses *ifaceUses) {
	e.shared++
	e.count += t.size
	n.ImplicitNets = slices.Clone(t.root.ImplicitNets)
	n.defparams = append(n.defparams, t.root.defparams...)
	n.Children = make([]*Node, 0, len(t.root.Children))
	// The keys are those of the template unless a loop above n belongs to a
	// definition in the body, whose genvar they would hold.
	keys := true
	for sym := range n.Env.Genvars.All() {
		if _, ok := t.defs[definitionOf(sym.Scope)]; ok {
			keys = false
			break
		}
	}
	cl := &cloner{keys: keys}
	if uses != nil || t.ifaces {
		cl.to = map[*Node]*Node{}
		if uses != nil {
			to := withNested(uses.targets)
			for i, x := range withNested(t.uses.targets) {
				cl.to[x] = to[i]
			}
		}
	}
	for _, c := range t.root.Children {
		e.cloneNode(c, n, cl)
	}
	if cl.to != nil {
		// Every interface instance of the body is made now, so each port can be
		// connected to its copy.
		for _, f := range cl.fix {
			f.c.Ports = mapPorts(f.src.Ports, func(p *Node) *Node { return cl.to[p] })
		}
	}
}

// cloner is what a copy of a body keeps to connect its ports to interface
// instances: what each one a template names is in the copy.
type cloner struct {
	keys bool // the copies have the keys of the template
	to   map[*Node]*Node
	fix  []struct{ c, src *Node }
}

// cloneNode makes a copy of src, a node of a template, as a child of parent, and
// of everything below it. The copy has the environment that elaborating it
// where it is would give: its own, since an Env is not safe to share, with the
// parameters and types of the template (never changed once built) and the
// genvars of its parent and of its own loop.
func (e *elaborator) cloneNode(src, parent *Node, cl *cloner) {
	c := &Node{
		Kind: src.Kind, Name: src.Name, Index: src.Index, HasIndex: src.HasIndex, Parent: parent,
		Def: src.Def, ModuleName: src.ModuleName, Overrides: src.Overrides, Scope: src.Scope,
		Params: src.Params, Ports: src.Ports, Decl: src.Decl,
		ImplicitNets: slices.Clone(src.ImplicitNets), defparams: slices.Clip(src.defparams),
		connScope: src.connScope, sig: src.sig, ri: src.ri,
	}
	parent.Children = append(parent.Children, c)
	if cl.keys {
		c.key, c.keyed = src.key, src.keyed
	}
	if cl.to != nil {
		if isInterfaceInstance(src) {
			cl.to[src] = c
		}
		if src.refsIfc {
			cl.fix = append(cl.fix, struct{ c, src *Node }{c, src})
		}
	}
	if src.Env != nil {
		env := &sema.Env{Params: src.Env.Params, Types: src.Env.Types, Unset: src.Env.Unset, MaxSteps: e.opts.MaxSteps, Texts: e.texts}
		if src.Kind == KindBlock {
			// A block has its parent's genvars, shared, and its own loop
			// values in front of them.
			env.Genvars = parent.Env.Genvars
			for _, lv := range src.delta {
				env.Genvars = env.Genvars.With(lv.sym, lv.val)
			}
			env.Instance = instanceEnv(parent.Env)
		} else {
			env.Genvars = inheritedVars(parent.Env, src.Def)
			env.Outer = outerEnv(c)
		}
		env.Interface, env.Block, env.Definition = e.interfaceLookup(c), blockLookup(c), src.Def
		c.Env = env
	}
	if len(src.Children) > 0 {
		c.Children = make([]*Node, 0, len(src.Children))
		for _, ch := range src.Children {
			e.cloneNode(ch, c, cl)
		}
	}
}
