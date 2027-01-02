package sema

import (
	"fmt"
	"math"
	"slices"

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
	case *ast.TypeRef:
		// A type override can supply a dynamic array where the declaration
		// only knows a type parameter (LRM 6.23, 23.10).
		if n.X == nil || in.env == nil || len(in.env.Types) == 0 {
			return nil
		}
		if e, _ := in.Query(s, n.X); !referencesDynamicElement(e) {
			return nil
		}
		// CheckNames already reported a selection visible at the definition.
		if plain, _ := in.m.Query(s, n.X); !referencesDynamicElement(plain) {
			return []diag.Diagnostic{dynamicElementError(n)}
		}
	case *ast.Parameter:
		// A method localparam needs a constant initializer (LRM 6.20.4)
		// even when nothing reads it. Check it with the class specialization
		// that determines the types and values in the body (LRM 8.25).
		if n.DefaultExpr == nil || !inClassMethod(s) {
			return nil
		}
		if sym, ok := s.Own(n.Name); ok && sym.Decl == n && sym.Kind == SymParameter {
			b := in.binder(s)
			defer b.evaluation()()
			b.methodDefault = true
			if n.Type.Name != "" && IsInvalid(b.typeOfSymbol(sym)) && !needsTarget(n.DefaultExpr) {
				// Even when T::t is still unknown, a self-determined
				// initializer such as $random() can be checked (LRM 11.2.1).
				b.evalText(b.bindSelf(n.DefaultExpr))
			} else {
				b.paramValue(sym)
			}
			ds := b.diags()
			if len(ds) != 0 && in.m.hasOpenBase(enclosingClass(s)) {
				// A missing member may come from the base (LRM 8.13).
				// Follow the same rule as CheckNames.
				ds = slices.DeleteFunc(ds, func(d diag.Diagnostic) bool { return d.Code == diag.CodeUndeclared })
			}
			return ds
		}
	case *ast.TypeAlias:
		if in.env != nil && len(in.env.Types) != 0 && dependentAlias(s, &n.Type) {
			return in.checkAliasMember(s, &n.Type)
		}
	case *ast.Variable:
		return in.checkNetData(s, n)
	case *ast.Port:
		return in.netDataProblem(s, n.NetType, &n.Type, n.Pos())
	case *ast.Enum:
		return in.checkEnumBase(s, n)
	}
	return nil
}

// A typedef may select a type through a type parameter, but the
// specialization must supply a scope with that type (LRM 8.23, 8.25).
func (in *Instance) checkAliasMember(s *Scope, t *ast.Type) []diag.Diagnostic {
	param := s.Lookup(t.PackageQualifier).Symbol
	typ, ok := in.env.Types[param]
	if !ok || unknownType(typ) || isTypeParam(Resolve(typ)) {
		return nil
	}
	b := in.binder(s)
	if cl, ok := Resolve(typ).(*Class); ok {
		member := b.classMember(cl, t.Name)
		if member != nil && member.Kind.IsType() {
			if b.specializedAccess(t, cl, member) && len(t.PackedDims) != 0 {
				b.aliasBase(t, cl, member)
			}
			return b.diags()
		}
		if member == nil && b.openClass(cl) {
			return nil
		}
	}
	b.errorf(diag.CodeInvalidType, "8.23", t.Position, "%s has no member type %q", typ, t.Name)
	return b.diags()
}

// A declaration in a method can be inside statement blocks (LRM 8.6, 9.3).
func inClassMethod(s *Scope) bool {
	for s != nil && s.Kind == ScopeBlock {
		s = s.Parent
	}
	return s != nil && s.Kind == ScopeSubroutine && s.Parent != nil && s.Parent.Kind == ScopeClass
}

// CheckSizes reports a variable, net, port, parameter or typedef whose type is
// more than this tool allows, with the sizes the instance gives its
// parameters: a dimension (see sizeLimits) or the size of an unpacked array,
// struct or union (maxObjectBits). It costs least once the names the
// declarations make have been used, as their types are then known.
func (in *Instance) CheckSizes(s *Scope, d ast.Node) []diag.Diagnostic {
	if s == nil {
		return nil
	}
	switch n := d.(type) {
	case *ast.Variable:
		return append(in.sizeLimits(s, n, n.Name, &n.Type, n.UnpackedDims), in.aggregateSize(s, n.Type.Inline, "")...)
	case *ast.Port:
		return append(in.sizeLimits(s, n, n.Name, &n.Type, n.UnpackedDims), in.aggregateSize(s, n.Type.Inline, "")...)
	case *ast.Parameter:
		if n.Type.Name != "type" {
			return append(in.sizeLimits(s, n, n.Name, &n.Type, n.UnpackedDims), in.aggregateSize(s, n.Type.Inline, "")...)
		}
	case *ast.Typedef:
		switch u := n.Underlying.(type) {
		case *ast.TypeAlias:
			return in.sizeLimits(s, n, n.Name, &u.Type, n.UnpackedDims)
		case *ast.Struct, *ast.Union:
			out := in.aggregateSize(s, u, n.Name)
			if len(n.UnpackedDims) > 0 {
				b := in.binder(s)
				defer b.evaluation()()
				b.wrapUnpacked(b.aggregate(u, n.Name), n.UnpackedDims, n.Pos())
				out = append(out, limitsOnly(b.diags())...)
			}
			return out
		}
	}
	return nil
}

// limitsOnly keeps the limits of this tool that resolving a type reported, and
// that it needs itself with the values the instance has (LRM 6.18), which no
// check of the declaration alone finds.
func limitsOnly(ds []diag.Diagnostic) []diag.Diagnostic {
	var out []diag.Diagnostic
	for _, d := range ds {
		if d.Code == diag.CodeInvalidType && d.Clause == "" || d.Form == tooManySpecs || d.Form == needsItself {
			out = append(out, d)
		}
	}
	return out
}

// sizeLimits reports a dimension of a declaration that is more than this tool
// allows, with the sizes the instance gives its parameters: a vector wider than
// maxWidth bits, an unpacked dimension of more than maxElems elements, or one
// that makes an array larger than maxObjectBits. These are limits of this tool,
// not rules (LRM 6.9.1 and 7.4.2 let an implementation set them), so they cite
// no clause. Such a type is not modelled, so what is said of its uses is left
// out; reporting it here keeps that from being silent. A limit makes the type
// invalid, so a declared name whose type is valid has none, which is the
// common case and costs a cached look. Otherwise the type is resolved again
// rather than read from the cache, as only the caller that fills a cache entry
// sees what filling it reported.
func (in *Instance) sizeLimits(s *Scope, decl ast.Node, name string, typ *ast.Type, dims []ast.Dim) []diag.Diagnostic {
	if len(typ.PackedDims) == 0 && len(dims) == 0 {
		return nil
	}
	b := in.binder(s)
	defer b.evaluation()()
	if sym, ok := s.Own(name); ok && sym.Decl == decl && !IsInvalid(b.typeOfSymbol(sym)) {
		return nil
	}
	b.varType(typ, dims)
	return limitsOnly(b.diags())
}

// aggregateSize reports an unpacked struct or union, declared by d, whose
// members together are more than maxObjectBits (as slang's ObjectTooLarge),
// a limit of this tool. One with a member already too large is left to that
// member's declaration. The type is kept: nothing is built per bit of it.
func (in *Instance) aggregateSize(s *Scope, d ast.Decl, name string) []diag.Diagnostic {
	switch d.(type) {
	case *ast.Struct, *ast.Union:
	default:
		return nil
	}
	b := in.binder(s)
	defer b.evaluation()()
	var members []Member
	switch t := b.aggregate(d, name).(type) {
	case *Struct:
		if t.Packed {
			return nil
		}
		members = t.Members
	case *Union:
		if t.Packed {
			return nil
		}
		members = t.Members
	default:
		return nil
	}
	for _, m := range members {
		if _, ok := objectBits(m.Type); !ok {
			return nil
		}
	}
	if _, ok := objectBits(b.aggregate(d, name)); ok {
		return nil
	}
	at := d.Pos()
	switch d := d.(type) {
	case *ast.Struct:
		if d.Keyword != (ast.Position{}) {
			at = d.Keyword
		}
	case *ast.Union:
		if d.Keyword != (ast.Position{}) {
			at = d.Keyword
		}
	}
	return []diag.Diagnostic{{Code: diag.CodeInvalidType, Severity: diag.Error, Range: at,
		Message: fmt.Sprintf("the %s is more than the %d bytes svparse allows", aggregateKind(d), math.MaxInt32)}}
}

func aggregateKind(d ast.Decl) string {
	if _, ok := d.(*ast.Union); ok {
		return "union"
	}
	return "struct"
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

// checkEnumBase checks the base type and the member values of e where they rest
// on the parameters of the instance or of a class around it.
func (in *Instance) checkEnumBase(s *Scope, e *ast.Enum) []diag.Diagnostic {
	open := in.m.openEnum(s, e)
	if !open.any() {
		return nil // known where it is written, and checked there
	}
	said := &checker{m: in.m} // what is reported there
	if !open.base {
		said.checkEnumWith(in.m.newBinder(s), e, false, open.values)
	}
	// The base and the member values (LRM 6.19), with the types the instance
	// gives its parameters.
	b := in.binder(s)
	defer b.evaluation()()
	ck := &checker{m: in.m}
	ck.checkEnumWith(b, e, false, nil)
	return slices.DeleteFunc(ck.set.Sorted(), func(d diag.Diagnostic) bool { return !said.set.Add(d) })
}
