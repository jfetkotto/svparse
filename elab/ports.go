package elab

import (
	"fmt"
	"slices"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
	"github.com/jfetkotto/svparse/v2/internal/ident"
	"github.com/jfetkotto/svparse/v2/sema"
)

// ConnKind says how a port got its connection.
type ConnKind uint8

const (
	// ConnNone: the port is not connected, or connected to nothing with ".p()".
	ConnNone ConnKind = iota
	// ConnPositional: "m u (a, b)".
	ConnPositional
	// ConnNamed: ".p(expr)".
	ConnNamed
	// ConnImplicit: ".p", short for ".p(p)".
	ConnImplicit
	// ConnWildcard: connected by ".*" to the signal of the same name.
	ConnWildcard
)

// PortBinding is one port of an instance and what it is connected to.
type PortBinding struct {
	Port      *sema.Symbol
	Name      string
	Direction ast.Direction
	Kind      ConnKind
	// Expr is the connected expression, written in the parent's scope; nil if
	// the port is unconnected or is an interface port.
	Expr ast.Expr
	// Interface is the interface instance an interface port is connected to,
	// and Modport the modport selected, if any.
	Interface *Node
	Modport   string
	// Elements binds an interface port that is an array of interfaces, one
	// element at a time in declaration order; Interface is nil for one.
	Elements []InterfaceElement
	// Failed is true for an interface port whose connection was rejected. A
	// port further down that is connected to it is not reported again.
	Failed bool
	// Omitted is true when the instance does not mention the port at all (and
	// ".*" found no signal for it), as opposed to leaving it open on purpose
	// with ".p()". Both leave Kind at ConnNone. LRM 23.3.2 allows either; a
	// port left out by accident is a common mistake, so a lint rule reports it.
	Omitted bool
	// PortType and ExprType are the types on the two sides, resolved for this
	// instance (array bounds follow its parameters). ExprType is Invalid when
	// the expression could not be typed. In an array of instances given an
	// unpacked array with one element for each (LRM 23.3.3.5), ExprType is
	// the element's type: what this instance is connected to.
	PortType, ExprType sema.Type
}

// ImplicitNet is a net declared by use (LRM 6.10).
type ImplicitNet struct {
	Name  string
	At    ast.Position
	Width int // in bits; 1 if unknown
}

// portSymbols lists a definition's ports in declaration order. One a header
// names twice has two places, both its own (LRM 23.2.2.1).
func portSymbols(def *sema.Scope) []*sema.Symbol {
	if c, ok := def.Node.(*ast.Container); ok && slices.ContainsFunc(c.Ports, func(p ast.Port) bool { return p.Repeated }) {
		var out []*sema.Symbol
		for i := range c.Ports {
			if sym, ok := def.Own(c.Ports[i].Name); ok && sym.Kind == sema.SymPort {
				out = append(out, sym)
			}
		}
		return out
	}
	var out []*sema.Symbol
	for _, sym := range def.Symbols() {
		if sym.Kind == sema.SymPort {
			out = append(out, sym)
		}
	}
	return out
}

func direction(sym *sema.Symbol) ast.Direction {
	if sym.Port != nil {
		return sym.Port.Direction
	}
	return ast.DirUnspecified
}

// isLvalue reports whether an expression names something that can be driven:
// a net or variable, or a select of one, or a concatenation of those.
func isLvalue(x ast.Expr) bool {
	switch x := x.(type) {
	case *ast.Ident, *ast.ScopedName:
		return true
	case *ast.Paren:
		return isLvalue(x.X)
	case *ast.Index:
		return isLvalue(x.X)
	case *ast.RangeSelect:
		return isLvalue(x.X)
	case *ast.MemberSelect:
		return isLvalue(x.X)
	case *ast.Concat:
		for _, el := range x.Elems {
			if !isLvalue(el) {
				return false
			}
		}
		return len(x.Elems) > 0
	case *ast.BadExpr:
		return true
	}
	return false
}

// bindPorts connects the ports of one elaborated instance to the expressions of
// its instantiation (LRM 23.3.2): positional, named, ".name" and ".*", with
// the checks the language requires of each connection.
//
// place is where inst sits in its instance array, nil for a plain instance:
// an interface array connected to an instance array is split across it.
func (e *elaborator) bindPorts(parent *Node, sc *sema.Scope, inst *Node, in *ast.Instance, copies int, place *arrayPlace) {
	if inst.Scope == nil || inst.Env == nil {
		return
	}
	ports := portSymbols(inst.Scope)
	bindings := make([]PortBinding, len(ports))
	byName := map[string]int{}
	for i, p := range ports {
		bindings[i] = PortBinding{Port: p, Name: p.Name, Direction: direction(p)}
		byName[ident.Canon(p.Name)] = i
	}

	positional, named := 0, 0
	for i := range in.Connections {
		c := &in.Connections[i]
		if c.Name == "" && !c.Wildcard {
			positional++
		} else if !c.Wildcard {
			named++
		}
	}
	if positional > 0 && named > 0 {
		e.errorf(diag.CodeMixedPortConnections, "23.3.2", in.Pos(), "instance %q mixes positional and named port connections", in.Name)
	}

	for i := range in.Connections {
		if c := &in.Connections[i]; c.Edge != "" {
			e.errorf(diag.CodeInvalidInstance, "17.3", c.Pos(), "%q is not a checker: an event cannot be connected to it", inst.Def.Name)
		}
	}

	// A null port has a place in an ordered list, and nothing to connect (LRM
	// 23.2.2.1, 23.3.2.1).
	var null []int
	// The ports of "(.*)" that an extern declaration only names are no symbols of
	// the module (LRM 23.5), so nothing is known here of a connection to one but
	// that there is such a port.
	var listed []ast.Port
	if inst.Def != nil {
		h := e.model.Header(inst.Def)
		null = h.NullPorts
		if c, ok := inst.Def.Decl.(*ast.Container); ok && c.WildcardPorts && len(h.Ports) > len(ports) {
			listed = h.Ports
		}
	}
	places := max(len(ports), len(listed)) + len(null)
	connected := make([]bool, len(ports))
	wildcard := false
	pos, nulls := 0, 0
	for i := range in.Connections {
		c := &in.Connections[i]
		switch {
		case c.Wildcard:
			wildcard = true
		case c.Name == "":
			if nulls < len(null) && null[nulls] == pos+nulls {
				nulls++
				continue
			}
			if pos >= len(ports) {
				if pos >= len(listed) {
					e.errorf(diag.CodeTooManyPorts, "23.3.2.1", c.Pos(), "%q has %d ports, not %d", inst.Def.Name, places, positional)
				}
				pos++
				continue
			}
			b := &bindings[pos]
			connected[pos] = true
			if c.ConnExpr != nil {
				b.Kind, b.Expr = ConnPositional, c.ConnExpr
			}
			pos++
		default:
			idx, ok := byName[ident.Canon(c.Name)]
			if !ok && slices.ContainsFunc(listed, func(p ast.Port) bool { return ident.Same(p.Name, c.Name) }) {
				continue
			}
			if !ok {
				e.errorf(diag.CodeUnknownPort, "23.3.2.2", c.Pos(), "module %q has no port %q", inst.Def.Name, c.Name)
				continue
			}
			if connected[idx] {
				e.errorf(diag.CodeDuplicatePortConnection, "23.3.2.2", c.Pos(), "port %q of %q is connected more than once", c.Name, inst.Def.Name)
				continue
			}
			connected[idx] = true
			b := &bindings[idx]
			switch {
			case c.Implicit:
				b.Kind = ConnImplicit
				id := &ast.Ident{Name: c.Name}
				id.SetPos(c.Pos())
				b.Expr = id
			case c.ConnExpr != nil:
				b.Kind, b.Expr = ConnNamed, c.ConnExpr
			}
		}
	}
	if wildcard {
		for i := range bindings {
			if connected[i] {
				continue
			}
			name := bindings[i].Name
			if r := sc.Lookup(name); r.Symbol != nil || e.siblingInterface(parent, name) != nil || findInterfaceArray(parent, name) != nil {
				id := &ast.Ident{Name: name}
				id.SetPos(in.Pos())
				bindings[i].Kind, bindings[i].Expr = ConnWildcard, id
			} else if bindings[i].Port != nil && !portHasDefault(bindings[i].Port) {
				e.errorf(diag.CodeInvalidInstance, "23.3.2.4", in.Pos(), "port %q of %q has no signal of its name for \".*\" to connect", name, inst.Def.Name)
			}
		}
	}

	// One binder per side for all of this instance's connections, so a type
	// the connections share is resolved once. They are not kept on the nodes:
	// a design has tens of thousands of them.
	mine, theirs := e.model.NewInstance(inst.Env), e.model.NewInstance(parent.Env)
	for i := range bindings {
		bindings[i].Omitted = !connected[i] && bindings[i].Kind == ConnNone
		e.checkConnection(parent, sc, inst, in, &bindings[i], copies, place, mine, theirs)
	}
	inst.Ports = bindings
}

// checkConnection types one connection and applies the direction and width
// rules. copies is the size of the instance array the instance belongs to (1
// for a plain instance).
func (e *elaborator) checkConnection(parent *Node, sc *sema.Scope, inst *Node, in *ast.Instance, b *PortBinding, copies int, place *arrayPlace, mine, theirs *sema.Instance) {
	pt, ds := mine.TypeOf(b.Port)
	e.addAll(ds)
	b.PortType = pt
	b.ExprType = sema.Invalid
	if b.Expr == nil {
		if _, ok := sema.Resolve(pt).(*sema.VirtualInterface); ok || interfaceArrayType(pt) != nil {
			e.errorf(diag.CodeInvalidInstance, "25.3", in.Pos(), "interface port %q of %q is not connected", b.Name, inst.Def.Name)
			b.Failed = true // so that what is connected to it is not reported again
		}
		return
	}
	if vi, ok := sema.Resolve(pt).(*sema.VirtualInterface); ok {
		e.bindInterface(parent, sc, inst, b, vi, place)
		return
	}
	if vi := interfaceArrayType(pt); vi != nil {
		e.bindInterfaceArray(parent, sc, inst, b, vi, place)
		return
	}

	// "sub u (.a)" connects the signal a, which must exist (LRM 23.3.2.3).
	if id, ok := b.Expr.(*ast.Ident); ok && b.Kind == ConnImplicit && sc.Lookup(id.Name).Symbol == nil && e.siblingInterface(parent, id.Name) == nil {
		e.errorf(diag.CodeUndeclared, "23.3.2.3", id.Pos(), "the implicit connection .%s has no signal %q in scope", id.Name, id.Name)
		return
	}
	// A bare name that is declared nowhere is an implicit net (LRM 6.10).
	if id, ok := b.Expr.(*ast.Ident); ok && sc.Lookup(id.Name).Symbol == nil && e.siblingInterface(parent, id.Name) == nil {
		if e.noImplicitNets(parent) {
			e.errorf(diag.CodeUndeclared, "6.10, 22.8", id.Pos(), "%q is not declared (`default_nettype none)", id.Name)
			return
		}
		w, _ := sema.Bits(pt)
		if w == 0 {
			w = 1
		}
		parent.ImplicitNets = append(parent.ImplicitNets, ImplicitNet{Name: id.Name, At: id.Pos(), Width: w})
		b.ExprType = pt
		return
	}

	// So is an undeclared operand of a wider expression, "a | k" (LRM 6.10).
	implicit := map[ast.Position]bool{}
	if !e.noImplicitNets(parent) {
		for _, id := range sema.NetOperands(b.Expr) {
			if sc.Lookup(id.Name).Symbol == nil && e.siblingInterface(parent, id.Name) == nil {
				if !slices.ContainsFunc(parent.ImplicitNets, func(n ImplicitNet) bool { return ident.Same(n.Name, id.Name) }) {
					parent.ImplicitNets = append(parent.ImplicitNets, ImplicitNet{Name: id.Name, At: id.Pos(), Width: 1})
				}
				implicit[id.Pos()] = true
			}
		}
	}

	be, ds := theirs.Bind(sc, b.Expr)
	for _, d := range ds {
		if d.Code == diag.CodeUndeclared && implicit[d.Range] {
			continue
		}
		e.emit(d)
	}
	b.ExprType = be.Type()
	if sema.IsInvalid(pt) || sema.IsInvalid(b.ExprType) {
		return
	}
	sliced := false
	if elem, ok := instanceElement(b.ExprType, place); ok && fitsPort(b.Direction, pt, elem) {
		b.ExprType, sliced = elem, true
	}
	switch b.Direction {
	case ast.DirOutput:
		if !isLvalue(b.Expr) {
			e.errorf(diag.CodeInvalidOutputConnection, "23.3.3", b.Expr.Pos(), "output port %q of %q is connected to an expression that cannot be driven", b.Name, inst.Def.Name)
			return
		}
		if sema.Assignment(b.ExprType, pt) == sema.Incompatible {
			e.errorf(diag.CodeIncompatibleTypes, "23.3.3", b.Expr.Pos(), "output port %q (%s) cannot drive %s", b.Name, pt, b.ExprType)
			return
		}
	case ast.DirInout, ast.DirRef:
		if !isLvalue(b.Expr) {
			e.errorf(diag.CodeInvalidInoutConnection, "23.3.3", b.Expr.Pos(), "%s port %q of %q needs a net or variable", b.Direction, b.Name, inst.Def.Name)
			return
		}
		if id, ok := unparen(b.Expr).(*ast.Ident); ok {
			if v, ok := declOf(sc.Lookup(id.Name).Symbol).(*ast.Variable); ok {
				isNet := v.NetType != "" || netKeywords[v.Type.Name]
				if b.Direction == ast.DirInout && !isNet && v.Type.Name != "" {
					e.errorf(diag.CodeInvalidInoutConnection, "23.3.3", b.Expr.Pos(), "inout port %q of %q connects to a net, but %q is a variable", b.Name, inst.Def.Name, id.Name)
					return
				}
				if b.Direction == ast.DirRef && isNet {
					e.errorf(diag.CodeInvalidInoutConnection, "23.3.3.3", b.Expr.Pos(), "ref port %q of %q connects to a variable, but %q is a net", b.Name, inst.Def.Name, id.Name)
					return
				}
			}
		}
	default:
		if sema.Assignment(pt, b.ExprType) == sema.Incompatible {
			e.errorf(diag.CodeIncompatibleTypes, "23.3.3", b.Expr.Pos(), "%s cannot be connected to input port %q (%s)", b.ExprType, b.Name, pt)
			return
		}
	}
	pw, ok1 := sema.Bits(pt)
	ew, ok2 := sema.Bits(b.ExprType)
	// An instance in an array of n takes a slice of a connection n times as wide
	// as its port (LRM 23.3.3.5).
	if copies > 1 && ew == pw*copies && !sliced {
		return
	}
	if copies > 1 && !sliced && ok1 && ok2 && ew != pw && sema.IsIntegral(pt) && sema.IsIntegral(b.ExprType) {
		e.errorf(diag.CodePortWidthMismatch, "23.3.3.5", b.Expr.Pos(), "port %q is %d bits, so %d instances take %d bits or one connection of %d bits, not %d", b.Name, pw, copies, pw*copies, pw, ew)
		return
	}
	// '0, '1, 'x and 'z fill whatever they are connected to (LRM 5.7.1), so
	// they have no width of their own to disagree with the port's.
	if lit, ok := unparen(b.Expr).(*ast.Literal); ok && lit.Kind == ast.LitUnbasedUnsized {
		return
	}
	if ok1 && ok2 && sema.IsIntegral(pt) && sema.IsIntegral(b.ExprType) && pw != ew && (b.Kind == ConnImplicit || b.Kind == ConnWildcard) {
		e.errorf(diag.CodeIncompatibleTypes, "23.3.2.3", b.Expr.Pos(), "port %q is %d bits, but the implicitly connected signal is %d bits", b.Name, pw, ew)
		return
	}
	if ok1 && ok2 && sema.IsIntegral(pt) && sema.IsIntegral(b.ExprType) && pw != ew {
		e.emit(diag.Diagnostic{
			Code: diag.CodePortWidthMismatch, Clause: "23.3.3", Severity: diag.Warning, Range: b.Expr.Pos(),
			Message: fmt.Sprintf("port %q is %d bits but is connected to %d bits", b.Name, pw, ew),
		})
	}
}

// instanceElement is the element of t, an unpacked array connected to a port
// of an instance in an array of instances, that the instance at place takes:
// t's outer unpacked dimensions must have the instance array's sizes, one
// element for each instance (LRM 23.3.3.5). ok is false when t is not such an
// array or the instance is not in one.
func instanceElement(t sema.Type, place *arrayPlace) (sema.Type, bool) {
	if place == nil || len(place.dims) == 0 {
		return nil, false
	}
	for _, ks := range place.dims {
		a, ok := sema.Resolve(t).(*sema.UnpackedArray)
		if !ok || a.Range.Size() != len(ks) {
			return nil, false
		}
		t = a.Elem
	}
	return t, true
}

// fitsPort reports whether an expression of type et can be connected to a
// port of type pt in direction dir: assigned to an input, or assigned from an
// output. An inout or ref port needs the same type and is not split.
func fitsPort(dir ast.Direction, pt, et sema.Type) bool {
	switch dir {
	case ast.DirOutput:
		return sema.Assignment(et, pt) != sema.Incompatible
	case ast.DirInout, ast.DirRef:
		return false
	}
	return sema.Assignment(pt, et) != sema.Incompatible
}

// implicitNets records the nets implied by continuous assignments (LRM 6.10):
// an undeclared name on the left of "assign". Port connections add theirs in
// bindPorts.
func (e *elaborator) implicitNets(n *Node, scope *sema.Scope, decls []ast.Decl) {
	for _, d := range decls {
		switch d := d.(type) {
		case *ast.ContinuousAssign:
			for i := range d.Assigns {
				id, ok := d.Assigns[i].LHS.(*ast.Ident)
				if !ok || scope.Lookup(id.Name).Symbol != nil {
					continue
				}
				if e.noImplicitNets(n) {
					e.errorf(diag.CodeUndeclared, "6.10, 22.8", id.Pos(), "%q is not declared (`default_nettype none)", id.Name)
					continue
				}
				n.ImplicitNets = append(n.ImplicitNets, ImplicitNet{Name: id.Name, At: id.Pos(), Width: 1})
			}
		case *ast.GenerateRegion:
			e.implicitNets(n, scope, d.Body)
		}
	}
}

// scopeImplicitNets leaves each generate block only the implicit nets that are
// its own: a name already implied around it, earlier in the source, is that net
// (LRM 6.10).
func scopeImplicitNets(d *Design) {
	d.Walk(func(n *Node) bool {
		if n.Kind != KindBlock || len(n.ImplicitNets) == 0 {
			return true
		}
		n.ImplicitNets = slices.DeleteFunc(n.ImplicitNets, func(net ImplicitNet) bool {
			for p := n.Parent; p != nil; p = p.Parent {
				for _, outer := range p.ImplicitNets {
					if ident.Same(outer.Name, net.Name) && !after(outer.At, net.At) {
						return true
					}
				}
				if p.Kind != KindBlock {
					break
				}
			}
			return false
		})
		return true
	})
}

// after reports whether a is after b in the same file.
func after(a, b ast.Position) bool {
	return a.File == b.File && (a.Line > b.Line || a.Line == b.Line && a.Character > b.Character)
}

// noImplicitNets reports whether an undeclared name in n is an error rather
// than an implicit net: the `default_nettype where n's module was declared says,
// and Options.DefaultNettype where there was none (LRM 22.8).
func (e *elaborator) noImplicitNets(n *Node) bool {
	for n != nil && n.Kind == KindBlock {
		n = n.Parent
	}
	if n != nil && n.Def != nil {
		if c, ok := n.Def.Decl.(*ast.Container); ok && c.DefaultNettype != "" {
			return c.DefaultNettype == "none"
		}
	}
	return e.opts.DefaultNettype == "none"
}

// unparen strips the parentheses around an expression.
func unparen(e ast.Expr) ast.Expr {
	for {
		p, ok := e.(*ast.Paren)
		if !ok {
			return e
		}
		e = p.X
	}
}

// declOf is the declaration of a symbol, or nil for none.
func declOf(s *sema.Symbol) ast.Node {
	if s == nil {
		return nil
	}
	return s.Decl
}

// netKeywords are the built-in net types (LRM 6.6).
var netKeywords = map[string]bool{
	"wire": true, "tri": true, "wand": true, "wor": true, "triand": true, "trior": true,
	"tri0": true, "tri1": true, "supply0": true, "supply1": true, "uwire": true, "trireg": true,
}

// portHasDefault reports whether the port can be left unconnected by ".*": it
// has a default value (LRM 23.2.2.4).
func portHasDefault(p *sema.Symbol) bool {
	d, ok := p.Decl.(*ast.Port)
	return ok && d.DefaultExpr != nil
}
