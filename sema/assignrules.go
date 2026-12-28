package sema

import (
	"slices"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
	"github.com/jfetkotto/svparse/v2/internal/ident"
)

// procAssignRules checks the left side of the procedural continuous
// assignments (LRM 10.6): "assign" and "deassign" take singular variables,
// "force" and "release" also nets and constant selects of vector nets, each
// alone or in a concatenation. A struct member and an element of an unpacked
// array are variables in their own right, and pass.
func (c *checker) procAssignRules(s *Scope, n *ast.ProcAssign) {
	if s == nil {
		return
	}
	c.procAssignTarget(s, n.Kind, n.LHS)
}

func (c *checker) procAssignTarget(s *Scope, kind string, lhs ast.Expr) {
	if cc, ok := unparen(lhs).(*ast.Concat); ok {
		for _, e := range cc.Elems {
			c.procAssignTarget(s, kind, e)
		}
		return
	}
	id := rootIdent(lhs)
	if id == nil {
		return
	}
	sym := s.Lookup(id.Name).Symbol
	if sym == nil || sym.Kind != SymVariable && sym.Kind != SymNet && sym.Kind != SymPort || !c.memberChain(s, lhs) {
		return
	}
	variableOnly := kind == "assign" || kind == "deassign"
	clause := "10.6.2"
	if variableOnly {
		clause = "10.6.1"
	}
	net := isNetSymbol(sym)
	if net && variableOnly {
		c.errorf(diag.CodeInvalidLValue, clause, lhs.Pos(), "%q is a net: \"%s\" applies to variables, use force", id.Name, kind)
		return
	}
	if x, ds := c.m.Query(s, lhs); !net && len(ds) == 0 && x != nil && x.Type() != nil && isUnpackedAggregate(x.Type()) {
		c.errorf(diag.CodeInvalidLValue, clause, lhs.Pos(), "\"%s\" takes a singular variable, and this is an unpacked one", kind)
		return
	}
	// Each select down to the name must be of an unpacked array, or for a net
	// be constant.
	for e := unparen(lhs); ; {
		var base ast.Expr
		var bounds []ast.Expr
		switch x := e.(type) {
		case *ast.MemberSelect:
			e = unparen(x.X)
			continue
		case *ast.Index:
			base, bounds = x.X, []ast.Expr{x.Index}
		case *ast.RangeSelect:
			base, bounds = x.X, []ast.Expr{x.Left, x.Right}
		default:
			return
		}
		e = unparen(base)
		b, ds := c.m.Query(s, base)
		if len(ds) > 0 || b == nil || b.Type() == nil || !IsIntegral(b.Type()) {
			continue // an element of an array, or a type that is not known
		}
		switch {
		case !net:
			c.errorf(diag.CodeInvalidLValue, clause, lhs.Pos(), "\"%s\" cannot take a bit-select or part-select of the variable %q", kind, id.Name)
		case userNettype(sym):
			c.errorf(diag.CodeInvalidLValue, clause, lhs.Pos(), "\"%s\" cannot take a select of %q, a net of a user-defined nettype", kind, id.Name)
		case slices.ContainsFunc(bounds, func(e ast.Expr) bool { return !staticSelect(s, e) }):
			c.errorf(diag.CodeInvalidLValue, clause, lhs.Pos(), "a select of a net in \"%s\" must be constant", kind)
		default:
			continue
		}
		return
	}
}

// memberChain reports whether every member access in lhs is into a struct or
// union. Anything else is a name reached through an interface, an instance or
// an object, whose kind the name it starts from does not tell.
func (c *checker) memberChain(s *Scope, lhs ast.Expr) bool {
	for e := unparen(lhs); ; {
		switch x := e.(type) {
		case *ast.Index:
			e = unparen(x.X)
		case *ast.RangeSelect:
			e = unparen(x.X)
		case *ast.MemberSelect:
			b, ds := c.m.Query(s, x.X)
			if len(ds) > 0 || b == nil || b.Type() == nil {
				return false
			}
			switch Resolve(b.Type()).(type) {
			case *Struct, *Union:
			default:
				return false
			}
			e = unparen(x.X)
		default:
			return true
		}
	}
}

// userNettype reports whether sym is a net of a user-defined nettype (LRM
// 6.6.7).
func userNettype(sym *Symbol) bool {
	switch d := sym.Decl.(type) {
	case *ast.Variable:
		return namesNettype(sym.Scope, &d.Type)
	case *ast.Port:
		return sym.Port != nil && namesNettype(sym.Scope, &sym.Port.Type)
	}
	return false
}

// assignOpRules checks the operator of an assignment against its target: the
// bitwise, shift and modulus compound assignments have no real form (LRM 10.4,
// 11.3.1).
func (c *checker) assignOpRules(s *Scope, n *ast.Assign) {
	if s == nil {
		return
	}
	if _, ok := unparen(n.RHS).(*ast.Concat); ok {
		c.whereWritten(func(c *checker) { c.concatAssign(s, n) })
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
		c.errorf(diag.CodeInvalidExpression, "11.3.1", n.Pos(), "%q does not apply to a real target", n.Op)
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
		c.errorf(diag.CodeInvalidLValue, "10.3.2", ix.Pos(), "a continuous assignment to variable %q needs a constant index", base.Name)
	}
}

// aliasRules checks "alias a = b = c;": at least two nets, each a net, of the
// same width and not the same one twice (LRM 10.11).
func (c *nameChecker) aliasRules(s *Scope, n *ast.Alias) {
	if c.suppress > 0 || s == nil {
		return
	}
	add := func(clause string, at ast.Position, msg string) {
		c.set.Add(diag.Diagnostic{Code: diag.CodeInvalidExpression, Clause: clause, Severity: diag.Error, Range: at, Message: msg})
	}
	if len(n.Nets) < 2 {
		add("10.11", n.Pos(), "an alias names at least two nets")
	}
	c.whereWritten(func(c *nameChecker) { c.aliasWidths(s, n) })
	seen := map[*Symbol]bool{}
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
				add("10.11", e.Pos(), "alias takes nets, but "+id.Name+" is a variable")
			}
			continue
		}
		if seen[sym] {
			add("10.11", e.Pos(), id.Name+" is aliased with itself")
		}
		seen[sym] = true
	}
}

// aliasWidths checks that the nets of an alias have one width (LRM 10.11).
func (c *nameChecker) aliasWidths(s *Scope, n *ast.Alias) {
	width := -1
	for _, e := range n.Nets {
		id, ok := unparen(e).(*ast.Ident)
		if !ok {
			continue
		}
		sym := s.Lookup(id.Name).Symbol
		if sym == nil || sym.Kind != SymNet && !(sym.Kind == SymPort && sym.Decl != nil) {
			continue
		}
		if t, ds := c.ask().TypeOf(sym); t != nil && len(ds) == 0 {
			if w, ok := Bits(t); ok {
				if width >= 0 && w != width {
					c.set.Add(diag.Diagnostic{Code: diag.CodeInvalidExpression, Clause: "10.11", Severity: diag.Error, Range: e.Pos(), Message: "the nets of an alias have the same width"})
				}
				width = w
			}
		}
	}
}

// concatAssign checks the concatenation that a gives an unpacked array.
func (c *checker) concatAssign(s *Scope, a *ast.Assign) {
	if cc, ok := unparen(a.RHS).(*ast.Concat); ok && a.Op == "=" {
		c.unpackedConcatCount(s, a.LHS, cc)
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
	x, ds := c.ask().Query(s, lhs)
	if len(ds) > 0 || x == nil || x.Type() == nil {
		return
	}
	if ua, ok := Resolve(x.Type()).(*UnpackedArray); ok {
		if _, nested := Resolve(ua.Elem).(*Integral); nested && !ua.Range.open() && ua.Range.Size() != len(cc.Elems) {
			c.errorf(diag.CodeInvalidExpression, "10.10", cc.Pos(), "the concatenation has %d item(s) for an array of %d", len(cc.Elems), ua.Range.Size())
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
			c.errorf(diag.CodeInvalidExpression, "10.9.1", p.Pos(), "an assignment pattern needs a type from its context")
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
		c.errorf(diag.CodeClassRule, "25.9", n.Pos(), "a virtual interface holds an interface instance, it is not made with new")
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
	if def, ok := c.m.comp.Lookup(sym.Target); ok && def.Kind == DefInterface && !ident.Same(def.Name, vi.Interface) {
		c.errorf(diag.CodeIncompatibleTypes, "25.9", rhs.Pos(), "interface %s cannot be assigned to a virtual %s", def.Name, vi.Interface)
	}
}
