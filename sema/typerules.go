package sema

import (
	"slices"
	"strconv"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
)

// This file checks the shapes of data types that LRM chapter 7 allows:
// packed aggregates hold packed members, a packed dimension has a range, and
// the index of an associative array is a type that can be one.

// aggregateRules checks the members of a struct or union (LRM 7.2, 7.3): a
// struct has a member, every member of a packed one is a packed (integral)
// type, and the members of a packed union have the same width.
func (c *nameChecker) aggregateRules(s *Scope, d ast.Decl) {
	var members []ast.Variable
	packed, soft, tagged, isUnion := false, false, false, false
	switch n := d.(type) {
	case *ast.Struct:
		members, packed = n.Members, n.Packed
	case *ast.Union:
		members, packed, soft, tagged, isUnion = n.Members, n.Packed, n.Soft, n.Tagged, true
	default:
		return
	}
	if s == nil || c.suppress > 0 {
		return
	}
	if len(members) == 0 && !isUnion {
		c.set.Add(diag.Diagnostic{Code: diag.CodeInvalidType, Clause: "7.2", Severity: diag.Error, Range: d.Pos(), Message: "a struct needs at least one member"})
		return
	}
	if !tagged {
		// A void member is legal only within a tagged union, packed or not
		// (LRM 7.2, Syntax 7-1 footnote 20).
		for i := range members {
			m := &members[i]
			if t, _ := c.ask().ResolveType(s, &m.Type); !IsInvalid(t) && Resolve(t) == Void {
				c.set.Add(diag.Diagnostic{Code: diag.CodeInvalidType, Clause: "7.2", Severity: diag.Error, Range: m.Pos(),
					Message: "member " + m.Name + " is void, which is legal only within a tagged union"})
			}
		}
	}
	if !packed {
		return
	}
	width, widthOf := -1, ""
	for i := range members {
		m := &members[i]
		if len(m.UnpackedDims) > 0 {
			if t, _ := c.ask().ResolveType(s, &m.Type); !tagged && !IsInvalid(t) && Resolve(t) == Void {
				continue // reported above
			}
			c.set.Add(diag.Diagnostic{Code: diag.CodeInvalidType, Clause: "7.2.1", Severity: diag.Error, Range: m.Pos(),
				Message: "member " + m.Name + " of a packed aggregate cannot be an unpacked array"})
			continue
		}
		t, _ := c.ask().ResolveType(s, &m.Type)
		if IsInvalid(t) || unknownType(t) || isTypeParam(Resolve(t)) {
			continue
		}
		if Resolve(t) == Void {
			continue // legal in a tagged union (LRM 7.3.2), reported above otherwise
		}
		if !IsIntegral(t) {
			c.set.Add(diag.Diagnostic{Code: diag.CodeInvalidType, Clause: "7.2.1", Severity: diag.Error, Range: m.Pos(),
				Message: "member " + m.Name + " of a packed aggregate is " + t.String() + ", which is not a packed type"})
			continue
		}
		if isUnion && !soft && !tagged {
			w, ok := Bits(t)
			switch {
			case !ok:
			case width < 0:
				width, widthOf = w, m.Name
			case w != width:
				c.set.Add(diag.Diagnostic{Code: diag.CodeInvalidType, Clause: "7.3.1", Severity: diag.Error, Range: m.Pos(),
					Message: "member " + m.Name + " of a packed union has a different width from " + widthOf})
			}
		}
	}
}

// selfReferenceRules reports a typedef whose definition leads back to itself,
// through the types it names or through the expressions in them, as in
// "logic [$bits(s_t)-1:0] x" inside s_t. A type is declared before it is
// referred to, and a forward typedef does not complete it: there are no handles
// to structures (LRM 6.18). It goes by the declarations, not the resolved types,
// so what it reports does not depend on which was asked first. A class is held
// by handle and is not a typedef, so what it declares is not looked at.
func (c *nameChecker) selfReferenceRules(s *Scope, td *ast.Typedef) {
	if s == nil || c.suppress > 0 {
		return
	}
	sym := s.Lookup(td.Name).Symbol
	if sym == nil || sym.Decl != ast.Decl(td) {
		return // a forward declaration of a type checked where it is defined
	}
	if !c.reachesCycle(sym) {
		// Nearly every type, settled once however many refer to it.
		c.specializationRules(sym, td.Pos())
		return
	}
	var members []ast.Variable
	switch u := td.Underlying.(type) {
	case *ast.Struct:
		members = u.Members
	case *ast.Union:
		members = u.Members
	case *ast.TypeAlias:
		if u.Type.PackageQualifier == "" && sameName(u.Type.Name, td.Name) && c.typedefLater(sym.Scope, sym, &u.Type) {
			return // "typedef a_t a_t;" is reported as a use before declaration
		}
		// After "typedef a_t;", or in a scope typedefLater does not look in,
		// "typedef a_t a_t [$];" names the type it declares: a forward
		// typedef is incomplete until the final definition (LRM 6.18), so it
		// is defined in terms of itself.
	}
	report := func(at ast.Position, message string) {
		c.set.Add(diag.Diagnostic{Code: diag.CodeInvalidType, Clause: "6.18", Severity: diag.Error, Range: at, Message: message})
	}
	if members == nil {
		if c.leadsTo(sym.Scope, td, sym, map[*Symbol]bool{}) {
			report(td.Pos(), "type "+td.Name+" is defined in terms of itself")
		}
		return
	}
	// Each member of a struct or union that does so, where it is written.
	for i := range members {
		if c.leadsTo(sym.Scope, &members[i], sym, map[*Symbol]bool{}) {
			report(members[i].Pos(), "member "+members[i].Name+" depends on "+td.Name+", the type it is a member of")
		}
	}
	for i := range td.UnpackedDims {
		d := &td.UnpackedDims[i]
		for _, x := range []ast.Expr{d.LeftExpr, d.RightExpr} {
			if x != nil && c.leadsTo(sym.Scope, x, sym, map[*Symbol]bool{}) {
				report(td.Pos(), "type "+td.Name+" is defined in terms of itself")
				return
			}
		}
	}
}

// reachesCycle reports whether the definition of the typedef or type
// parameter sym leads to a typedef that is defined in terms of itself, sym or
// another.
func (c *nameChecker) reachesCycle(sym *Symbol) bool {
	if r, ok := c.cyclic[sym]; ok {
		return r
	}
	if c.cyclic == nil {
		c.cyclic = map[*Symbol]bool{}
	}
	c.cyclic[sym] = true // what it says to a walk that comes back to it
	r := false
	for _, ref := range typedefRefs(sym.Scope, definition(sym)) {
		r = c.reachesCycle(ref) || r
	}
	c.cyclic[sym] = r
	return r
}

// leadsTo reports whether n, written in scope s, refers to the typedef target,
// directly or through the definitions of other typedefs.
func (c *nameChecker) leadsTo(s *Scope, n ast.Node, target *Symbol, seen map[*Symbol]bool) bool {
	for _, ref := range typedefRefs(s, n) {
		if ref == target {
			return true
		}
		// One that reaches no cycle cannot lead back to target.
		if !seen[ref] && c.reachesCycle(ref) {
			seen[ref] = true
			if c.leadsTo(ref.Scope, definition(ref), target, seen) {
				return true
			}
		}
	}
	return false
}

// typedefRefs are the typedefs that n, written in scope s, names as a type or in
// an expression, and the type parameters no instance can override: such a
// parameter is the type its default names, as a typedef is (LRM 6.20.1,
// 6.20.4), so "localparam type T = C; typedef T q_t [$]; typedef q_t C;"
// defines C in terms of itself. One that can be overridden is left out: an
// instance may give it a type that closes no cycle.
func typedefRefs(s *Scope, n ast.Node) []*Symbol {
	return slices.DeleteFunc(refsIn(s, n), func(sym *Symbol) bool {
		if _, ok := sym.Decl.(*ast.Typedef); ok {
			return false
		}
		p, ok := sym.Decl.(*ast.Parameter)
		return !ok || sym.Kind != SymTypeParam || p.DefaultExpr == nil || !ParamIsLocal(sym)
	})
}

// references are the typedefs, parameters, variables and functions that n,
// written in scope s, names, those it selects from a handle or a virtual
// interface, and the parameters of the classes it names, which a specialization
// of them needs.
func (m *Model) references(s *Scope, n ast.Node) []*Symbol {
	var out []*Symbol
	w := refWalk{s: s, members: m}
	ast.Inspect(n, w.visit)
	for _, sym := range w.found {
		switch d := sym.Decl.(type) {
		case *ast.Typedef, *ast.Parameter, *ast.Variable, *ast.Function, *ast.ModportItem:
			out = append(out, sym)
		case *ast.Class:
			if sym.Child == nil {
				continue
			}
			for i := range d.Params {
				if p, ok := sym.Child.Own(d.Params[i].Name); ok {
					out = append(out, p)
				}
			}
		}
	}
	return out
}

// refsIn is what each type name and expression name in n, written in scope s,
// stands for.
func refsIn(s *Scope, n ast.Node) []*Symbol {
	if n == nil {
		return nil
	}
	w := refWalk{s: s}
	ast.Inspect(n, w.visit)
	return w.found
}

type refWalk struct {
	s     *Scope
	found []*Symbol
	// scopes is set to find the classes and typedefs before "::" as well,
	// whether or not they are given values.
	scopes bool
	// members is set to find the members of classes and interfaces selected
	// from a variable as well (see declaredMember).
	members *Model
}

// declaredMember is what e, written in scope s, selects from a variable declared
// as a handle of a class or as a virtual interface, by the names alone. It is
// nil for anything else.
func (m *Model) declaredMember(s *Scope, e *ast.MemberSelect) *Symbol {
	x := e.X
	for ix, ok := x.(*ast.Index); ok; ix, ok = x.(*ast.Index) {
		x = ix.X
	}
	var v *Symbol
	switch x := x.(type) {
	case *ast.Ident:
		v = s.valueAt(x.Name, x.Pos(), x)
	case *ast.ScopedName:
		if path, ok := scopedPath(x); ok {
			v = s.LookupQualifiedAt(path, x.Pos()).Symbol
		}
	case *ast.MemberSelect:
		v = m.declaredMember(s, x)
	}
	if v == nil {
		return nil
	}
	d, ok := v.Decl.(*ast.Variable)
	if !ok || d.Type.Name == "" || d.Type.Inline != nil {
		return nil
	}
	t := &d.Type
	var of *Symbol
	if t.PackageQualifier != "" {
		of = v.Scope.LookupQualifiedAt(append(splitQual(t.PackageQualifier), t.Name), t.Position).Symbol
	} else {
		of = v.Scope.valueAt(t.Name, t.Pos(), t)
	}
	if of = m.classOf(of, 0); of != nil && of.Child != nil {
		if sym, ok := of.Child.Own(e.Member); ok {
			return sym
		}
		sym, _ := m.inheritedMember(of.Child, e.Member, nil)
		return sym
	}
	if def, ok := m.comp.Lookup(t.Name); ok && def.Kind == DefInterface && m.defs[def] != nil {
		if sym, ok := m.defs[def].Own(e.Member); ok {
			return sym
		}
		return m.modportPort(m.defs[def], t.Modport, e.Member)
	}
	return nil
}

// prefixes refers to the scopes of the name path, written at at.
func (w *refWalk) prefixes(path []string, at ast.Position) {
	for i := 1; w.scopes && i < len(path); i++ {
		w.refer(lookupPath(w.s, path[:i], at))
	}
}

func (w *refWalk) refer(sym *Symbol) {
	if sym != nil {
		w.found = append(w.found, sym)
	}
}

func (w *refWalk) visit(n ast.Node) bool {
	switch x := n.(type) {
	case *ast.Type:
		switch {
		case x.Name == "" || x.Inline != nil || x.TypeRef != nil || x.InterfacePort != "":
		case x.PackageQualifier != "":
			segs := splitQual(x.PackageQualifier)
			path := append(segs[:len(segs):len(segs)], x.Name)
			w.refer(w.s.LookupQualifiedAt(path, x.Position).Symbol)
			w.prefixes(path, x.Position)
			if len(x.QualifierOverrides) > 0 && x.QualifierSegment < len(segs) {
				w.refer(lookupPath(w.s, segs[:x.QualifierSegment+1], x.Position))
			}
			for i, ov := range x.ScopeOverrides {
				if len(ov) > 0 && i < len(segs) {
					w.refer(lookupPath(w.s, segs[:i+1], x.Position))
				}
			}
		default:
			w.refer(w.s.valueAt(x.Name, x.Pos(), x))
		}
	case *ast.Ident:
		w.refer(w.s.valueAt(x.Name, x.Pos(), x))
	case *ast.MemberSelect:
		if w.members != nil {
			w.refer(w.members.declaredMember(w.s, x))
		}
	case *ast.ParameterizedName:
		if path, ok := exprPath(x); ok && w.scopes {
			w.refer(lookupPath(w.s, path, x.Pos()))
			w.prefixes(path, x.Pos())
		}
	case *ast.ScopedName:
		if path, ok := scopedPath(x); ok {
			w.refer(w.s.LookupQualifiedAt(path, x.Pos()).Symbol)
			w.prefixes(path, x.Pos())
			// The names before the last are scopes, not references; the
			// values given to them, "C#($bits(a_t))::b_t", are.
			for i, ov := range scopedOverrides(x) {
				if len(ov) > 0 && i < len(path)-1 {
					w.refer(lookupPath(w.s, path[:i+1], x.Pos()))
				}
				for j := range ov {
					if ov[j].ValueExpr != nil {
						ast.Inspect(ov[j].ValueExpr, w.visit)
					}
				}
			}
			return false
		}
	}
	return true
}

// definition is what the typedef or type parameter sym is defined by: the
// typedef's declaration, or the parameter's default.
func definition(sym *Symbol) ast.Node {
	if p, ok := sym.Decl.(*ast.Parameter); ok {
		if p.DefaultExpr == nil {
			return nil
		}
		return p.DefaultExpr
	}
	return sym.Decl
}

// packedDimRules checks the packed dimensions of a type: each has a range, and
// they apply to an integral type, not to a real or a string (LRM 7.4.1).
func (c *nameChecker) packedDimRules(base Type, t *ast.Type) {
	if c.suppress > 0 {
		return
	}
	for i := range t.PackedDims {
		d := &t.PackedDims[i]
		if d.LeftExpr == nil && !d.Wildcard {
			if c.open[t] {
				continue // an open array of a DPI import (LRM 35.5.6.1)
			}
			c.set.Add(diag.Diagnostic{Code: diag.CodeInvalidType, Clause: "7.4.1", Severity: diag.Error, Range: t.Position,
				Message: "a packed dimension needs a range"})
			return
		}
	}
	if len(t.PackedDims) == 0 || base == nil {
		return
	}
	switch r := Resolve(base); {
	case r == String, IsReal(r):
		c.set.Add(diag.Diagnostic{Code: diag.CodeInvalidType, Clause: "7.4.1", Severity: diag.Error, Range: t.Position,
			Message: "a packed array cannot be made of " + base.String() + ""})
	}
}

// indexTypeRules checks the index type of an associative array: any type with
// an equality operator, so not a real or shortreal (LRM 7.8.5).
func (c *nameChecker) indexTypeRules(s *Scope, dims []ast.Dim) {
	if s == nil || c.suppress > 0 {
		return
	}
	for i := range dims {
		d := &dims[i]
		if d.RightExpr != nil || d.LeftExpr == nil {
			continue
		}
		var idx Type
		b := c.m.newBinder(s)
		switch x := d.LeftExpr.(type) {
		case *ast.TypeExpr:
			idx = b.resolveType(&x.Type)
		case *ast.TypeOrExpr:
			if s.ClassifyName(x) == NameType {
				idx = b.typeFromName(x.X)
			}
		}
		if idx == nil || IsInvalid(idx) {
			continue
		}
		if r, ok := Resolve(idx).(*Real); ok {
			c.set.Add(diag.Diagnostic{Code: diag.CodeInvalidType, Clause: "7.8.5", Severity: diag.Error, Range: d.LeftExpr.Pos(),
				Message: "an associative array cannot be indexed by " + r.String() + ""})
		}
	}
}

// builtinNets are the net types of LRM 6.6.
var builtinNets = map[string]bool{
	"wire": true, "tri": true, "wand": true, "wor": true, "triand": true, "trior": true,
	"tri0": true, "tri1": true, "supply0": true, "supply1": true, "uwire": true, "trireg": true,
}

// netRules checks a variable declaration that declares a net: the data type
// of a built-in net is made of 4-state bits (LRM 6.7.1), a charge strength belongs
// to a trireg, and a drive strength requires a continuous assignment to each
// net in the same declaration (LRM 6.3.2). A "const" variable has a value
// (LRM 6.20.6).
func (c *nameChecker) netRules(s *Scope, n *ast.Variable) {
	if c.suppress > 0 || s == nil {
		return
	}
	if n.Const && n.InitialExpr == nil && s.Kind != ScopeClass {
		c.set.Add(diag.Diagnostic{Code: diag.CodeInvalidType, Clause: "6.20.6", Severity: diag.Error, Range: n.Pos(),
			Message: "a const variable needs an initial value"})
	}
	net := n.NetType
	if net == "" && builtinNets[n.Type.Name] {
		net = n.Type.Name
	}
	// A delay belongs to a net declaration, so to a net of a built-in net
	// type, an interconnect or a user-defined net type (LRM 6.7).
	// The net type of a net declaration is a nettype_identifier, which a package
	// does not qualify (LRM 6.7, A.2.1.3).
	isNettype := n.Type.PackageQualifier == "" && namesNettype(s, &n.Type)
	if len(n.Delay) > 0 && !builtinNets[net] && n.Type.Name != "interconnect" && !isNettype {
		c.set.Add(diag.Diagnostic{Code: diag.CodeInvalidType, Clause: "6.7", Severity: diag.Error, Range: n.Pos(),
			Message: "a delay applies to a net, and " + n.Name + " is a variable"})
	}
	// "nt #(1:2:3) n;" reads as parameter overrides until the name is known to be
	// a nettype, whose delay_control is one delay (LRM 6.7): not a list, not named.
	if isNettype && len(n.Type.ParamOverrides) > 0 {
		one := len(n.Type.ParamOverrides) == 1 && n.Type.ParamOverrides[0].Name == ""
		if !one {
			c.set.Add(diag.Diagnostic{Code: diag.CodeInvalidType, Clause: "6.7", Severity: diag.Error, Range: n.Pos(),
				Message: "a net of a user-defined net type takes one delay, " + n.Type.Name + " is given a list"})
		}
	}
	if !builtinNets[net] {
		return
	}
	if net != "trireg" && len(n.DriveStrength) == 1 {
		switch n.DriveStrength[0] {
		case "small", "medium", "large":
			c.set.Add(diag.Diagnostic{Code: diag.CodeInvalidType, Clause: "6.3.2.1", Severity: diag.Error, Range: n.Pos(),
				Message: "a charge strength applies to a trireg, not a " + net + ""})
		}
	}
	if len(n.DriveStrength) == 2 {
		a, b := n.DriveStrength[0], n.DriveStrength[1]
		zero := func(x string) bool {
			return x == "supply0" || x == "strong0" || x == "pull0" || x == "weak0" || x == "highz0"
		}
		one := func(x string) bool {
			return x == "supply1" || x == "strong1" || x == "pull1" || x == "weak1" || x == "highz1"
		}
		switch {
		case a == "highz0" && b == "highz1" || a == "highz1" && b == "highz0":
			c.set.Add(diag.Diagnostic{Code: diag.CodeInvalidType, Clause: "6.3.2.2", Severity: diag.Error, Range: n.Pos(),
				Message: "a drive strength cannot be highz for both values"})
		case zero(a) && zero(b) || one(a) && one(b):
			c.set.Add(diag.Diagnostic{Code: diag.CodeInvalidType, Clause: "6.3.2.2", Severity: diag.Error, Range: n.Pos(),
				Message: "a drive strength gives one strength for 0 and one for 1"})
		case !zero(a) && !one(a) || !zero(b) && !one(b):
			c.set.Add(diag.Diagnostic{Code: diag.CodeInvalidType, Clause: "A.2.2.2", Severity: diag.Error, Range: n.Pos(),
				Message: "a charge strength cannot be part of a drive strength pair"})
		case n.InitialExpr == nil:
			c.set.Add(diag.Diagnostic{Code: diag.CodeInvalidType, Clause: "6.3.2", Severity: diag.Error, Range: n.Pos(),
				Message: "a drive strength requires a continuous assignment to " + n.Name + " in its declaration"})
		}
	}
	// An array of nets has a fixed size, whatever its element type, which the
	// declaration may leave implicit (LRM 6.7.1 b).
	if !c.fixedSizeDims(s, n) {
		c.set.Add(diag.Diagnostic{Code: diag.CodeInvalidType, Clause: "6.7.1", Severity: diag.Error, Range: n.Pos(),
			Message: "an array of nets has a fixed size, " + n.Name + " is a dynamic or associative array or a queue"})
		return
	}
	// Footnote 16 of the net_declaration syntax (LRM 6.7): the advisory
	// keywords describe the bits of a vector, so there has to be one.
	if n.NetQualifier != "" && c.noPackedDim(s, n) {
		c.set.Add(diag.Diagnostic{Code: diag.CodeInvalidType, Clause: "6.7", Severity: diag.Error, Range: n.Pos(),
			Message: n.NetQualifier + " needs a packed dimension, and " + n.Name + " has none"})
	}
	if n.Type.Name == "" || builtinNets[n.Type.Name] {
		return
	}
	t, _ := c.m.ResolveType(s, &n.Type)
	if t == nil || IsInvalid(t) || unknownType(t) || isTypeParam(Resolve(t)) {
		return
	}
	if !validNetData(t, map[Type]bool{}) {
		c.set.Add(diag.Diagnostic{Code: diag.CodeInvalidType, Clause: "6.7.1", Severity: diag.Error, Range: n.Pos(),
			Message: "the data type of a " + net + " is 4-state integral, or an unpacked array, struct or union of such types, not " + t.String()})
	}
}

// fixedSizeDims reports whether none of n's unpacked dimensions makes a
// dynamic array, a queue or an associative array. A dimension that does not
// resolve, or that is still being typed, is let through: what is wrong with it
// is reported for itself.
func (c *nameChecker) fixedSizeDims(s *Scope, n *ast.Variable) bool {
	b := c.m.newBinder(s)
	for i := range n.UnpackedDims {
		if n.UnpackedDims[i].Incomplete {
			continue
		}
		switch b.unpacked(typeInt, &n.UnpackedDims[i], n.Pos()).(type) {
		case *DynamicArray, *Queue, *AssocArray:
			return false
		}
	}
	return true
}

// noPackedDim reports whether the net n surely has no packed dimension: none
// is written, and its type is a scalar, an enum whose base type is one, an
// unpacked struct or union, or an unpacked array of these. A packed array named
// by a typedef has one, as does an enum based on a vector. A packed struct or
// union and an integer type such as "integer", alone or as the base of an enum,
// are taken to have the [n-1:0] dimension they are treated as having (LRM
// 7.4.1, 20.7), even when n is 1.
func (c *nameChecker) noPackedDim(s *Scope, n *ast.Variable) bool {
	if len(n.Type.PackedDims) > 0 {
		return false
	}
	if n.Type.Name == "" || builtinNets[n.Type.Name] {
		return true
	}
	t, _ := c.m.ResolveType(s, &n.Type)
	for range maxDepth {
		switch u := Resolve(t).(type) {
		case *UnpackedArray:
			t = u.Elem
		case *Enum:
			t = u.Base
		case *Integral:
			return u.Base.vector() && !u.HasRange
		case *Struct:
			return !u.Packed
		case *Union:
			return !u.Packed
		default:
			return false
		}
	}
	return false
}

// validNetData reports whether t may be the data type of a built-in net (LRM
// 6.7.1 a and b): a 4-state integral type, or a fixed-size unpacked array,
// struct or union whose elements are each such a type, so that a net is made
// of 4-state bits only. An element or member whose type is a type parameter or
// did not resolve is let through, as the net's own type is: an override chooses
// the one, and the other is already reported. seen holds the result for each struct and union met,
// so that one used many times is walked once, and one that contains itself,
// which is false while being walked, ends.
func validNetData(t Type, seen map[Type]bool) bool {
	r := Resolve(t)
	if IsInvalid(r) || isTypeParam(r) {
		return true
	}
	var members []Member
	switch r := r.(type) {
	case *Enum:
		if rb := Resolve(r.Base); IsInvalid(rb) || rb == Type(r) {
			return true // reported where its base is written
		}
	case *UnpackedArray:
		return validNetData(r.Elem, seen)
	case *Struct:
		if !r.Packed {
			members = r.Members
		}
	case *Union:
		if !r.Packed {
			members = r.Members
		}
	}
	if members == nil {
		// A packed array or struct built on a type parameter is 4-state or
		// not by what the parameter is given, which is no business of the
		// declaration it is written in (LRM 6.7.1, 6.20.3).
		return IsIntegral(r) && IsFourState(r) || packedHoldsTypeParam(r, 0)
	}
	if valid, ok := seen[r]; ok {
		return valid
	}
	seen[r] = false
	for _, m := range members {
		if !validNetData(m.Type, seen) {
			return false
		}
	}
	seen[r] = true
	return true
}

// typeParamCycle reports a type parameter whose default names itself, directly
// or through other type parameters ("localparam type A = B; localparam type B =
// A;"): a name is declared before it is used in its own definition (LRM 6.18).
// Each parameter of the cycle is reported, as for value parameters.
func (c *nameChecker) typeParamCycle(s *Scope, p *ast.Parameter) {
	if s == nil || c.suppress > 0 || p.Type.Name != "type" || p.DefaultExpr == nil {
		return
	}
	start := s.Lookup(p.Name).Symbol
	if start == nil || start.Decl != ast.Decl(p) {
		return
	}
	var bare func(e ast.Expr) string
	bare = func(e ast.Expr) string {
		switch x := e.(type) {
		case *ast.TypeExpr:
			if x.Type.PackageQualifier == "" && len(x.Type.PackedDims) == 0 && !x.Type.Signed && !x.Type.Unsigned && x.Type.Inline == nil {
				return x.Type.Name
			}
		case *ast.TypeOrExpr:
			return bare(x.X)
		case *ast.RangeSelect:
			return bare(x.X) // "B [1:0]" names B
		case *ast.Ident:
			return x.Name
		}
		return ""
	}
	// A struct default that has itself as a member, at any depth, holds itself.
	if te, ok := p.DefaultExpr.(*ast.TypeExpr); ok && te.Type.Inline != nil {
		var scan func(d ast.Decl, depth int) *ast.Variable
		scan = func(d ast.Decl, depth int) *ast.Variable {
			if depth > maxDepth {
				return nil
			}
			var members []ast.Variable
			switch u := d.(type) {
			case *ast.Struct:
				members = u.Members
			case *ast.Union:
				members = u.Members
			}
			for i := range members {
				m := &members[i]
				if m.Type.Inline != nil {
					if v := scan(m.Type.Inline, depth+1); v != nil {
						return v
					}
				} else if m.Type.PackageQualifier == "" && sameName(m.Type.Name, p.Name) {
					return m
				}
			}
			return nil
		}
		if m := scan(te.Type.Inline, 0); m != nil {
			c.set.Add(diag.Diagnostic{Code: diag.CodeInvalidType, Clause: "6.18", Severity: diag.Error, Range: m.Pos(),
				Message: "member " + m.Name + " depends on " + p.Name + ", which is defined in terms of itself"})
			return
		}
	}
	cur := start
	for i := 0; i < maxDepth; i++ {
		cp, ok := cur.Decl.(*ast.Parameter)
		if !ok || cur.Scope == nil {
			return
		}
		name := bare(cp.DefaultExpr)
		if name == "" {
			return
		}
		next := cur.Scope.Lookup(name).Symbol
		if next == nil || next.Kind != SymTypeParam {
			return
		}
		if cur == start && next != start && next.Pos().File == p.Pos().File && (next.Pos().Line > p.Pos().Line || next.Pos().Line == p.Pos().Line && next.Pos().Character > p.Pos().Character) {
			c.set.Add(diag.Diagnostic{Code: diag.CodeInvalidType, Clause: "6.18", Severity: diag.Error, Range: p.Pos(),
				Message: "type parameter " + name + " is used before its declaration"})
			return
		}
		if next == start {
			c.set.Add(diag.Diagnostic{Code: diag.CodeInvalidType, Clause: "6.18", Severity: diag.Error, Range: p.Pos(),
				Message: "type parameter " + p.Name + " is defined in terms of itself"})
			return
		}
		cur = next
	}
}

// ParamIsLocal reports whether no instance can give a parameter another value
// or type: a localparam, a parameter of a package, the compilation unit or a
// generate block, and one in the body of a design element that has a parameter
// port list, even an empty one (LRM 6.20.1, 6.20.4). So is one in the body of a
// class; a parameter of a class's own port list is not, since each
// specialisation gives it a value.
func ParamIsLocal(sym *Symbol) bool {
	p, ok := sym.Decl.(*ast.Parameter)
	if !ok {
		return false
	}
	if p.IsLocal {
		return true
	}
	if sym.Scope == nil {
		return false
	}
	switch sc := sym.Scope; sc.Kind {
	case ScopePackage, ScopeUnit, ScopeGenerate, ScopeSubroutine, ScopeBlock:
		// A type parameter cannot be overridden by defparam (LRM 6.20.3) and
		// a value parameter of a subroutine or block is taken as local, as slang
		// does.
		return true
	case ScopeClass:
		// Every parameter in a class body is local, with or without a parameter
		// port list; the ones of the port list are the class's to specialise.
		if cl, ok := sc.Node.(*ast.Class); ok {
			for i := range cl.Params {
				if &cl.Params[i] == p {
					return false
				}
			}
			return true
		}
	case ScopeModule, ScopeInterface, ScopeProgram:
		if cont, ok := sc.Node.(*ast.Container); ok {
			h := Header{Params: cont.Params, HasParamList: cont.HasParamList}
			if cont.WildcardPorts {
				h = sc.model().headerOf(sc, cont)
			}
			for i := range h.Params {
				if &h.Params[i] == p {
					return false
				}
			}
			return h.HasParamList || len(h.Params) > 0 // declared in the body
		}
	}
	return false
}

// packedHoldsTypeParam reports whether a packed type is built, at any depth,
// on a type parameter that is still one, which an instance may override and
// whose own state is not known where the net is declared. One that cannot be
// overridden is its declared type by then (see typeParamType).
func packedHoldsTypeParam(t Type, depth int) bool {
	var memo typeMemo[Type, bool]
	return packedHoldsTypeParamIn(t, depth, &memo)
}

func packedHoldsTypeParamIn(t Type, depth int, memo *typeMemo[Type, bool]) bool {
	if depth > maxDepth {
		memo.cuts++
		return false
	}
	var members []Member
	switch r := Resolve(t).(type) {
	case *TypeParam:
		return true
	case *Enum:
		return packedHoldsTypeParamIn(r.Base, depth+1, memo)
	case *PackedArray:
		return packedHoldsTypeParamIn(r.Elem, depth+1, memo)
	case *Struct:
		if !r.Packed {
			return false
		}
		members = r.Members
	case *Union:
		if !r.Packed {
			return false
		}
		members = r.Members
	default:
		return false
	}
	t = Resolve(t)
	if r, ok := memo.getAt(t, depth); ok {
		return r
	}
	cuts := memo.cuts
	for _, m := range members {
		if packedHoldsTypeParamIn(m.Type, depth+1, memo) {
			return memo.put(t, true)
		}
	}
	return memo.putAt(t, false, depth, cuts)
}

// nettypeRules checks the data type of a user-defined nettype (LRM 6.6.7): an
// integral type of either state (an enum, packed array, packed struct or union
// included, as 6.11.1 counts them), a real, or a fixed-size unpacked array,
// struct or union whose elements are each such a type. A string, chandle,
// event, class handle or a dynamic, associative or queue array is not one.
func (c *nameChecker) nettypeRules(s *Scope, n *ast.Nettype) {
	if s == nil || c.suppress > 0 || n.Type.Name == "" {
		return
	}
	t, _ := c.m.ResolveType(s, &n.Type)
	if t == nil || IsInvalid(t) || unknownType(t) || isTypeParam(Resolve(t)) {
		return
	}
	if !validNettypeData(t, 0) {
		c.set.Add(diag.Diagnostic{Code: diag.CodeInvalidType, Clause: "6.6.7", Severity: diag.Error, Range: n.Pos(),
			Message: "the data type of a nettype cannot be " + t.String() + ""})
	}
}

// validNettypeData reports whether t may be the data type of a nettype
// (LRM 6.6.7 a to d). A type nested deeper than any real one is let through
// rather than followed.
func validNettypeData(t Type, depth int) bool {
	if depth > 8 {
		return true
	}
	members := func(ms []Member) bool {
		for _, m := range ms {
			if !validNettypeData(m.Type, depth+1) {
				return false
			}
		}
		return true
	}
	switch r := Resolve(t).(type) {
	case *Real:
		return true
	case *UnpackedArray:
		return validNettypeData(r.Elem, depth+1)
	case *Struct:
		return r.Packed || members(r.Members)
	case *Union:
		return r.Packed || members(r.Members)
	}
	return IsIntegral(t)
}

// letRules resolves the names in the body of a let, whose formal arguments are
// in scope in it, and reports a let that uses itself (LRM 11.12).
func (c *nameChecker) letRules(w *nameWalker, n *ast.Let) {
	if n.Body == nil {
		return
	}
	if c.suppress == 0 && refersTo(n.Body, n.Name) {
		c.set.Add(diag.Diagnostic{Code: diag.CodeInvalidExpression, Clause: "11.12", Severity: diag.Error, Range: n.Pos(),
			Message: "let " + n.Name + " uses itself"})
	}
	saved := c.ignore
	c.ignore = map[string]bool{}
	for k := range saved {
		c.ignore[canonName(k)] = true
	}
	for _, p := range n.Ports {
		c.ignore[canonName(p.Name)] = true
	}
	ast.Walk(&nameWalker{c: c, scope: c.m.within(w.scope, n)}, n.Body)
	c.ignore = saved
}

// portRules checks a port declaration: an inout port is a net, a default value
// belongs to an input or a variable output of an ANSI header, and a port named
// in a non-ANSI header is declared in the body (LRM 23.2.2).
func (c *nameChecker) portRules(s *Scope, p *ast.Port) {
	if s == nil || c.suppress > 0 {
		return
	}
	at := p.Pos()
	add := func(clause string, msg string) {
		c.set.Add(diag.Diagnostic{Code: diag.CodeInvalidType, Clause: clause, Severity: diag.Error, Range: at, Message: msg})
	}
	// The data type of a net port is one a net may have (LRM 6.7.1, 23.2.2.3).
	if builtinNets[p.NetType] && p.Type.Name != "" && !builtinNets[p.Type.Name] {
		if t, _ := c.m.ResolveType(s, &p.Type); t != nil && !unknownType(t) && !isTypeParam(Resolve(t)) && !validNetData(t, map[Type]bool{}) {
			c.set.Add(diag.Diagnostic{Code: diag.CodeInvalidType, Clause: "6.7.1", Severity: diag.Error, Range: p.Pos(),
				Message: "the data type of a " + p.NetType + " is 4-state integral, or an unpacked array, struct or union of such types, not " + t.String()})
		}
	}
	if p.Direction == ast.DirInout && p.Var {
		add("23.2.2.3", "an inout port is a net, not a variable")
	}
	if p.Direction == ast.DirRef && (p.NetType != "" || builtinNets[p.Type.Name]) {
		add("23.2.2.3", "a ref port is a variable, not a net")
	}
	if p.DefaultExpr != nil {
		at = p.DefaultExpr.Pos() // the default is what is out of place
		isNet := p.NetType != "" || p.Type.Name == "wire"
		switch {
		case p.Direction == ast.DirInout:
			add("23.2.2.4", "an inout port cannot have a default value")
		case p.Direction == ast.DirOutput && isNet:
			add("23.2.2.4", "an output net port cannot have a default value")
		case p.FromBody:
			add("23.2.2.4", "a default value is written in an ANSI port declaration, not a non-ANSI one")
		}
	}
}

// headerPorts checks a container whose header lists only names, which the body
// must declare (LRM 23.2.2.1). A header with any direction or type is ANSI,
// where a bare name takes the direction and type before it.
func (c *nameChecker) headerPorts(s *Scope, n *ast.Container) {
	if s == nil || c.suppress > 0 {
		return
	}
	if n.WildcardPorts {
		c.externAnsiRedeclared(s, n)
		return
	}
	if ex := c.m.externOf(s, n); ex != nil && len(ex.Ports)+len(ex.NullPorts) != len(n.Ports)+len(n.NullPorts) {
		c.set.Add(diag.Diagnostic{Code: diag.CodeInvalidType, Clause: "23.5", Severity: diag.Error, Range: n.Pos(),
			Message: "module " + n.Name + " has " + strconv.Itoa(len(n.Ports)+len(n.NullPorts)) + " port(s), but its extern declaration has " + strconv.Itoa(len(ex.Ports)+len(ex.NullPorts))})
	}
	for i := range n.Ports {
		p := &n.Ports[i]
		if !p.FromBody && (p.Direction != "" || p.Type.Name != "" || len(p.Type.PackedDims) > 0 || p.Var || p.NetType != "") {
			return
		}
	}
	for i := range n.Ports {
		p := &n.Ports[i]
		if !p.FromBody && !p.Explicit && !p.Repeated && p.Name != "" {
			c.set.Add(diag.Diagnostic{Code: diag.CodeInvalidType, Clause: "23.2.2.1", Severity: diag.Error, Range: p.Pos(),
				Message: "port " + p.Name + " is listed in the header but declared nowhere"})
		}
	}
}

// externAnsiRedeclared checks "module m (.*);", which needs an extern
// declaration to take its ports from (LRM 23.5), against an ANSI extern
// declaration: (.*) places the extern's ports on the module as they are
// written there (LRM 23.5), so the module has an ANSI header, and its body
// cannot declare those ports again (LRM 23.2.2.2). With a non-ANSI extern the
// body declares them, as the clause's example does.
func (c *nameChecker) externAnsiRedeclared(s *Scope, n *ast.Container) {
	ex := c.m.externOf(s, n)
	if ex == nil {
		c.set.Add(diag.Diagnostic{Code: diag.CodeUndeclared, Clause: "23.5", Severity: diag.Error, Range: n.Pos(),
			Message: n.Name + " takes its ports from an extern declaration with (.*), and none is declared"})
		return
	}
	ansi := map[string]bool{}
	for i := range ex.Ports {
		p := &ex.Ports[i]
		if p.Direction != "" || p.Type.Name != "" || len(p.Type.PackedDims) > 0 || p.Var || p.NetType != "" {
			ansi[canonName(p.Name)] = true
		}
	}
	if len(ansi) == 0 {
		return
	}
	for _, d := range n.Body {
		if pd, ok := d.(*ast.PortDecl); ok && ansi[canonName(pd.Name)] {
			c.set.Add(diag.Diagnostic{Code: diag.CodeInvalidType, Clause: "23.5", Severity: diag.Error, Range: pd.Pos(),
				Message: "port " + pd.Name + " comes from the ANSI extern declaration, so it cannot be declared again"})
		}
	}
}

// openArrays lets the formal arguments of a DPI import have an unsized packed
// dimension, and reports one that is not the only packed dimension (LRM
// 35.5.6.1): "bit [] a" and "logic [] a [3:1]" are open arrays, "bit [][1:3] a"
// is not allowed.
func (c *nameChecker) openArrays(dpiImport bool, args []ast.Arg) {
	if !dpiImport || c.suppress > 0 {
		return
	}
	for i := range args {
		t := &args[i].Type
		unsized := 0
		for _, d := range t.PackedDims {
			if d.LeftExpr == nil && !d.Wildcard {
				unsized++
			}
		}
		if unsized == 0 {
			continue
		}
		if c.open == nil {
			c.open = map[*ast.Type]bool{}
		}
		c.open[t] = true // reported here, not as a dimension without a range
		if len(t.PackedDims) > 1 {
			c.set.Add(diag.Diagnostic{Code: diag.CodeInvalidType, Clause: "35.5.6.1", Severity: diag.Error, Range: t.Position,
				Message: "an unsized dimension is the only packed dimension of a formal argument"})
		}
	}
}
