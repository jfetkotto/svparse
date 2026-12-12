package sema

import (
	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
)

// procAssignRules checks the procedural continuous assignments: "assign" and
// "deassign" apply to variables, "force" and "release" to nets and variables
// (LRM 10.6).
func (c *checker) procAssignRules(s *Scope, n *ast.ProcAssign) {
	if s == nil || n.Kind != "assign" && n.Kind != "deassign" {
		return
	}
	if id, ok := unparen(n.LHS).(*ast.Ident); ok {
		if sym := s.Lookup(id.Name).Symbol; sym != nil && sym.Kind == SymNet {
			c.errorf(diag.CodeInvalidLValue, n.LHS.Pos(), "%q is a net: \"%s\" applies to variables, use force (LRM 10.6.1)", id.Name, n.Kind)
		}
	}
}

// assignOpRules checks the operator of an assignment against its target: the
// bitwise, shift and modulus compound assignments have no real form (LRM 10.4,
// 11.3.1).
func (c *checker) assignOpRules(s *Scope, n *ast.Assign) {
	if s == nil {
		return
	}
	if cc, ok := unparen(n.RHS).(*ast.Concat); ok && n.Op == "=" {
		c.unpackedConcatCount(s, n.LHS, cc)
	}
	switch n.Op {
	case "&=", "|=", "^=", "<<=", ">>=", "<<<=", ">>>=", "%=":
	default:
		return
	}
	x, ds := c.m.Query(s, n.LHS)
	if len(ds) > 0 || x == nil || x.Type() == nil {
		return
	}
	if _, isReal := Resolve(x.Type()).(*Real); isReal {
		c.errorf(diag.CodeInvalidExpression, n.Pos(), "%q does not apply to a real target (LRM 11.3.1)", n.Op)
	}
}

// continuousIndexRule reports a continuous assignment to a bit or element of a
// variable chosen by a nonconstant index (LRM 10.3.2).
func (c *checker) continuousIndexRule(s *Scope, lhs ast.Expr) {
	ix, ok := unparen(lhs).(*ast.Index)
	if !ok || s == nil {
		return
	}
	base, ok := unparen(ix.X).(*ast.Ident)
	if !ok {
		return
	}
	if sym := s.Lookup(base.Name).Symbol; sym == nil || sym.Kind != SymVariable {
		return
	}
	dynamic := false
	ast.Inspect(ix.Index, func(x ast.Node) bool {
		if id, ok := x.(*ast.Ident); ok {
			if sym := s.Lookup(id.Name).Symbol; sym != nil && (sym.Kind == SymVariable || sym.Kind == SymNet) {
				dynamic = true
			}
		}
		return !dynamic
	})
	if dynamic {
		c.errorf(diag.CodeInvalidLValue, ix.Pos(), "a continuous assignment to variable %q needs a constant index (LRM 10.3.2)", base.Name)
	}
}

// aliasRules checks "alias a = b = c;": at least two nets, each a net, of the
// same width and not the same one twice (LRM 10.12).
func (c *nameChecker) aliasRules(s *Scope, n *ast.Alias) {
	if c.suppress > 0 || s == nil {
		return
	}
	add := func(at ast.Position, msg string) {
		c.set.Add(diag.Diagnostic{Code: diag.CodeInvalidExpression, Severity: diag.Error, Range: at, Message: msg})
	}
	if len(n.Nets) < 2 {
		add(n.Pos(), "an alias names at least two nets (LRM 10.12)")
	}
	seen := map[*Symbol]bool{}
	width := -1
	for _, e := range n.Nets {
		c.bind(s, e)
		id, ok := unparen(e).(*ast.Ident)
		if !ok {
			continue
		}
		sym := s.Lookup(id.Name).Symbol
		if sym == nil {
			continue
		}
		if sym.Kind != SymNet && !(sym.Kind == SymPort && sym.Decl != nil) {
			if sym.Kind == SymVariable {
				add(e.Pos(), "alias takes nets, but "+id.Name+" is a variable (LRM 10.12)")
			}
			continue
		}
		if seen[sym] {
			add(e.Pos(), id.Name+" is aliased with itself (LRM 10.12)")
		}
		seen[sym] = true
		if t, ds := c.m.TypeOf(sym); t != nil && len(ds) == 0 {
			if w, ok := Bits(t); ok {
				if width >= 0 && w != width {
					add(e.Pos(), "the nets of an alias have the same width (LRM 10.12)")
				}
				width = w
			}
		}
	}
}

// unpackedConcatCount checks that an unpacked array concatenation of literals
// has one item for each element of a fixed-size target (LRM 10.10).
func (c *checker) unpackedConcatCount(s *Scope, lhs ast.Expr, cc *ast.Concat) {
	for _, e := range cc.Elems {
		if _, ok := unparen(e).(*ast.Literal); !ok {
			return
		}
	}
	x, ds := c.m.Query(s, lhs)
	if len(ds) > 0 || x == nil || x.Type() == nil {
		return
	}
	if ua, ok := Resolve(x.Type()).(*UnpackedArray); ok {
		if _, nested := Resolve(ua.Elem).(*Integral); nested && ua.Range.Size() != len(cc.Elems) {
			c.errorf(diag.CodeInvalidExpression, cc.Pos(), "the concatenation has %d item(s) for an array of %d (LRM 10.10)", len(cc.Elems), ua.Range.Size())
		}
	}
}

// untypedPatternArg reports an assignment pattern without a type given where
// no context supplies one, such as an argument of a system task (LRM 10.9.1).
func (c *checker) untypedPatternArg(call *ast.Call) {
	id, ok := call.Func.(*ast.Ident)
	if !ok || len(id.Name) == 0 || id.Name[0] != '$' {
		return
	}
	switch id.Name {
	case "$display", "$write", "$strobe", "$monitor", "$displayb", "$displayh", "$displayo", "$writeb", "$writeh", "$writeo":
	default:
		return
	}
	for _, a := range call.Args {
		if p, ok := unparen(a).(*ast.AssignPattern); ok && p.Type == nil {
			c.errorf(diag.CodeInvalidExpression, p.Pos(), "an assignment pattern needs a type from its context (LRM 10.9.1)")
		}
	}
}

// virtualInterfaceAssign checks what is put in a virtual interface: an
// instance or virtual interface of the same interface, or null, and never
// "new" (LRM 25.9).
func (c *checker) virtualInterfaceAssign(s *Scope, lhs Type, rhs ast.Expr) {
	vi, ok := Resolve(lhs).(*VirtualInterface)
	if !ok || vi.Interface == "" {
		return
	}
	if n, isNew := unparen(rhs).(*ast.New); isNew {
		c.errorf(diag.CodeClassRule, n.Pos(), "a virtual interface holds an interface instance, it is not made with new (LRM 25.9)")
		return
	}
	id, ok := unparen(rhs).(*ast.Ident)
	if !ok {
		return
	}
	sym := s.Lookup(id.Name).Symbol
	if sym == nil || sym.Kind != SymInstance {
		return
	}
	if def, ok := c.m.comp.Lookup(sym.Target); ok && def.Kind == DefInterface && def.Name != vi.Interface {
		c.errorf(diag.CodeIncompatibleTypes, rhs.Pos(), "interface %s cannot be assigned to a virtual %s (LRM 25.9)", def.Name, vi.Interface)
	}
}
