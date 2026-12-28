package sema

import (
	"fmt"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
)

// typedefLater reports a type name used in the scope that declares it, above
// its typedef and with no forward declaration before the use (LRM 6.18). A use
// in a subroutine or class, whose items are resolved later, is not reported.
func (c *nameChecker) typedefLater(s *Scope, sym *Symbol, t *ast.Type) bool {
	td, ok := sym.Decl.(*ast.Typedef)
	if !ok || sym.Kind != SymTypedef || sym.Scope != s || t.Position.Expansion != nil {
		return false
	}
	if s.Kind != ScopeModule && s.Kind != ScopePackage {
		return false
	}
	if c.declared == nil || c.declared[td] {
		return false
	}
	// The walk meets a scope's items in order, so a typedef it has not reached
	// is declared below the use; a forward declaration it has reached lets the
	// use stand.
	for _, f := range c.typedefsNamed(s, td.Name) {
		if f != td && (f.ForwardKind != "" || f.Underlying == nil) && c.declared[f] {
			return false
		}
	}
	return true
}

// typedefsNamed lists, in the order written, the typedefs (forward ones
// included) that the items of s declare under name. The lists are made once
// per scope: each use and each typedef looked through the whole scope, which
// cost the square of its size in a package of many typedefs.
func (c *nameChecker) typedefsNamed(s *Scope, name string) []*ast.Typedef {
	return c.typedefIndex(s)[canonName(name)]
}

// typedefIndex is the typedefs the items of s declare, by name.
func (c *nameChecker) typedefIndex(s *Scope) map[string][]*ast.Typedef {
	byName, ok := c.typedefs[s]
	if !ok {
		byName = map[string][]*ast.Typedef{}
		for _, d := range scopeBody(s) {
			if f, ok := d.(*ast.Typedef); ok {
				byName[canonName(f.Name)] = append(byName[canonName(f.Name)], f)
			}
		}
		if c.typedefs == nil {
			c.typedefs = map[*Scope]map[string][]*ast.Typedef{}
		}
		c.typedefs[s] = byName
	}
	return byName
}

func scopeBody(s *Scope) []ast.Decl {
	switch n := s.Node.(type) {
	case *ast.Container:
		return n.Body
	case *ast.Package:
		return n.Body
	}
	return nil
}

// forwardKind checks that a typedef completes the forward declaration of its
// name with the kind of type the forward declaration promised (LRM 6.18).
func (c *nameChecker) forwardKind(s *Scope, t *ast.Typedef) {
	if c.suppress > 0 || t.ForwardKind != "" || t.Underlying == nil {
		return
	}
	var kind string
	switch t.Underlying.(type) {
	case *ast.Enum:
		kind = "enum"
	case *ast.Struct:
		kind = "struct"
	case *ast.Union:
		kind = "union"
	case *ast.Class:
		kind = "class"
	default:
		return
	}
	for _, f := range c.typedefsNamed(s, t.Name) {
		if f == t || f.ForwardKind == "" {
			continue
		}
		if f.ForwardKind != kind {
			c.set.Add(diag.Diagnostic{Code: diag.CodeInvalidType, Clause: "6.18", Severity: diag.Error, Range: t.Pos(),
				Message: "typedef " + t.Name + " is declared forward as " + f.ForwardKind + " but defined as " + kind + ""})
		}
	}
}

// automaticMember reports whether sym, reached by a hierarchical name that
// starts at the subroutine first, is a variable of an automatic subroutine
// that was not declared static (LRM 6.21).
func (b *binder) automaticMember(first, sym *Symbol) bool {
	if first == nil || first.Kind != SymTask && first.Kind != SymFunction {
		return false
	}
	lifetime := ""
	switch n := first.Decl.(type) {
	case *ast.Task:
		lifetime = n.Lifetime
	case *ast.Function:
		lifetime = n.Lifetime
	}
	if lifetime != "automatic" {
		return false
	}
	v, ok := sym.Decl.(*ast.Variable)
	return ok && !v.IsStatic
}

// bindRules checks that an instance a bind adds takes a name its target does
// not already use (LRM 23.11).
func (c *nameChecker) bindRules(s *Scope, n *ast.Bind) {
	if c.suppress > 0 || n.Inst == nil || n.Target == "" {
		return
	}
	def, ok := c.m.BindTarget(s, n)
	if !ok {
		return
	}
	ts, ok := c.m.DefinitionScope(def)
	if !ok {
		return
	}
	for i := range n.Inst.Instances {
		name := n.Inst.Instances[i].Name
		if name == "" {
			continue
		}
		if _, taken := ts.Own(name); taken {
			c.set.Add(diag.Diagnostic{Code: diag.CodeDuplicateDeclaration, Clause: "23.11", Severity: diag.Error, Range: n.Inst.Instances[i].Pos(),
				Message: "the bound instance " + name + " clashes with a name in " + n.Target + ""})
		}
	}
}

// paramTypedefLater reports a typedef that the default of the parameter p
// names above the typedef's declaration, "localparam type T = c_t;" before
// "typedef int c_t;": the declaration of a user-defined type precedes any
// reference to it (LRM 6.18). A forward typedef reached first lets it stand.
func (c *nameChecker) paramTypedefLater(s *Scope, p *ast.Parameter) {
	if s == nil || c.suppress > 0 || p.DefaultExpr == nil || c.declared == nil {
		return
	}
	// Only a module or package is looked in (see typedefLater), and one that
	// declares no typedef has none to name early: most parameters are let be
	// without a walk of their value.
	if s.Kind != ScopeModule && s.Kind != ScopePackage || len(c.typedefIndex(s)) == 0 {
		return
	}
	var visit func(n ast.Node) bool
	visit = func(n ast.Node) bool {
		var t ast.Type
		switch x := n.(type) {
		case *ast.AssignPattern:
			// A key that is a bare name is a member of a structure pattern
			// (structure_pattern_key in A.6.7.1, LRM 10.9.2), and may name a
			// type or a constant only in an array pattern (array_pattern_key).
			// It is looked at only where the pattern is known to build an
			// array: typed so, or the parameter's own value declared so.
			array := false
			if x.Type != nil {
				ast.Inspect(x.Type, visit)
				t, _ := c.m.ResolveTypeExpr(s, x.Type)
				array = indexedByKey(t)
			} else if n == p.DefaultExpr {
				t, _ := c.m.ResolveType(s, &p.Type)
				array = len(p.UnpackedDims) > 0 || indexedByKey(t)
			}
			for _, it := range x.Items {
				if pi, ok := it.(*ast.PatternItem); ok {
					if pi.Key != nil && (array || !keyIsName(pi.Key)) {
						ast.Inspect(pi.Key, visit)
					}
					if pi.Value != nil {
						ast.Inspect(pi.Value, visit)
					}
					continue
				}
				if it != nil {
					ast.Inspect(it, visit)
				}
			}
			return false
		case *ast.Type:
			if x.PackageQualifier != "" || x.Inline != nil || !namesUserType(x) {
				return true
			}
			t = ast.Type{Position: x.Position, Name: x.Name}
		case *ast.Ident:
			t = ast.Type{Position: x.Pos(), Name: x.Name}
		default:
			return true
		}
		if sym := c.typeRef(s, t.Name, t.Position).Symbol; sym != nil && sym.Kind == SymTypedef && c.typedefLater(s, sym, &t) {
			c.set.Add(diag.Diagnostic{Code: diag.CodeUndeclared, Clause: "6.18", Severity: diag.Error, Range: t.Position,
				Message: fmt.Sprintf("type %q is used before its declaration", t.Name)})
		}
		return true
	}
	ast.Inspect(p.DefaultExpr, visit)
}

// indexedByKey reports whether t is an unpacked or packed array, whose
// assignment pattern keys are indexes or types (array_pattern_key, A.6.7.1).
func indexedByKey(t Type) bool {
	switch Resolve(t).(type) {
	case *UnpackedArray, *DynamicArray, *Queue, *AssocArray, *PackedArray:
		return true
	}
	return false
}

// keyIsName reports whether an assignment pattern key is a bare name.
func keyIsName(k ast.Expr) bool {
	switch x := k.(type) {
	case *ast.Ident:
		return true
	case *ast.TypeOrExpr:
		return keyIsName(x.X)
	}
	return false
}
