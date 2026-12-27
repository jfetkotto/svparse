package sema

import (
	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
)

// checkPatternInit reports an assignment pattern that cannot initialise the
// variable it is given to: too many or too few values for an array or
// structure, a named key that is not a member, or an item, "default:" one
// included, its element cannot take without a cast (LRM 10.9, 6.19.3). Only
// patterns are checked here: other initialisers are checked per elaborated
// instance (elab's checkAssignments), where parameters have their values. So
// is what of a pattern rests on a parameter (see whereWritten).
func (c *checker) checkPatternInit(s *Scope, v *ast.Variable) {
	if s == nil || v.InitialExpr == nil {
		return
	}
	if _, ok := unparen(v.InitialExpr).(*ast.AssignPattern); !ok {
		return
	}
	sym, ok := s.Own(v.Name)
	if !ok {
		return
	}
	c.whereWritten(func(c *checker) { c.patternInit(s, sym, v.InitialExpr) })
}

func (c *checker) patternInit(s *Scope, sym *Symbol, e ast.Expr) {
	t, _ := c.ask().TypeOf(sym)
	c.checkPattern(s, t, e)
}

// checkPatternAssign is checkPatternInit for an assignment of e to lhs.
func (c *checker) checkPatternAssign(s *Scope, lhs, e ast.Expr) {
	if _, ok := unparen(e).(*ast.AssignPattern); !ok || s == nil {
		return
	}
	c.whereWritten(func(c *checker) { c.patternAssign(s, lhs, e) })
}

func (c *checker) patternAssign(s *Scope, lhs, e ast.Expr) {
	if x, _ := c.ask().Bind(s, lhs); x != nil {
		c.checkPattern(s, x.Type(), e)
	}
}

// checkPattern reports what is wrong with assignment pattern e given to a
// target of type t (see checkPatternInit). Anything else e may be is checked
// elsewhere.
func (c *checker) checkPattern(s *Scope, t Type, e ast.Expr) {
	if _, ok := unparen(e).(*ast.AssignPattern); !ok || t == nil || IsInvalid(t) {
		return
	}
	if c.in == nil && inParameterizedClass(s) {
		return // its types depend on parameters known once it is specialized
	}
	_, ds := c.ask().BindAssign(s, t, e)
	for _, d := range ds {
		// A pattern over the items this tool expands is a limit of its own,
		// citing no clause (see binder.patternItems).
		if d.Code == diag.CodeIncompatibleTypes || d.Code == diag.CodeCastRequired || d.Code == diag.CodeInvalidExpression && d.Clause == "" {
			c.set.Add(d)
		}
	}
}
