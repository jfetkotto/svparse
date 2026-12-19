package sema

import (
	"fmt"
	"github.com/jfetkotto/svparse/v2/internal/ident"
	"strconv"
	"strings"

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
	if id, ok := unparen(target).(*ast.Ident); ok && !ident.Same(id.Name, n.Var) {
		c.errorf(diag.CodeInvalidStatement, "27.4", id.Pos(), "the step of this loop changes %q, but its genvar is %q", id.Name, n.Var)
	}
	ast.Inspect(n.Body, func(x ast.Node) bool {
		if in, ok := x.(*ast.GenerateFor); ok && in != n && sameName(in.Var, n.Var) {
			c.errorf(diag.CodeInvalidStatement, "27.4", in.Pos(), "genvar %q is already the variable of an enclosing loop", n.Var)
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
			if sameName(v, id.Name) {
				return true
			}
		}
		c.errorf(diag.CodeInvalidExpression, "27.4", id.Pos(), "genvar %q is used outside a generate loop", id.Name)
		return true
	})
}

// genBlockIndex reports "g[k]" naming an iteration that the generate loop
// labelled g never makes (LRM 27.6). Only a loop whose start and limit are
// literals and which counts up by one is known without elaboration; any other
// loop is left to elaboration.
func (c *nameChecker) genBlockIndex(s *Scope, n *ast.Index) {
	id, ok := n.X.(*ast.Ident)
	if !ok || s == nil {
		return
	}
	sym := s.Lookup(id.Name).Symbol
	if sym == nil || sym.Kind != SymGenerateBlock || sym.Scope == nil || sym.Scope.Node == nil {
		return
	}
	k, ok := literalInt(n.Index)
	if !ok {
		return
	}
	var loop *ast.GenerateFor
	ast.Inspect(sym.Scope.Node, func(x ast.Node) bool {
		if l, ok := x.(*ast.GenerateFor); ok && l.Body == sym.Decl {
			loop = l
		}
		return loop == nil
	})
	if loop == nil || loop.Var == "" {
		return
	}
	lo, ok := literalInt(loop.Init)
	if !ok {
		if as, isAssign := loop.Init.(*ast.AssignExpr); isAssign {
			lo, ok = literalInt(as.RHS)
		}
	}
	cond, isBin := unparen(loop.Cond).(*ast.Binary)
	if !ok || !isBin || (cond.Op != "<" && cond.Op != "<=") {
		return
	}
	if v, isVar := cond.X.(*ast.Ident); !isVar || !ident.Same(v.Name, loop.Var) {
		return
	}
	hi, ok := literalInt(cond.Y)
	if !ok || !risesByOne(loop) {
		return
	}
	if cond.Op == "<=" {
		hi++
	}
	if k < lo || k >= hi {
		c.set.Add(diag.Diagnostic{Code: diag.CodeInvalidExpression, Clause: "27.6", Severity: diag.Error, Range: n.Pos(),
			Message: fmt.Sprintf("generate block %q has no iteration %d: the loop makes %d to %d", id.Name, k, lo, hi-1)})
	}
}

// risesByOne reports whether the step of loop is "i++", "++i" or "i += 1".
func risesByOne(loop *ast.GenerateFor) bool {
	es, ok := loop.Step.(*ast.ExprStmt)
	if !ok {
		return false
	}
	switch x := es.X.(type) {
	case *ast.IncDec:
		v, isVar := x.X.(*ast.Ident)
		return x.Op == "++" && isVar && sameName(v.Name, loop.Var)
	case *ast.AssignExpr:
		v, isVar := x.LHS.(*ast.Ident)
		one, isOne := literalInt(x.RHS)
		return x.Op == "+=" && isVar && sameName(v.Name, loop.Var) && isOne && one == 1
	}
	return false
}

// literalInt is the value of e when it is a plain decimal literal.
func literalInt(e ast.Expr) (int, bool) {
	l, ok := unparen(e).(*ast.Literal)
	if !ok || l.Kind != ast.LitInt {
		return 0, false
	}
	v, err := strconv.Atoi(strings.ReplaceAll(l.Text, "_", ""))
	return v, err == nil
}

// genBlockSelects looks for "g[k]" at the head of a hierarchical name "g[k].x"
// (LRM 27.6).
func (c *nameChecker) genBlockSelects(s *Scope, e ast.Expr) {
	for i := 0; i < 16; i++ {
		ms, ok := e.(*ast.MemberSelect)
		if !ok {
			return
		}
		if ix, isIndex := ms.X.(*ast.Index); isIndex {
			c.genBlockIndex(s, ix)
		}
		e = ms.X
		if ix, isIndex := e.(*ast.Index); isIndex {
			e = ix.X
		}
	}
}

// defparamInGenerate checks a defparam written in a generate block: it may
// name only what the block itself, or something below it, holds (LRM 23.10.1),
// so the first name of its path must be declared in the block.
func (c *nameChecker) defparamInGenerate(s *Scope, n *ast.Defparam) {
	if s == nil || s.Kind != ScopeGenerate {
		return
	}
	for i := range n.Assigns {
		x := n.Assigns[i].LHS
		for {
			ms, ok := x.(*ast.MemberSelect)
			if !ok {
				break
			}
			x = ms.X
		}
		if ix, ok := x.(*ast.Index); ok {
			x = ix.X
		}
		id, ok := x.(*ast.Ident)
		if !ok {
			continue
		}
		if _, here := s.syms[key(id.Name)]; !here {
			c.set.Add(diag.Diagnostic{Code: diag.CodeInvalidExpression, Clause: "23.10.1", Severity: diag.Error, Range: id.Pos(),
				Message: fmt.Sprintf("a defparam in a generate block cannot reach %q, which the block does not hold", id.Name)})
		}
	}
}
