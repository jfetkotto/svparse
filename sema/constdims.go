package sema

import (
	"fmt"
	"strings"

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
			c.integerBound(list[i].LeftExpr)
			c.integerBound(list[i].RightExpr)
			c.constantNames(s, list[i].LeftExpr)
			c.constantNames(s, list[i].RightExpr)
		}
	}
}

// inspectRead is ast.Inspect of the parts of e whose value e has: not the
// operand of type(), which is not evaluated (LRM 6.23), the key of an
// assignment pattern, which names a member (LRM 10.9.2), or the package or
// class before a "::", though a variable may have its name.
func inspectRead(e ast.Expr, f func(ast.Node) bool) {
	if e == nil {
		return
	}
	ast.Inspect(e, func(x ast.Node) bool {
		switch x := x.(type) {
		case *ast.TypeRef:
			return false
		case *ast.PatternItem:
			inspectRead(x.Value, f)
			return false
		case *ast.ScopedName:
			if _, ok := x.Scope.(*ast.Ident); ok {
				return false
			}
		}
		return f(x)
	})
}

func (c *nameChecker) constantNames(s *Scope, e ast.Expr) {
	if s == nil {
		return
	}
	inspectRead(e, func(x ast.Node) bool {
		switch x := x.(type) {
		case *ast.Ident:
			if sym := s.valueAt(x.Name, x.Pos(), x); sym != nil && neverConstant(sym) && !c.m.mayInherit(s, x.Name, x.Pos(), sym) {
				c.notConstant("11.2.1", x, "%q is not a constant", x.Name)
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

// partSelectBounds reports a part-select whose bounds can never be constant:
// both bounds of "v[msb:lsb]" and the width of "v[base +: width]" are constant
// expressions (LRM 11.5.1), so neither may read a variable or a name in another
// module instance (LRM 11.2.1). The base of an indexed part-select may vary,
// and so may both bounds of a queue's slice (LRM 7.10.1).
func (c *nameChecker) partSelectBounds(s *Scope, e ast.Expr) {
	ast.Inspect(e, func(x ast.Node) bool {
		if r, ok := x.(*ast.RangeSelect); ok {
			if (c.readsVariable(s, r.Left) || c.readsVariable(s, r.Right)) && c.isQueue(s, r.X) {
				return true
			}
			if r.Kind != ast.RangePlus && r.Kind != ast.RangeMinus {
				c.constantNames(s, r.Left)
			}
			c.constantNames(s, r.Right)
		}
		return true
	})
}

// readsVariable reports whether e names something that can never be
// constant. It is how partSelectBounds decides, cheaply, whether a bound would
// be reported, before working out what the select is of.
func (c *nameChecker) readsVariable(s *Scope, e ast.Expr) bool {
	found := false
	inspectRead(e, func(x ast.Node) bool {
		if id, ok := x.(*ast.Ident); ok {
			if sym := s.valueAt(id.Name, id.Pos(), id); sym != nil && neverConstant(sym) && !c.m.mayInherit(s, id.Name, id.Pos(), sym) {
				found = true
			}
		}
		return !found
	})
	return found
}

// isQueue reports whether e is a queue.
func (c *nameChecker) isQueue(s *Scope, e ast.Expr) bool {
	be, _ := c.m.Query(s, e)
	_, ok := Resolve(be.Type()).(*Queue)
	return ok
}

// neverConstant reports whether a name can never be part of a constant
// expression (LRM 11.2.1): a variable, a net, a port, a loop variable or an
// argument of a function or task. A sequence's or property's formal stands for
// what the caller passes, which may be constant.
func neverConstant(sym *Symbol) bool {
	switch sym.Kind {
	case SymVariable, SymNet, SymPort, SymLoopVar:
		return true
	case SymArg:
		return sym.Scope != nil && sym.Scope.Kind == ScopeSubroutine
	}
	return false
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
	sym := s.valueAt(id.Name, id.Pos(), id)
	switch {
	case sym != nil && c.m.mayInherit(s, id.Name, id.Pos(), sym):
	case sym == nil:
		if def, ok := c.m.comp.Lookup(id.Name); ok && def.Kind == DefModule {
			c.notConstant("6.20.2", e, "a hierarchical name is not a constant")
		}
	case sym.Kind == SymVariable || sym.Kind == SymNet:
		c.notConstant("11.2.1", id, "%q is not a constant", id.Name)
	case sym.Kind == SymInstance:
		if def, ok := c.m.comp.Lookup(sym.Target); ok && def.Kind == DefModule {
			c.notConstant("6.20.2", e, "a hierarchical name is not a constant")
		}
	}
}

func (c *nameChecker) notConstant(clause string, at ast.Expr, format string, args ...any) {
	if c.suppress == 0 {
		c.set.Add(diag.Diagnostic{Code: diag.CodeNotConstant, Clause: clause, Severity: diag.Error, Range: at.Pos(), Message: fmt.Sprintf(format, args...)})
	}
}

// integerBound reports a bound written as a value no dimension can have: one
// that is not integral, or has unknown bits (LRM 7.4.1, 7.4.2).
func (c *nameChecker) integerBound(e ast.Expr) {
	lit := literalOf(e)
	if lit == nil {
		return
	}
	switch lit.Kind {
	case ast.LitReal, ast.LitTime, ast.LitNull:
		c.badBound("7.4.2", lit, "%s is not an integer", lit.Text)
	case ast.LitInt, ast.LitUnbasedUnsized:
		if _, digits, based := strings.Cut(lit.Text, "'"); based && strings.ContainsAny(strings.TrimLeft(digits, "sSbBoOdDhH"), "xXzZ?") {
			c.badBound("7.4.2", lit, "%s has unknown bits", lit.Text)
		}
	}
}

// sizeBound reports "[0]" or "[-1]" where the number of elements is given.
func (c *nameChecker) sizeBound(s *Scope, dims []ast.Dim) {
	for i := range dims {
		d := &dims[i]
		if d.Incomplete {
			continue // a syntax error; "[0:]" is no size
		}
		if lit, ok := d.LeftExpr.(*ast.Literal); ok && lit.Kind == ast.LitUnbounded && d.RightExpr != nil {
			// "[$:-1]": the bound of a queue is not negative (LRM 7.10.5).
			if l := literalOf(d.RightExpr); l != nil {
				if u, ok := d.RightExpr.(*ast.Unary); ok && u.Op == "-" && strings.Trim(l.Text, "0_") != "" {
					c.badBound("7.10", d.RightExpr, "the bound of a queue cannot be negative")
				}
			}
			continue
		}
		if d.RightExpr != nil || d.LeftExpr == nil {
			continue
		}
		size := d.LeftExpr
		if toe, ok := size.(*ast.TypeOrExpr); ok {
			if s != nil && s.ClassifyName(toe) == NameType {
				continue // an associative array's index type
			}
			size = toe.X
		}
		if c.in != nil && !c.in.undecided() || c.localConstant(s, size) {
			if v, _ := c.ask().Eval(s, size); v.Kind == ConstInt {
				if n, ok := v.Int64(); ok && n <= 0 {
					c.badBound("7.4.2", d.LeftExpr, "the size of an array must be positive")
				}
			}
			continue
		}
		e, negative := d.LeftExpr, false
		if u, ok := e.(*ast.Unary); ok && u.Op == "-" {
			e, negative = u.X, true
		}
		if lit, ok := e.(*ast.Literal); ok && lit.Kind == ast.LitInt && !strings.Contains(lit.Text, "'") {
			if zero := strings.Trim(lit.Text, "0_") == ""; zero || negative {
				c.badBound("7.4.2", d.LeftExpr, "the size of an array must be positive")
			}
		}
	}
}

// literalOf is the literal e is, in parentheses or signed or not, or nil.
func literalOf(e ast.Expr) *ast.Literal {
	for {
		switch x := e.(type) {
		case *ast.Paren:
			e = x.X
		case *ast.Unary:
			if x.Op != "-" && x.Op != "+" {
				return nil
			}
			e = x.X
		case *ast.Literal:
			return x
		default:
			return nil
		}
	}
}

func (c *nameChecker) badBound(clause string, at ast.Expr, format string, args ...any) {
	if c.suppress == 0 {
		c.set.Add(diag.Diagnostic{Code: diag.CodeInvalidType, Clause: clause, Severity: diag.Error, Range: at.Pos(), Message: fmt.Sprintf(format, args...)})
	}
}

// localConstant reports whether e is built only from literals and local
// parameters, whose values no instance can override, so that it can be
// evaluated where it is written.
func (c *nameChecker) localConstant(s *Scope, e ast.Expr) bool {
	if s == nil {
		return false
	}
	named := false
	ok := true
	ast.Inspect(e, func(n ast.Node) bool {
		if n == nil {
			return false
		}
		switch x := n.(type) {
		case *ast.Ident:
			sym := s.Lookup(x.Name).Symbol
			p, isParam := (*ast.Parameter)(nil), false
			if sym != nil {
				p, isParam = sym.Decl.(*ast.Parameter)
			}
			if !isParam || !p.IsLocal || sym.Kind != SymParameter {
				ok = false
			}
			named = true
		case *ast.Literal, *ast.Unary, *ast.Binary, *ast.Paren, *ast.TypeOrExpr:
		default:
			ok = false
		}
		return ok
	})
	return ok && named
}
