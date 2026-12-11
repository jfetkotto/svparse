package sema

import (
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
		c.set.Add(diag.Diagnostic{Code: diag.CodeInvalidType, Severity: diag.Error, Range: d.Pos(), Message: "a struct needs at least one member (LRM 7.2)"})
		return
	}
	if !packed {
		return
	}
	width, widthOf := -1, ""
	for i := range members {
		m := &members[i]
		if len(m.UnpackedDims) > 0 {
			c.set.Add(diag.Diagnostic{Code: diag.CodeInvalidType, Severity: diag.Error, Range: m.Pos(),
				Message: "member " + m.Name + " of a packed aggregate cannot be an unpacked array (LRM 7.2.1)"})
			continue
		}
		t, _ := c.m.ResolveType(s, &m.Type)
		if IsInvalid(t) || unknownType(t) || isTypeParam(Resolve(t)) {
			continue
		}
		if !IsIntegral(t) {
			c.set.Add(diag.Diagnostic{Code: diag.CodeInvalidType, Severity: diag.Error, Range: m.Pos(),
				Message: "member " + m.Name + " of a packed aggregate is " + t.String() + ", which is not a packed type (LRM 7.2.1)"})
			continue
		}
		if isUnion && !soft && !tagged {
			w, ok := Bits(t)
			switch {
			case !ok:
			case width < 0:
				width, widthOf = w, m.Name
			case w != width:
				c.set.Add(diag.Diagnostic{Code: diag.CodeInvalidType, Severity: diag.Error, Range: m.Pos(),
					Message: "member " + m.Name + " of a packed union has a different width from " + widthOf + " (LRM 7.3.1)"})
			}
		}
	}
}

// packedDimRules checks the packed dimensions of a type: each has a range, and
// they apply to an integral type, not to a real or a string (LRM 7.4.1).
func (c *nameChecker) packedDimRules(base Type, t *ast.Type) {
	if c.suppress > 0 {
		return
	}
	for i := range t.PackedDims {
		d := &t.PackedDims[i]
		if d.LeftExpr == nil && !d.Wildcard && len(d.Left) == 0 {
			c.set.Add(diag.Diagnostic{Code: diag.CodeInvalidType, Severity: diag.Error, Range: t.Position,
				Message: "a packed dimension needs a range (LRM 7.4.1)"})
			return
		}
	}
	if len(t.PackedDims) == 0 || base == nil {
		return
	}
	switch r := Resolve(base); {
	case r == String, IsReal(r):
		c.set.Add(diag.Diagnostic{Code: diag.CodeInvalidType, Severity: diag.Error, Range: t.Position,
			Message: "a packed array cannot be made of " + base.String() + " (LRM 7.4.1)"})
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
			c.set.Add(diag.Diagnostic{Code: diag.CodeInvalidType, Severity: diag.Error, Range: d.LeftExpr.Pos(),
				Message: "an associative array cannot be indexed by " + r.String() + " (LRM 7.8.5)"})
		}
	}
}
