package sema

import (
	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
)

// streamAssign checks the streaming concatenation that a gives its target.
func (c *checker) streamAssign(s *Scope, a *ast.Assign) {
	st, ok := a.RHS.(*ast.Streaming)
	if !ok || a.Op != "=" || s == nil {
		return
	}
	if lhs, _ := c.ask().Bind(s, a.LHS); lhs != nil {
		c.checkStream(s, lhs.Type(), st)
	}
}

// streamValue is streamAssign for the initializer of v.
func (c *checker) streamValue(s *Scope, v *ast.Variable) {
	st, ok := v.InitialExpr.(*ast.Streaming)
	if !ok || len(v.UnpackedDims) != 0 {
		return
	}
	if t, _ := c.ask().ResolveType(s, &v.Type); t != nil {
		c.checkStream(s, t, st)
	}
}

// checkStream reports a streaming concatenation wider than the integral
// variable it is packed into (LRM 11.4.14.3). An element whose width is not
// known, or one with an array range, makes the width unknown and the check is
// skipped.
func (c *checker) checkStream(s *Scope, target Type, st *ast.Streaming) {
	if s != nil {
		c.streamOperands(s, st)
	}
	if s == nil || !IsIntegral(target) {
		return
	}
	tw, ok := Bits(target)
	if !ok {
		return
	}
	total := 0
	for _, el := range st.Elems {
		if _, with := el.(*ast.WithRange); with {
			return
		}
		be, _ := c.ask().Bind(s, el)
		if be == nil {
			return
		}
		w, ok := Bits(be.Type())
		if !ok && openSize(be.Type()) {
			w, ok = 1, true // at least
		}
		if !ok || !IsIntegral(be.Type()) {
			return
		}
		total += w
	}
	if total > tw {
		c.errorf(diag.CodeInvalidExpression, "11.4.14.3", st.Pos(), "the stream is %d bits wide and does not fit the %d-bit target", total, tw)
	}
}

// streamOperands checks what a streaming operator is given: a positive
// constant slice size, and operands that are not real (LRM 11.4.14).
func (c *checker) streamOperands(s *Scope, st *ast.Streaming) {
	size := st.SliceSize
	if toe, ok := size.(*ast.TypeOrExpr); ok {
		if s.ClassifyName(toe) == NameType {
			size = nil
		} else {
			size = toe.X
		}
	}
	switch sz := size.(type) {
	case nil, *ast.TypeExpr:
	default:
		v, ds := c.ask().Eval(s, sz)
		if len(ds) == 0 && !v.Invalid() && v.Kind == ConstInt {
			if n, ok := v.Int64(); ok && n < 1 {
				c.errorf(diag.CodeInvalidExpression, "11.4.14.1", sz.Pos(), "the slice size of a streaming operator is positive")
			}
		} else {
			nonConst := false
			ast.Inspect(sz, func(x ast.Node) bool {
				if id, ok := x.(*ast.Ident); ok {
					if sym := s.Lookup(id.Name).Symbol; sym != nil && (sym.Kind == SymVariable || sym.Kind == SymNet) {
						nonConst = true
					}
				}
				return !nonConst
			})
			if nonConst {
				c.errorf(diag.CodeInvalidExpression, "11.4.14.1", sz.Pos(), "the slice size of a streaming operator is constant")
			}
		}
	}
	for _, el := range st.Elems {
		if _, with := el.(*ast.WithRange); with {
			continue
		}
		if be, _ := c.ask().Bind(s, el); be != nil && IsReal(be.Type()) {
			c.errorf(diag.CodeInvalidExpression, "11.4.14", el.Pos(), "a real value cannot be streamed")
		}
	}
}
