package sema

import (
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
	c.containmentRules(s, d, members)
	if !packed {
		return
	}
	width, widthOf := -1, ""
	for i := range members {
		m := &members[i]
		if len(m.UnpackedDims) > 0 {
			c.set.Add(diag.Diagnostic{Code: diag.CodeInvalidType, Clause: "7.2.1", Severity: diag.Error, Range: m.Pos(),
				Message: "member " + m.Name + " of a packed aggregate cannot be an unpacked array"})
			continue
		}
		t, _ := c.m.ResolveType(s, &m.Type)
		if IsInvalid(t) || unknownType(t) || isTypeParam(Resolve(t)) {
			continue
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
					Message: "member " + m.Name + " of a packed union has a different width from " + widthOf + ""})
			}
		}
	}
}

// containmentRules reports a member of the struct or union d whose value holds
// a value of d. That cannot be: a type is declared before it is referred to,
// and a forward typedef cannot make structures refer to each other either, as
// there are no handles to them (LRM 6.18). It goes by the declarations, not the
// resolved types, so what it reports does not depend on which was asked first.
func (c *nameChecker) containmentRules(s *Scope, d ast.Decl, members []ast.Variable) {
	for i := range members {
		m := &members[i]
		if c.holds(s, &m.Type, m.UnpackedDims, d, map[*Symbol]bool{}) {
			c.set.Add(diag.Diagnostic{Code: diag.CodeInvalidType, Clause: "6.18", Severity: diag.Error, Range: m.Pos(),
				Message: "member " + m.Name + " holds the type it is a member of, which a struct or union cannot"})
		}
	}
}

// holds reports whether a value of the type t with the unpacked dimensions
// dims, written in scope s, holds a value of the struct or union d. A class is
// held by handle, so what it declares is not looked at.
func (c *nameChecker) holds(s *Scope, t *ast.Type, dims []ast.Dim, d ast.Decl, seen map[*Symbol]bool) bool {
	for i := range dims {
		// The index type of an associative array, "[T]".
		switch x := dims[i].LeftExpr.(type) {
		case *ast.TypeExpr:
			if dims[i].RightExpr == nil && c.holds(s, &x.Type, nil, d, seen) {
				return true
			}
		case *ast.TypeOrExpr:
			if id, ok := x.X.(*ast.Ident); ok && dims[i].RightExpr == nil && c.holdsNamed(s, "", id.Name, d, seen) {
				return true
			}
		}
	}
	switch {
	case t.Inline != nil:
		return c.holdsAggregate(s, t.Inline, d, seen)
	case t.InterfacePort != "" || t.Name == "":
		return false
	}
	return c.holdsNamed(s, t.PackageQualifier, t.Name, d, seen)
}

// holdsNamed is holds for a type given by name.
func (c *nameChecker) holdsNamed(s *Scope, qualifier, name string, d ast.Decl, seen map[*Symbol]bool) bool {
	var sym *Symbol
	if qualifier != "" {
		sym = s.LookupQualified(append(splitQual(qualifier), name)).Symbol
	} else {
		sym = s.Lookup(name).Symbol
	}
	if sym == nil || seen[sym] {
		return false
	}
	seen[sym] = true
	td, ok := sym.Decl.(*ast.Typedef)
	if !ok {
		return false
	}
	switch u := td.Underlying.(type) {
	case *ast.TypeAlias:
		return c.holds(sym.Scope, &u.Type, td.UnpackedDims, d, seen)
	case *ast.Struct, *ast.Union:
		return c.holdsAggregate(sym.Scope, u, d, seen)
	}
	return false
}

// holdsAggregate is holds for the struct or union a, declared in scope s.
func (c *nameChecker) holdsAggregate(s *Scope, a, d ast.Decl, seen map[*Symbol]bool) bool {
	if a == d {
		return true
	}
	var members []ast.Variable
	switch n := a.(type) {
	case *ast.Struct:
		members = n.Members
	case *ast.Union:
		members = n.Members
	}
	for i := range members {
		if c.holds(s, &members[i].Type, members[i].UnpackedDims, d, seen) {
			return true
		}
	}
	return false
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
// of a built-in net is 4-state integral (LRM 6.7.1), a charge strength belongs
// to a trireg, and a drive strength pairs a 0 strength with a 1 strength,
// neither of them highz together (LRM 6.3.2). A "const" variable has a value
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
		}
	}
	if n.Type.Name == "" || builtinNets[n.Type.Name] {
		return
	}
	t, _ := c.m.ResolveType(s, &n.Type)
	if t == nil || IsInvalid(t) || unknownType(t) || isTypeParam(Resolve(t)) {
		return
	}
	if !IsIntegral(t) || !IsFourState(t) {
		c.set.Add(diag.Diagnostic{Code: diag.CodeInvalidType, Clause: "6.7.1", Severity: diag.Error, Range: n.Pos(),
			Message: "the data type of a " + net + " is 4-state integral, not " + t.String() + ""})
	}
}

// nettypeRules checks the data type of a user-defined nettype: 4-state
// integral, real, or an unpacked array or struct of these (LRM 6.6.7).
func (c *nameChecker) nettypeRules(s *Scope, n *ast.Nettype) {
	if s == nil || c.suppress > 0 || n.Type.Name == "" {
		return
	}
	t, _ := c.m.ResolveType(s, &n.Type)
	if t == nil || IsInvalid(t) || unknownType(t) || isTypeParam(Resolve(t)) {
		return
	}
	var ok func(t Type, depth int) bool
	ok = func(t Type, depth int) bool {
		if depth > 8 {
			return true
		}
		switch r := Resolve(t).(type) {
		case *Real:
			return true
		case *UnpackedArray:
			return ok(r.Elem, depth+1)
		case *Struct:
			return true
		}
		return IsIntegral(t) && IsFourState(t)
	}
	if !ok(t, 0) {
		c.set.Add(diag.Diagnostic{Code: diag.CodeInvalidType, Clause: "6.6.7", Severity: diag.Error, Range: n.Pos(),
			Message: "the data type of a nettype cannot be " + t.String() + ""})
	}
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
		c.ignore[k] = true
	}
	for _, p := range n.Ports {
		c.ignore[p.Name] = true
	}
	ast.Walk(w, n.Body)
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
		c.externAnsiRedeclared(n)
		return
	}
	if ex := c.m.comp.index().externs[n.Name]; ex != nil && len(ex.Ports) != len(n.Ports) && !n.WildcardPorts {
		c.set.Add(diag.Diagnostic{Code: diag.CodeInvalidType, Clause: "23.5", Severity: diag.Error, Range: n.Pos(),
			Message: "module " + n.Name + " has " + strconv.Itoa(len(n.Ports)) + " port(s), but its extern declaration has " + strconv.Itoa(len(ex.Ports)) + ""})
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

// externAnsiRedeclared checks "module m (.*);" against an ANSI extern
// declaration: (.*) places the extern's ports on the module as they are
// written there (LRM 23.5), so the module has an ANSI header, and its body
// cannot declare those ports again (LRM 23.2.2.2). With a non-ANSI extern the
// body declares them, as the clause's example does.
func (c *nameChecker) externAnsiRedeclared(n *ast.Container) {
	ex := c.m.comp.index().externs[n.Name]
	if ex == nil {
		return
	}
	ansi := map[string]bool{}
	for i := range ex.Ports {
		p := &ex.Ports[i]
		if p.Direction != "" || p.Type.Name != "" || len(p.Type.PackedDims) > 0 || p.Var || p.NetType != "" {
			ansi[p.Name] = true
		}
	}
	if len(ansi) == 0 {
		return
	}
	for _, d := range n.Body {
		if pd, ok := d.(*ast.PortDecl); ok && ansi[pd.Name] {
			c.set.Add(diag.Diagnostic{Code: diag.CodeInvalidType, Clause: "23.5", Severity: diag.Error, Range: pd.Pos(),
				Message: "port " + pd.Name + " comes from the ANSI extern declaration, so it cannot be declared again"})
		}
	}
}
