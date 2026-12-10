package lint

import (
	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
	"github.com/jfetkotto/svparse/v2/sema"
)

func init() {
	Register(Rule{
		Name:     "unreachable-code",
		Doc:      "statements follow a return, break, continue or disable in the same block and can never run",
		Severity: diag.Warning,
		Check:    checkUnreachable,
	})
	Register(Rule{
		Name:     "shadowed-declaration",
		Doc:      "a declaration hides one of the same name in an enclosing scope, so a use means a different thing than it looks",
		Severity: diag.Warning,
		Check:    checkShadowing,
	})
	Register(Rule{
		Name:     "sign-mixing",
		Doc:      "an arithmetic or bitwise operator mixes signed and unsigned operands, so the signed one is silently read as unsigned (LRM 11.8.1)",
		Severity: diag.Warning,
		Check:    checkSignMixing,
	})
}

// ---- unreachable-code ----

// alwaysJumps reports whether control never continues past the statement: it
// ends in a return, break, continue or disable on every path.
func alwaysJumps(s ast.Stmt) bool {
	switch s := s.(type) {
	case *ast.Return, *ast.Break, *ast.Continue:
		return true
	case *ast.Disable:
		return !s.Fork
	case *ast.Labeled:
		return alwaysJumps(s.Body)
	case *ast.Block:
		if s.Fork {
			return false
		}
		for _, st := range s.Stmts {
			if alwaysJumps(st) {
				return true
			}
		}
	case *ast.If:
		return s.Else != nil && alwaysJumps(s.Then) && alwaysJumps(s.Else)
	}
	return false
}

func checkUnreachable(c *Context) {
	var seq func(stmts []ast.Stmt)
	seq = func(stmts []ast.Stmt) {
		for i, s := range stmts {
			if !alwaysJumps(s) {
				continue
			}
			for _, next := range stmts[i+1:] {
				if _, empty := next.(*ast.Null); empty {
					continue
				}
				c.Report(next.Pos(), "this statement can never run: control has already left the block")
				break
			}
			break
		}
	}
	for _, f := range c.Files() {
		ast.Inspect(f, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.Block:
				seq(n.Stmts)
			case *ast.Function:
				seq(n.Stmts)
			case *ast.Task:
				seq(n.Stmts)
			}
			return true
		})
	}
}

// ---- shadowed-declaration ----

func checkShadowing(c *Context) {
	check := func(s *sema.Scope) {
		if s.Parent == nil || s.Kind == sema.ScopeUnit || s.Kind == sema.ScopeClass {
			return
		}
		for _, sym := range s.Symbols() {
			if !shadowable(sym.Kind) {
				continue
			}
			outer := s.Parent.Lookup(sym.Name).Symbol
			if outer != nil && outer != sym && shadowable(outer.Kind) && outer.Scope.Kind != sema.ScopeClass {
				c.ReportRelated(sym.Pos(), []diag.Related{{Range: outer.Pos(), Message: "the declaration it hides"}},
					"%s %q hides the %s declared in an enclosing scope", sym.Kind, sym.Name, outer.Kind)
			}
		}
	}
	for _, f := range c.Files() {
		ast.Inspect(f, func(n ast.Node) bool {
			if c.Cancelled() {
				return false
			}
			if s, ok := c.Model.ScopeOf(n); ok {
				check(s)
			}
			return true
		})
	}
}

func shadowable(k sema.SymKind) bool {
	switch k {
	case sema.SymVariable, sema.SymNet, sema.SymPort, sema.SymArg, sema.SymParameter, sema.SymLoopVar, sema.SymGenvar:
		return true
	}
	return false
}

// ---- sign-mixing ----

// signSensitiveOps are the arithmetic and bitwise operators; comparisons are
// sign-compare's.
var signSensitiveOps = map[string]bool{
	"+": true, "-": true, "*": true, "/": true, "%": true, "&": true, "|": true, "^": true,
}

func checkSignMixing(c *Context) {
	eachOperands(c, signSensitiveOps, func(w *operandWalker, op string, at ast.Position, x, y sema.BoundExpr, xt, yt sema.Type) bool {
		if !signMixed(x, y, xt, yt) {
			return false
		}
		signed, unsigned := xt, yt
		if sema.IsSigned(yt) {
			signed, unsigned = yt, xt
		}
		w.c.Report(at, "operator %s mixes signed %s with unsigned %s: the signed operand is read as unsigned", op, signed, unsigned)
		return true
	})
}

// signMixed reports whether an operator's operands, of their own types xt
// and yt (before the operator converts them, LRM 11.8.1), are a signed and an
// unsigned vector that both vary and whose values the other sign would
// change. Constants are written to fit and a single
// bit is a flag, not a number, so neither counts; arith-op-mismatch and
// bitwise-op-mismatch report those at hint severity.
func signMixed(x, y sema.BoundExpr, xt, yt sema.Type) bool {
	if !sema.IsIntegral(xt) || !sema.IsIntegral(yt) || sema.IsSigned(xt) == sema.IsSigned(yt) || genvarName(x) || genvarName(y) {
		return false
	}
	// A side whose value is the same read either way, such as "c ? 2 : 4",
	// is not misread.
	if xs, ys := effectiveSign(x), effectiveSign(y); xs == signEither || ys == signEither || xs == ys {
		return false
	}
	for _, side := range []struct {
		e sema.BoundExpr
		t sema.Type
	}{{x, xt}, {y, yt}} {
		if isLiteralLike(side.e) {
			return false
		}
		if n, _ := sema.Bits(side.t); n == 1 {
			return false
		}
	}
	return true
}
