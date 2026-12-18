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
	case *ast.Port:
		return in.netDataProblem(s, n.NetType, &n.Type, n.Pos())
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
	return in.netDataProblem(s, net, &n.Type, n.Pos())
}

// netDataProblem is the 6.7.1 rule for a net of the given net type and data
// type, as its type parameters are given by the instance.
func (in *Instance) netDataProblem(s *Scope, net string, typ *ast.Type, at ast.Position) []diag.Diagnostic {
	if !builtinNets[net] || typ.Name == "" || builtinNets[typ.Name] {
		return nil
	}
	where, _ := in.m.ResolveType(s, typ)
	if where == nil || unknownType(where) || !validNetData(where, map[Type]bool{}) {
		return nil // not a type yet, or reported where it is written
	}
	b := in.binder(s)
	defer b.evaluation()()
	t := b.resolveType(typ)
	if t == nil || unknownType(t) || validNetData(t, map[Type]bool{}) {
		return nil
	}
	return []diag.Diagnostic{{Code: diag.CodeInvalidType, Clause: "6.7.1", Severity: diag.Error, Range: at,
		Message: "the data type of a " + net + " is 4-state integral, or an unpacked array, struct or union of such types, not " + t.String()}}
}

func (in *Instance) checkEnumBase(s *Scope, e *ast.Enum) []diag.Diagnostic {
	if e.BaseType.Name == "" {
		return nil
	}
	where := enumBase(in.m.newBinder(s).resolveType(&e.BaseType))
	if IsInvalid(where) || !(isTypeParam(Resolve(where)) || packedHoldsTypeParam(where, 0) || enumBaseDependsOnParam(s, e)) {
		return nil // known where it is written, and checked there
	}
	// The base and the member values (LRM 6.19), with the types the instance
	// gives its parameters.
	b := in.binder(s)
	defer b.evaluation()()
	ck := &checker{m: in.m}
	ck.checkEnumWith(b, e, false)
	return ck.set.Sorted()
}
