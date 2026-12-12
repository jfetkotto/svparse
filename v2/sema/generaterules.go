package sema

import (
	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
)

// generateForRules checks a loop generate: the step changes the loop's own
// genvar, and no loop nested in it reuses that genvar (LRM 27.4).
func (c *checker) generateForRules(n *ast.GenerateFor) {
	if n.Var == "" {
		return
	}
	var target ast.Expr
	switch st := n.Step.(type) {
	case *ast.Assign:
		target = st.LHS
	case *ast.ExprStmt:
		switch x := st.X.(type) {
		case *ast.IncDec:
			target = x.X
		case *ast.AssignExpr:
			target = x.LHS
		}
	}
	if id, ok := unparen(target).(*ast.Ident); ok && id.Name != n.Var {
		c.errorf(diag.CodeInvalidStatement, id.Pos(), "the step of this loop changes %q, but its genvar is %q (LRM 27.4)", id.Name, n.Var)
	}
	ast.Inspect(n.Body, func(x ast.Node) bool {
		if in, ok := x.(*ast.GenerateFor); ok && in != n && in.Var == n.Var {
			c.errorf(diag.CodeInvalidStatement, in.Pos(), "genvar %q is already the variable of an enclosing loop (LRM 27.4)", n.Var)
		}
		return true
	})
}

// genvarUse reports a genvar named outside the loop that gives it a value
// (LRM 27.4).
func (c *checker) genvarUse(s *Scope, e ast.Expr) {
	if s == nil || e == nil {
		return
	}
	ast.Inspect(e, func(x ast.Node) bool {
		id, ok := x.(*ast.Ident)
		if !ok {
			return true
		}
		sym := s.Lookup(id.Name).Symbol
		if sym == nil || sym.Kind != SymGenvar {
			return true
		}
		for _, v := range c.genLoops {
			if v == id.Name {
				return true
			}
		}
		c.errorf(diag.CodeInvalidExpression, id.Pos(), "genvar %q is used outside a generate loop (LRM 27.4)", id.Name)
		return true
	})
}
