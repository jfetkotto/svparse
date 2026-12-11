package sema

import (
	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
)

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
		be, _ := c.m.Bind(s, el)
		if be == nil {
			return
		}
		w, ok := Bits(be.Type())
		if !ok || !IsIntegral(be.Type()) {
			return
		}
		total += w
	}
	if total > tw {
		c.errorf(diag.CodeInvalidExpression, st.Pos(), "the stream is %d bits wide and does not fit the %d-bit target (LRM 11.4.14.3)", total, tw)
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
		v, ds := c.m.Eval(s, sz, nil)
		if len(ds) == 0 && !v.Invalid() && v.Kind == ConstInt {
			if n, ok := v.Int64(); ok && n < 1 {
				c.errorf(diag.CodeInvalidExpression, sz.Pos(), "the slice size of a streaming operator is positive (LRM 11.4.14.1)")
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
				c.errorf(diag.CodeInvalidExpression, sz.Pos(), "the slice size of a streaming operator is constant (LRM 11.4.14.1)")
			}
		}
	}
	for _, el := range st.Elems {
		if _, with := el.(*ast.WithRange); with {
			continue
		}
		if be, _ := c.m.Bind(s, el); be != nil && IsReal(be.Type()) {
			c.errorf(diag.CodeInvalidExpression, el.Pos(), "a real value cannot be streamed (LRM 11.4.14)")
		}
	}
}
