package sema

import (
	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
)

// CheckDeclaration reports what only an instance's own parameters decide about
// a declaration. Where a net's data type or an enum's base type is written, a
// type parameter an instance may override is not yet a known type, so the rules
// of LRM 6.7.1 and 6.19 are not applied to it there (see validNetData). Here
// they are, with the type the instance gives it, and only when the declaration
// was let through where it is written: what that already reported is not
// reported again.
func (in *Instance) CheckDeclaration(s *Scope, d ast.Node) []diag.Diagnostic {
	if s == nil {
		return nil
	}
	switch n := d.(type) {
	case *ast.Variable:
		return in.checkNetData(s, n)
	case *ast.Enum:
		return in.checkEnumBase(s, n)
	}
	return nil
}

func (in *Instance) checkNetData(s *Scope, n *ast.Variable) []diag.Diagnostic {
	net := n.NetType
	if net == "" && builtinNets[n.Type.Name] {
		net = n.Type.Name
	}
	if !builtinNets[net] || n.Type.Name == "" || builtinNets[n.Type.Name] {
		return nil
	}
	where, _ := in.m.ResolveType(s, &n.Type)
	if where == nil || unknownType(where) || !validNetData(where, map[Type]bool{}) {
		return nil // not a type yet, or reported where it is written
	}
	b := in.binder(s)
	defer b.evaluation()()
	t := b.resolveType(&n.Type)
	if t == nil || unknownType(t) || validNetData(t, map[Type]bool{}) {
		return nil
	}
	return []diag.Diagnostic{{Code: diag.CodeInvalidType, Clause: "6.7.1", Severity: diag.Error, Range: n.Pos(),
		Message: "the data type of a " + net + " is 4-state integral, or an unpacked array, struct or union of such types, not " + t.String()}}
}

func (in *Instance) checkEnumBase(s *Scope, e *ast.Enum) []diag.Diagnostic {
	if e.BaseType.Name == "" {
		return nil
	}
	where := enumBase(in.m.newBinder(s).resolveType(&e.BaseType))
	if IsInvalid(where) || !(isTypeParam(Resolve(where)) || packedHoldsTypeParam(where, 0)) {
		return nil // known where it is written, and checked there
	}
	b := in.binder(s)
	defer b.evaluation()()
	base := enumBase(b.resolveType(&e.BaseType))
	if IsInvalid(base) || isTypeParam(Resolve(base)) {
		return nil
	}
	// A type_identifier is an enum base only if it denotes an integer atom type,
	// to which no packed dimension may be added, or an integer vector type
	// (LRM 6.19 footnote 19).
	bad := !IsIntegral(base)
	if !bad && len(e.BaseType.PackedDims) > 0 {
		name := e.BaseType
		name.PackedDims = nil
		named := Resolve(b.resolveType(&name))
		if in, ok := named.(*Integral); ok {
			bad = !in.Base.vector() || in.HasRange
		} else {
			bad = true
		}
	}
	if !bad {
		return nil
	}
	return []diag.Diagnostic{{Code: diag.CodeInvalidEnumValue, Clause: "6.19", Severity: diag.Error, Range: e.BaseType.Pos(),
		Message: "the base type of an enum must be an integral type, not " + base.String()}}
}
