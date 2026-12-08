package sema

import (
	"fmt"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
)

// A dimension is a constant expression (LRM 6.9, 7.4, 11.2.1). A type is
// resolved only when something uses it, so a declaration nothing reads would
// never be found out by evaluating it. What a range names is the same in every
// instance, so it is checked here, once, from the names alone: only what can
// never be a constant is reported.

// typeQueries are the system functions that ask about the type of their
// argument, which may then be a variable (LRM 20.6, 20.7).
var typeQueries = map[string]bool{
	"$bits": true, "$size": true, "$left": true, "$right": true, "$low": true,
	"$high": true, "$increment": true, "$dimensions": true,
	"$unpacked_dimensions": true, "$typename": true, "$isunbounded": true,
}

func (c *nameChecker) constantDims(s *Scope, dims ...[]ast.Dim) {
	for _, list := range dims {
		for i := range list {
			c.constantNames(s, list[i].LeftExpr)
			c.constantNames(s, list[i].RightExpr)
		}
	}
}

func (c *nameChecker) constantNames(s *Scope, e ast.Expr) {
	if s == nil || e == nil {
		return
	}
	ast.Inspect(e, func(x ast.Node) bool {
		switch x := x.(type) {
		case *ast.Ident:
			if sym := s.Lookup(x.Name).Symbol; sym != nil && (sym.Kind == SymVariable || sym.Kind == SymNet) {
				c.notConstant(x, "%q is not a constant", x.Name)
			}
		case *ast.Call:
			if id, ok := x.Func.(*ast.Ident); ok && typeQueries[id.Name] || x.With != nil {
				return false
			}
			// A function's name is not a value, and a method's result may be
			// constant: only the arguments are looked at.
			for _, a := range x.Args {
				c.constantNames(s, a)
			}
			return false
		case *ast.MemberSelect:
			c.constantMember(s, x)
			return false
		}
		return true
	})
}

// constantMember reports "v.f" of a variable and a name that leads into a
// module instance or up to a module (LRM 6.20.2). One through an interface
// instance or port is left alone: simulators take those.
func (c *nameChecker) constantMember(s *Scope, e *ast.MemberSelect) {
	root := e.X
	for {
		if m, ok := root.(*ast.MemberSelect); ok {
			root = m.X
		} else if ix, ok := root.(*ast.Index); ok {
			root = ix.X
		} else {
			break
		}
	}
	id, ok := root.(*ast.Ident)
	if !ok {
		return
	}
	sym := s.Lookup(id.Name).Symbol
	switch {
	case sym == nil:
		if def, ok := c.m.comp.Lookup(id.Name); ok && def.Kind == DefModule {
			c.notConstant(e, "a hierarchical name is not a constant (LRM 6.20.2)")
		}
	case sym.Kind == SymVariable || sym.Kind == SymNet:
		c.notConstant(id, "%q is not a constant", id.Name)
	case sym.Kind == SymInstance:
		if def, ok := c.m.comp.Lookup(sym.Target); ok && def.Kind == DefModule {
			c.notConstant(e, "a hierarchical name is not a constant (LRM 6.20.2)")
		}
	}
}

func (c *nameChecker) notConstant(at ast.Expr, format string, args ...any) {
	if c.suppress == 0 {
		c.set.Add(diag.Diagnostic{Code: diag.CodeNotConstant, Severity: diag.Error, Range: at.Pos(), Message: fmt.Sprintf(format, args...)})
	}
}
