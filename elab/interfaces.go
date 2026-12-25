package elab

import (
	"strconv"
	"strings"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
	"github.com/jfetkotto/svparse/v2/internal/ident"
	"github.com/jfetkotto/svparse/v2/sema"
)

// InterfaceElement is one element of an interface port that is an array of
// interfaces, and the interface instance connected to it.
type InterfaceElement struct {
	// Name is the port element, with its indices: "b[2]", "b[1][0]".
	Name      string
	Interface *Node
}

// interfaceScopes lists the nodes whose names a connection written in n can
// see: n, then the generate blocks around it, up to and including the instance
// that holds them. The module that instantiates that instance is not visible.
func interfaceScopes(n *Node) []*Node {
	var out []*Node
	for ; n != nil; n = n.Parent {
		out = append(out, n)
		if n.Kind == KindInstance {
			break
		}
	}
	return out
}

func isInterfaceInstance(c *Node) bool {
	return c.Kind == KindInstance && c.Def != nil && c.Def.Kind == sema.DefInterface
}

// siblingInterface finds an interface instance called name that the parent
// holds: one it instantiates, or one it received through an interface port.
// An element of an interface array, or of an interface port that is an
// array, is found by its full name, "bus[1]".
func (e *elaborator) siblingInterface(parent *Node, name string) *Node {
	for _, n := range interfaceScopes(parent) {
		if ifc := interfaceIn(n, name); ifc != nil {
			return ifc
		}
	}
	return nil
}

// interfaceIn is siblingInterface for what n itself holds.
func interfaceIn(n *Node, name string) *Node {
	for _, c := range n.Children {
		if ident.SamePath(c.Name, name) && isInterfaceInstance(c) {
			return c
		}
	}
	for _, b := range n.Ports {
		if ident.Same(b.Name, name) && b.Interface != nil {
			return b.Interface
		}
		for _, el := range b.Elements {
			if ident.SamePath(el.Name, name) {
				return el.Interface
			}
		}
	}
	return nil
}

// failedInterfacePort reports whether name is an interface port of n whose own
// connection was rejected (and already reported).
func (e *elaborator) failedInterfacePort(n *Node, name string) bool {
	for _, b := range n.Ports {
		if ident.Same(b.Name, name) {
			return b.Failed
		}
	}
	return n.Parent == nil && e.interfacePortOf(n, name) != nil // a top's, which nothing connects (see topInterfacePorts)
}

// interfacePortOf is the port called name of n if it is an interface port or
// an array of them, or nil.
func (e *elaborator) interfacePortOf(n *Node, name string) *ast.Port {
	if n.Scope == nil || n.Env == nil {
		return nil
	}
	sym, ok := n.Scope.Own(name)
	if !ok || sym.Kind != sema.SymPort {
		return nil
	}
	p, ok := sym.Decl.(*ast.Port)
	if !ok {
		return nil
	}
	t, _ := e.model.NewInstance(n.Env).TypeOf(sym) // its own problems are reported where it is declared
	if _, ok := sema.Resolve(t).(*sema.VirtualInterface); ok || interfaceArrayType(t) != nil {
		return p
	}
	return nil
}

// topInterfacePorts reports the interface ports of top, a top-level
// instance: an interface port cannot be left unconnected (LRM 23.3.3.4), and
// nothing connects a top's. One error names them all, at the first, as slang
// has it, so a library of wrappers nothing instantiates is not reported port by
// port; none is reported again where it is passed down (failedInterfacePort).
func (e *elaborator) topInterfacePorts(top *Node) {
	if top == nil || top.Scope == nil {
		return
	}
	var first *ast.Port
	var names []string
	for _, sym := range portSymbols(top.Scope) {
		if p := e.interfacePortOf(top, sym.Name); p != nil {
			if first == nil {
				first = p
			}
			names = append(names, strconv.Quote(p.Name))
		}
	}
	switch {
	case len(names) == 1:
		e.errorf(diag.CodeInterfacePortMismatch, "23.3.3.4", first.Pos(), "top-level %s %q has the interface port %s, which nothing connects", top.Def.Kind, top.Def.Name, names[0])
	case len(names) > 1:
		e.errorf(diag.CodeInterfacePortMismatch, "23.3.3.4", first.Pos(), "top-level %s %q has the interface ports %s, which nothing connects", top.Def.Kind, top.Def.Name, strings.Join(names, ", "))
	}
}

// ifaceArray is an array of interface instances that a connection can name:
// one declared in the module or a generate block around the connection, or
// an interface port of the module that is itself an array.
type ifaceArray struct {
	dims  []ast.Dim
	scope *sema.Scope // where dims are evaluated
	env   *sema.Env
	at    ast.Position
	// elem finds an element by its full name, "bus[2]".
	elem func(name string) *Node
}

// findInterfaceArray finds the array of interfaces called name visible from
// parent, or nil.
func findInterfaceArray(parent *Node, name string) *ifaceArray {
	for _, n := range interfaceScopes(parent) {
		if a := interfaceArrayIn(n, name); a != nil {
			return a
		}
	}
	return nil
}

// interfaceArrayIn is findInterfaceArray for what n itself holds.
func interfaceArrayIn(n *Node, name string) *ifaceArray {
	for _, c := range n.Children {
		in, ok := c.Decl.(*ast.Instance)
		if !ok || !ident.Same(in.Name, name) || len(in.UnpackedDims) == 0 || !isInterfaceInstance(c) {
			continue
		}
		return &ifaceArray{dims: in.UnpackedDims, scope: n.Scope, env: n.Env, at: in.Pos(), elem: func(nm string) *Node {
			for _, c := range n.Children {
				if ident.SamePath(c.Name, nm) && isInterfaceInstance(c) {
					return c
				}
			}
			return nil
		}}
	}
	for i := range n.Ports {
		pb := &n.Ports[i]
		if !ident.Same(pb.Name, name) || len(pb.Elements) == 0 {
			continue
		}
		p, ok := pb.Port.Decl.(*ast.Port)
		if !ok {
			continue
		}
		els := pb.Elements
		return &ifaceArray{dims: p.UnpackedDims, scope: n.Scope, env: n.Env, at: p.Pos(), elem: func(nm string) *Node {
			for _, el := range els {
				if ident.SamePath(el.Name, nm) {
					return el.Interface
				}
			}
			return nil
		}}
	}
	return nil
}

// arrayIndexes lists the indices of each dimension of an array, in
// declaration order.
func (e *elaborator) arrayIndexes(a *ifaceArray) ([][]int, bool) {
	out := make([][]int, len(a.dims))
	for i := range a.dims {
		ks, ok := e.indexes(a.scope, a.env, &a.dims[i], a.at)
		if !ok {
			return nil, false
		}
		out[i] = ks
	}
	return out, true
}

// elementNames names the elements of an array, prefix[i][j]..., in
// declaration order, the same way elements names an instance array's.
func elementNames(prefix string, dims [][]int) []string {
	names := []string{prefix}
	for _, ks := range dims {
		var next []string
		for _, nm := range names {
			for _, k := range ks {
				next = append(next, ident.Elem(nm, "["+strconv.Itoa(k)+"]"))
			}
		}
		names = next
	}
	return names
}

// shapeText writes the sizes of some dimensions: "[4][2]".
func shapeText(dims [][]int) string {
	var sb strings.Builder
	for _, ks := range dims {
		sb.WriteString("[" + strconv.Itoa(len(ks)) + "]")
	}
	return sb.String()
}

func sameShape(a, b [][]int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if len(a[i]) != len(b[i]) {
			return false
		}
	}
	return true
}

func indexedName(base string, at []int64) string {
	for _, v := range at {
		base = ident.Elem(base, "["+strconv.FormatInt(v, 10)+"]")
	}
	return base
}

// interfaceArrayType returns the interface an interface port that is an
// array of interfaces holds, or nil if the type is not one.
func interfaceArrayType(t sema.Type) *sema.VirtualInterface {
	arr, ok := sema.Resolve(t).(*sema.UnpackedArray)
	for ok {
		t = arr.Elem
		arr, ok = sema.Resolve(t).(*sema.UnpackedArray)
	}
	vi, _ := sema.Resolve(t).(*sema.VirtualInterface)
	return vi
}

// connPart is one name of an interface port connection with the selects on it.
type connPart struct {
	name string
	idx  []ast.Expr // outermost first
}

// connParts splits "x[i].y.mp" into its names, or reports false if x is not a
// dotted name.
func connParts(x ast.Expr) ([]connPart, bool) {
	var idx []ast.Expr
	for {
		switch n := unparen(x).(type) {
		case *ast.Index:
			idx = append([]ast.Expr{n.Index}, idx...)
			x = n.X
		case *ast.MemberSelect:
			head, ok := connParts(n.X)
			return append(head, connPart{n.Member, idx}), ok
		case *ast.Ident:
			return []connPart{{n.Name, idx}}, true
		default:
			return nil, false
		}
	}
}

// interfaceRef splits an interface port connection into the node to look in,
// the instance name there, its element indices (outermost first) and the
// modport, if any: "x", "x.mp", "x[i][j]" or "x[i][j].mp". The node is parent,
// or, for an instance inside another interface ("p.i", "a.i.mp", LRM 25.3),
// that interface. ok is false if x has none of these forms, and reached is
// false if what x names cannot be known: an index on the way to the node has no
// value, or a name that more follows is an instance of an unknown module, each
// of which is reported.
// inst is the instance being connected. The node declares the instance name,
// if anything does, so nothing around it is to be searched.
func (e *elaborator) interfaceRef(parent *Node, sc *sema.Scope, inst *Node, x ast.Expr) (in *Node, base string, idx []ast.Expr, modport string, ok, reached bool) {
	parts, ok := connParts(x)
	if !ok {
		return nil, "", nil, "", false, true
	}
	in = connectionScope(parent, inst, parts[0].name)
	for ; len(parts) > 1; parts = parts[1:] {
		// "bus.mp" is a modport unless bus holds an interface called mp.
		p := parts[0]
		if interfaceIn(in, p.name) == nil && interfaceArrayIn(in, p.name) == nil {
			break
		}
		at, ok := e.evalIndices(parent, sc, p.name, p.idx)
		if !ok {
			return nil, "", nil, "", true, false
		}
		next := interfaceIn(in, indexedName(p.name, at))
		if next == nil || !holdsInterface(next, parts[1].name) {
			break
		}
		in = next
	}
	switch {
	case len(parts) == 2 && len(parts[1].idx) == 0:
		modport = parts[1].name
	case len(parts) != 1:
		unknown := e.unknownInstance(in, parts[0].name)
		return nil, "", nil, "", unknown, !unknown
	}
	return in, parts[0].name, parts[0].idx, modport, true, true
}

// unknownInstance reports whether what n declares as name is an instance, or an
// array of them, of a module that is defined nowhere, which may be an interface.
func (e *elaborator) unknownInstance(n *Node, name string) bool {
	if n.Scope == nil {
		return false
	}
	sym, ok := n.Scope.Own(name)
	if !ok || sym.Kind != sema.SymInstance || e.comp.IsChecker(sym.Target) {
		return false
	}
	if _, nested := e.model.NestedDefinition(n.Scope, sym.Target); nested {
		return false
	}
	_, known := e.lookup(sym.Target)
	return !known
}

// connectionScope is the node that declares name, the first name of a
// connection of inst: parent, which holds inst, or a block around it or the
// module they are in. The first declaration or import of the name met going
// outward decides, whatever it is (LRM 23.9, 26.3): behind a variable of the
// name an interface further out is not seen. One that comes after the
// connection is passed over, and so is inst itself (LRM 6.10 takes the names
// "declared previously"). If nothing else declares the name, it is parent,
// where it is that of inst or of nothing connectable.
func connectionScope(parent, inst *Node, name string) *Node {
	own := false
	scopes := interfaceScopes(parent)
	from := inst.Decl // what is written in n and holds the connection
	for _, n := range scopes {
		var sym *sema.Symbol
		declared := false
		if n.Scope != nil {
			sym, _ = n.Scope.Own(name)
			_, declared = n.Scope.OwnBefore(name, from)
		}
		switch {
		case sym != nil && inst.Decl != nil && sym.Decl == inst.Decl && !declared:
			own = true
		case declared, interfaceIn(n, name) != nil, interfaceArrayIn(n, name) != nil:
			return n
		}
		from = n.Decl
	}
	// Outside a block that declares inst, the compilation unit can supply the
	// name, of something that is no interface instance.
	if top := scopes[len(scopes)-1]; own && top != parent && top.Scope != nil {
		if r := top.Scope.Lookup(name); r.Symbol != nil && r.Symbol.Scope != top.Scope {
			return top
		}
	}
	return parent
}

// holdsInterface reports whether the interface instance n has an interface, or
// an array of them, called name.
func holdsInterface(n *Node, name string) bool {
	for _, c := range n.Children {
		if in, ok := c.Decl.(*ast.Instance); ok && ident.Same(in.Name, name) && isInterfaceInstance(c) {
			return true
		}
	}
	for i := range n.Ports {
		if b := &n.Ports[i]; ident.Same(b.Name, name) && (b.Interface != nil || len(b.Elements) > 0) {
			return true
		}
	}
	return false
}

// evalIndices evaluates the indices of a connection to an interface array
// element, where the connection is written.
func (e *elaborator) evalIndices(parent *Node, sc *sema.Scope, base string, idx []ast.Expr) ([]int64, bool) {
	var at []int64
	for _, x := range idx {
		c, ds := e.model.Eval(sc, x, parent.Env)
		e.addAll(ds)
		v, isInt := c.Int64()
		if len(ds) > 0 || !isInt {
			if len(ds) == 0 {
				e.errorf(diag.CodeNotConstant, "23.3.3.5", x.Pos(), "the index of interface array %q must be a constant integer", base)
			}
			return nil, false
		}
		at = append(at, v)
	}
	return at, true
}

// bindInterface connects an interface port: the expression must name an
// interface instance, an element of an array of them, or a modport of either,
// of the interface the port expects (LRM 25.5, 25.7).
//
// In an instance array, an interface array whose shape matches the instance
// array's is split across it, one element to each instance (LRM 23.3.3.5).
func (e *elaborator) bindInterface(parent *Node, sc *sema.Scope, inst *Node, b *PortBinding, want *sema.VirtualInterface, place *arrayPlace) {
	fail := func(clause string, format string, args ...any) {
		e.errorf(diag.CodeInterfacePortMismatch, clause, b.Expr.Pos(), format, args...)
		b.Failed = true
	}
	in, base, idx, modport, ok, reached := e.interfaceRef(parent, sc, inst, b.Expr)
	if !ok {
		fail("25.3", "interface port %q of %q must be connected to an interface instance", b.Name, inst.Def.Name)
		return
	}
	if !reached {
		b.Failed = true
		return
	}
	at, ok := e.evalIndices(parent, sc, base, idx)
	if !ok {
		b.Failed = true
		return
	}
	ifc := interfaceIn(in, indexedName(base, at))
	if src := interfaceArrayIn(in, base); ifc == nil && place != nil && src != nil && len(at) < len(src.dims) {
		srcDims, ok := e.arrayIndexes(src)
		if !ok || !e.checkInRange(src, base, at, fail) {
			b.Failed = true
			return
		}
		ext, ok := splitAcross(srcDims, at, place, nil)
		if !ok {
			fail("25.3", "instance array %q is %s, but %s is %s", place.name, shapeText(place.dims), ast.ExprString(b.Expr), shapeText(srcDims[len(at):]))
			return
		}
		ifc = src.elem(indexedName(base, ext))
	}
	if ifc == nil && e.ownArrayElement(in, inst, base, at) {
		ifc = inst // an element not made yet, of the array inst is in
	}
	if ifc == nil {
		if e.failedInterfacePort(in, base) || e.unknownInstance(in, base) {
			b.Failed = true // reported where that port was connected or instance declared
			return
		}
		e.missingInterface(in, b, base, at, fail)
		return
	}
	if want.Interface != "" && !ident.Same(ifc.Def.Name, want.Interface) {
		fail("25.3", "port %q expects interface %q, not %q", b.Name, want.Interface, ifc.Def.Name)
		return
	}
	if ownInstance(inst, ifc) && leadsBack(ifc, modport) {
		failOwnInstance(inst, b, fail)
		return
	}
	modport, ok = e.modportOf(inst, b, ifc, want, modport, fail)
	if !ok {
		return
	}
	b.Interface, b.Modport = ifc, modport
	b.Expr = nil
}

// ownInstance reports whether ifc, which a port of inst is connected to, is
// inst itself or another element of its instance array. An interface port
// is connected to an interface instance or a higher level interface port (LRM
// 23.3.3.4). One connected to the instance it belongs to leads back to itself,
// "s.p" and "s.p.p" and so on without end, and so would whatever follows the
// connections of the design.
//
// This is the only connection that closes a cycle here. A connection is made
// only to an instance made before inst, or one those lead to, and none of them
// can lead to inst; a longer cycle has a connection to an instance further
// down. For a simple identifier that is an error (LRM 6.10: a name not declared
// previously is an implicit net). A dotted name may be of an instance further
// down (LRM 23.7 d), 25.3), and "bus a(b.mp); bus b(a.mp);" is a cycle: it is
// reported only because such a name is not supported, and this check has to
// follow the connections once it is. Every element of an array has the same
// connection, so if it names one of them, that one is connected to itself.
func ownInstance(inst, ifc *Node) bool {
	return ifc == inst || ifc.Decl != nil && ifc.Decl == inst.Decl && ifc.Parent == inst.Parent
}

// leadsBack reports whether a connection to the instance n with name selected
// on it is to n itself: name is empty or a modport of n, or it is one of n's
// ports, the one being connected or one beside it. Any other name is of
// something in n, which is not n.
func leadsBack(n *Node, name string) bool {
	if name == "" {
		return true
	}
	sym, ok := n.Scope.Own(name)
	return ok && (sym.Kind == sema.SymModport || sym.Kind == sema.SymPort)
}

// failOwnInstance reports the connection of port b of inst to inst. It names
// the instance as declared, without an index, so that an instance array, which
// is one connection, is reported once.
//
// Written as the name alone, the instance is not declared before its own
// connection, which is an error for .name and .* (LRM 23.3.2.3) and makes any
// other an implicit net (LRM 6.10) and no interface instance. The LRM does not
// say what a connection to its modport, port or element is: rejecting those is
// a limit of this tool, which cites no clause.
func failOwnInstance(inst *Node, b *PortBinding, fail func(string, string, ...any)) {
	name := inst.Name
	if in, ok := inst.Decl.(*ast.Instance); ok {
		name = in.Name
	}
	_, simple := unparen(b.Expr).(*ast.Ident)
	switch {
	case !simple:
		fail("", "interface port %q is connected to its own instance %q, which is not supported", b.Name, name)
	case b.Kind == ConnImplicit || b.Kind == ConnWildcard:
		fail("23.3.2.3", "interface port %q is connected to its own instance %q", b.Name, name)
	default:
		fail("23.3.3.4", "interface port %q is connected to its own instance %q", b.Name, name)
	}
}

// inOwnArray reports whether base, a name in node in, is the instance array of
// interfaces inst is in. The elements after inst are not made yet, so they are
// not found by name.
func inOwnArray(in, inst *Node, base string) bool {
	d, ok := inst.Decl.(*ast.Instance)
	return ok && in == inst.Parent && len(d.UnpackedDims) > 0 && ident.Same(d.Name, base) && isInterfaceInstance(inst)
}

// ownArrayElement reports whether base indexed by at is an element of the
// instance array of interfaces inst is in.
func (e *elaborator) ownArrayElement(in, inst *Node, base string, at []int64) bool {
	if !inOwnArray(in, inst, base) {
		return false
	}
	arr := interfaceArrayIn(in, base)
	return arr != nil && len(at) == len(arr.dims) && e.checkInRange(arr, base, at, func(string, string, ...any) {})
}

// missingInterface reports why a connection to a single interface port names
// no interface instance: it is not one, it is an array used whole or in part,
// or an index is outside the array.
func (e *elaborator) missingInterface(parent *Node, b *PortBinding, base string, at []int64, fail func(string, string, ...any)) {
	arr := interfaceArrayIn(parent, base)
	switch {
	case arr == nil:
		fail("23.3.3.4", "%q is not an interface instance", ast.ExprString(b.Expr))
	case len(at) < len(arr.dims):
		fail("23.3.3.4", "port %q is a single interface, but %s is an array of interfaces", b.Name, ast.ExprString(b.Expr))
	case len(at) > len(arr.dims):
		fail("23.3.3.4", "interface array %q has %d dimensions, not %d", base, len(arr.dims), len(at))
	default:
		if !e.checkInRange(arr, base, at, fail) {
			return
		}
		fail("23.3.3.4", "%q is not an interface instance", ast.ExprString(b.Expr))
	}
}

// checkInRange reports the first index outside its dimension of arr.
func (e *elaborator) checkInRange(arr *ifaceArray, base string, at []int64, fail func(string, string, ...any)) bool {
	for i, v := range at {
		ks, ok := e.indexes(arr.scope, arr.env, &arr.dims[i], arr.at)
		if !ok || containsIndex(ks, v) {
			continue
		}
		fail("23.3.3.5", "index %d is outside %s%s", v, base, dimText(&arr.dims[i]))
		return false
	}
	return true
}

// bindInterfaceArray connects an interface port that is an array of
// interfaces (LRM 25.5) to a whole array of interface instances, a slice of
// one, or an interface port of the same kind passed down, any of them with
// a modport selected. Elements pair up
// left to right, as in an assignment between unpacked arrays (LRM 7.6), so
// the two sides must have the same shape.
//
// In an instance array, the connection may instead have the instance
// array's dimensions followed by the port's: each instance then takes its
// own part (LRM 23.3.3.5).
func (e *elaborator) bindInterfaceArray(parent *Node, sc *sema.Scope, inst *Node, b *PortBinding, want *sema.VirtualInterface, place *arrayPlace) {
	fail := func(clause string, format string, args ...any) {
		e.errorf(diag.CodeInterfacePortMismatch, clause, b.Expr.Pos(), format, args...)
		b.Failed = true
	}
	p, ok := b.Port.Decl.(*ast.Port)
	if !ok || len(p.UnpackedDims) == 0 {
		fail("23.3.3.5", "interface port %q of %q must be connected to an array of interface instances", b.Name, inst.Def.Name)
		return
	}
	portDims, ok := e.arrayIndexes(&ifaceArray{dims: p.UnpackedDims, scope: inst.Scope, env: inst.Env, at: p.Pos()})
	if !ok {
		b.Failed = true
		return
	}
	ref := unparen(b.Expr)
	// "bus[0:1].mp": a modport chosen for each element of a slice (LRM
	// 25.5), checked by modportOf as for a whole array.
	sliceModport := ""
	if m, isSel := ref.(*ast.MemberSelect); isSel {
		if s, isRange := unparen(m.X).(*ast.RangeSelect); isRange && s.Kind == ast.RangeColon {
			sliceModport, ref = m.Member, s
		}
	}
	slice, isSlice := ref.(*ast.RangeSelect)
	if isSlice && slice.Kind == ast.RangeColon {
		ref = slice.X // "bus[0:1]": a slice of the array (LRM 7.4.6)
	} else {
		slice = nil
	}
	in, base, idx, modport, ok, reached := e.interfaceRef(parent, sc, inst, ref)
	if sliceModport != "" {
		modport = sliceModport
	}
	if !ok {
		fail("23.3.3.5", "interface port %q of %q must be connected to an array of interface instances", b.Name, inst.Def.Name)
		return
	}
	if !reached {
		b.Failed = true
		return
	}
	at, ok := e.evalIndices(parent, sc, base, idx)
	if !ok {
		b.Failed = true
		return
	}
	src := interfaceArrayIn(in, base)
	if src == nil {
		switch {
		case e.failedInterfacePort(in, base) || e.unknownInstance(in, base):
			b.Failed = true // reported where that port was connected or instance declared
		case interfaceIn(in, indexedName(base, at)) != nil:
			fail("23.3.3.5", "port %q is an array of interfaces, but %s is a single interface instance", b.Name, ast.ExprString(b.Expr))
		default:
			fail("23.3.3.5", "%q is not an array of interface instances", ast.ExprString(b.Expr))
		}
		return
	}
	srcDims, ok := e.arrayIndexes(src)
	if !ok {
		b.Failed = true
		return
	}
	switch {
	case len(at) > len(srcDims):
		fail("23.3.3.5", "interface array %q has %d dimensions, not %d", base, len(srcDims), len(at))
		return
	case len(at) == len(srcDims):
		fail("23.3.3.5", "port %q is an array of interfaces, but %s is a single interface instance", b.Name, ast.ExprString(b.Expr))
		return
	}
	if !e.checkInRange(src, base, at, fail) {
		return
	}
	rest := srcDims[len(at):]
	if slice != nil {
		sel, ok := e.sliceIndices(parent, sc, base, slice, rest[0], fail)
		if !ok {
			return
		}
		rest = append([][]int{sel}, rest[1:]...)
	}
	if !sameShape(rest, portDims) && slice == nil {
		ext, ok := splitAcross(srcDims, at, place, portDims)
		switch {
		case ok:
			at, rest = ext, srcDims[len(ext):]
		case place != nil:
			fail("23.3.3.5", "port %q is an array of %s interfaces and instance array %q is %s, but %s is %s", b.Name, shapeText(portDims), place.name, shapeText(place.dims), ast.ExprString(b.Expr), shapeText(rest))
			return
		default:
			fail("23.3.3.5", "port %q is an array of %s interfaces, but %s is %s", b.Name, shapeText(portDims), ast.ExprString(b.Expr), shapeText(rest))
			return
		}
	}
	if slice != nil && !sameShape(rest, portDims) {
		fail("23.3.3.5", "port %q is an array of %s interfaces, but %s is %s", b.Name, shapeText(portDims), ast.ExprString(b.Expr), shapeText(rest))
		return
	}
	srcNames := elementNames(indexedName(base, at), rest)
	portNames := elementNames(b.Name, portDims)
	elems := make([]InterfaceElement, len(srcNames))
	own := false
	for i, nm := range srcNames {
		n := src.elem(nm)
		if n == nil && inOwnArray(in, inst, base) {
			n = inst // an element not made yet, of the array inst is in
		}
		if n == nil {
			fail("23.3.3.5", "%q is not an interface instance", nm)
			return
		}
		elems[i] = InterfaceElement{Name: portNames[i], Interface: n}
		own = own || ownInstance(inst, n)
	}
	if len(elems) > 0 {
		first := elems[0].Interface
		if want.Interface != "" && !ident.Same(first.Def.Name, want.Interface) {
			fail("23.3.3.5", "port %q expects interface %q, not %q", b.Name, want.Interface, first.Def.Name)
			return
		}
		if own && leadsBack(first, modport) {
			failOwnInstance(inst, b, fail)
			return
		}
		modport, ok = e.modportOf(inst, b, first, want, modport, fail)
		if !ok {
			return
		}
	}
	b.Elements, b.Modport = elems, modport
	b.Expr = nil
}

// modportOf is the modport an interface port is bound with: the one selected
// in the connection, which applies to every element of an array, or else the
// port's own. It reports a modport the interface lacks, which leaves the port
// unbound, and one that differs from the port's (LRM 25.5: where both are
// given they shall be identical). After the second the port is still bound,
// with the modport it declares, so that what is below it is still seen with
// the interface that is there.
func (e *elaborator) modportOf(inst *Node, b *PortBinding, ifc *Node, want *sema.VirtualInterface, connected string, fail func(string, string, ...any)) (string, bool) {
	for _, name := range []string{connected, want.Modport} {
		if name == "" {
			continue
		}
		if sym, ok := ifc.Scope.Own(name); !ok || sym.Kind != sema.SymModport {
			fail("25.5", "interface %q has no modport %q", ifc.Def.Name, name)
			return "", false
		}
	}
	switch {
	case connected == "":
		return want.Modport, true
	case want.Modport != "" && !ident.Same(connected, want.Modport):
		e.errorf(diag.CodeInterfacePortMismatch, "25.5", b.Expr.Pos(), "port %q of %q is declared with modport %q, but is connected with %q", b.Name, inst.Def.Name, want.Modport, connected)
		return want.Modport, true
	}
	return connected, true
}

// sliceIndices evaluates the bounds of a slice "[l:r]" of an interface array
// dimension with indices dim, and lists the indices it selects from l to r.
func (e *elaborator) sliceIndices(parent *Node, sc *sema.Scope, base string, s *ast.RangeSelect, dim []int, fail func(string, string, ...any)) ([]int, bool) {
	bounds, ok := e.evalIndices(parent, sc, base, []ast.Expr{s.Left, s.Right})
	if !ok {
		return nil, false
	}
	l, r := bounds[0], bounds[1]
	if !containsIndex(dim, l) || !containsIndex(dim, r) {
		fail("23.3.3.5", "slice [%d:%d] is outside interface array %q", l, r, base)
		return nil, false
	}
	step := int64(1)
	if r < l {
		step = -1
	}
	var out []int
	for k := l; ; k += step {
		out = append(out, int(k))
		if k == r {
			return out, true
		}
	}
}

// splitAcross narrows a connection to an interface array, already indexed by
// at, to the part one instance of an instance array takes: the array's
// remaining dimensions must be the instance array's followed by tail (the
// port's own, nil for a single interface port), and the instance's position
// picks the indices. ok is false if the shapes do not allow that.
func splitAcross(srcDims [][]int, at []int64, place *arrayPlace, tail [][]int) ([]int64, bool) {
	if place == nil {
		return nil, false
	}
	rest := srcDims[len(at):]
	k := len(place.dims)
	if len(rest) != k+len(tail) || !sameShape(rest[:k], place.dims) || !sameShape(rest[k:], tail) {
		return nil, false
	}
	out := append([]int64{}, at...)
	for i := 0; i < k; i++ {
		out = append(out, int64(rest[i][place.pos[i]]))
	}
	return out, true
}

func containsIndex(ks []int, v int64) bool {
	for _, k := range ks {
		if int64(k) == v {
			return true
		}
	}
	return false
}

// dimText writes a dimension as declared: "[3:0]" or "[4]".
func dimText(d *ast.Dim) string {
	var sb strings.Builder
	sb.WriteString("[")
	if d.LeftExpr != nil {
		sb.WriteString(ast.ExprString(d.LeftExpr))
	}
	if d.RightExpr != nil {
		sb.WriteString(":" + ast.ExprString(d.RightExpr))
	}
	sb.WriteString("]")
	return sb.String()
}
