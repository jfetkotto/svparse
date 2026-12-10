package lint

import (
	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
	"github.com/jfetkotto/svparse/v2/elab"
	"github.com/jfetkotto/svparse/v2/sema"
)

func init() {
	Register(Rule{
		Name:     "sign-compare",
		Doc:      "a comparison of a signed and an unsigned vector: both are compared as unsigned, so a negative value compares as a large one (LRM 11.8.1)",
		Severity: diag.Warning,
		Check:    checkSignCompare,
	})
}

// comparisonOps are the relational and equality operators (LRM 11.4.4, 11.4.5,
// 11.4.6), whose operands are converted to a common type before comparing.
var comparisonOps = map[string]bool{
	"<": true, "<=": true, ">": true, ">=": true, "==": true, "!=": true,
	"===": true, "!==": true, "==?": true, "!=?": true,
}

// checkSignCompare reports a comparison whose operands are vectors of different
// signedness (LRM 11.8.1: the expression is then unsigned, so "i < n" with a
// negative signed i is false). As slang does, an operand whose value would be
// the same read either way does not count: a literal whose top bit is 0 ("5"),
// '0 and '1, a comparison, and arithmetic of such operands. A genvar is never
// negative where it is compared. Only built-in integral types and their
// one-dimensional vectors are compared; enums, structs and arrays are not.
//
// An untyped parameter takes the type of its value (LRM 6.20.2), so each
// specialization is checked with its own values; code no instance reaches is
// checked with the defaults.
func checkSignCompare(c *Context) {
	seen := map[ast.Position]bool{}
	visited := map[*ast.Binary]bool{}
	c.eachSpecialization(func(_ *elab.Node, nodes []specNode) {
		for _, n := range nodes {
			w := &signCompareWalker{c: c, inst: n.inst, scope: n.node.Scope, seen: seen, visited: visited}
			for _, d := range n.body {
				ast.Walk(w, d)
			}
		}
	})
	for _, f := range c.Files() {
		us, _ := c.Model.UnitScope(f.Path)
		ast.Walk(&signCompareWalker{c: c, scope: us, seen: seen, visited: visited, rest: true}, f)
	}
}

type signCompareWalker struct {
	c       *Context
	inst    *sema.Instance // nil: the defaults
	scope   *sema.Scope
	seen    map[ast.Position]bool
	visited map[*ast.Binary]bool // checked in some specialization
	rest    bool                 // checking what no specialization reached
}

func (w *signCompareWalker) Visit(n ast.Node) ast.Visitor {
	if n == nil || w.c.Cancelled() {
		return nil
	}
	switch x := n.(type) {
	case *ast.Container:
		if w.rest && w.c.Design != nil {
			return nil // what no instance reaches is not elaborated
		}
	case *ast.GenerateIf, *ast.GenerateFor, *ast.GenerateCase, *ast.GenerateBlock:
		if !w.rest {
			w.generateConditions(x)
			return nil // the blocks are elaborated as nodes of their own
		}
	case *ast.Binary:
		if comparisonOps[x.Op] && w.scope != nil && !w.seen[x.Pos()] {
			if !w.rest {
				w.visited[x] = true
				w.check(x)
			} else if !w.visited[x] {
				w.check(x)
			}
		}
	}
	if s, ok := w.c.Model.ScopeOf(n); ok {
		v := *w
		v.scope = s
		return &v
	}
	return w
}

// generateConditions checks the conditions of a generate construct, which
// are evaluated in the scope around it with its parameter values (LRM 27.5).
func (w *signCompareWalker) generateConditions(n ast.Node) {
	switch g := n.(type) {
	case *ast.GenerateIf:
		ast.Walk(w, g.Cond)
		if g.Else != nil {
			w.generateConditions(g.Else)
		}
	case *ast.GenerateFor:
		if g.Cond != nil {
			ast.Walk(w, g.Cond)
		}
	case *ast.GenerateCase:
		ast.Walk(w, g.Expr)
	}
}

func (w *signCompareWalker) query(e ast.Expr) (sema.BoundExpr, []diag.Diagnostic) {
	if w.inst != nil {
		return w.inst.Query(w.scope, e)
	}
	return w.c.Model.Query(w.scope, e)
}

// check binds each operand on its own: within the comparison the binder has
// already converted both to their common type (LRM 11.8.1), which is what
// hides the difference.
func (w *signCompareWalker) check(b *ast.Binary) {
	x, ds := w.query(b.X)
	if len(ds) != 0 {
		return
	}
	y, ds := w.query(b.Y)
	if len(ds) != 0 {
		return
	}
	xt, yt := x.Type(), y.Type()
	if !simpleVector(xt) || !simpleVector(yt) || sema.IsSigned(xt) == sema.IsSigned(yt) {
		return
	}
	if genvarName(x) || genvarName(y) {
		return
	}
	if xs, ys := effectiveSign(x), effectiveSign(y); xs == signEither || ys == signEither || xs == ys {
		return
	}
	w.seen[b.Pos()] = true
	w.c.Report(b.Pos(), "comparison of %s with %s, which differ in signedness: both are compared as unsigned", xt, yt)
}

// simpleVector reports whether t is a built-in integral type or a
// one-dimensional vector of bits.
func simpleVector(t sema.Type) bool {
	_, ok := sema.Resolve(t).(*sema.Integral)
	return ok
}

func genvarName(be sema.BoundExpr) bool {
	n, ok := be.(*sema.BName)
	return ok && n.Sym != nil && n.Sym.Kind == sema.SymGenvar
}

type sign uint8

const (
	signUnsigned sign = iota
	signSigned
	signEither // the value is the same read as signed or as unsigned
)

func signOf(t sema.Type) sign {
	if sema.IsSigned(t) {
		return signSigned
	}
	return signUnsigned
}

// both is the sign of an operator over two operands: either if one is, else
// signed only if both are (LRM 11.8.1).
func both(a, b sign) sign {
	switch {
	case a == signEither:
		return b
	case b == signEither:
		return a
	case a == signSigned && b == signSigned:
		return signSigned
	}
	return signUnsigned
}

// effectiveSign is the signedness an operand really needs, as slang works it
// out: a literal that stays positive read as signed could be either, as could
// '0 and '1; a negation is signed; arithmetic takes both operands' sign, a
// shift its left one; a comparison or logical operator yields 0 or 1.
func effectiveSign(be sema.BoundExpr) sign {
	switch e := be.(type) {
	case *sema.BLiteral:
		switch e.Kind {
		case ast.LitUnbasedUnsized, ast.LitString:
			return signEither
		case ast.LitInt:
			v := e.Value
			if w := v.Width(); w > 0 && v.IsKnown() && v.Bit(w-1) == 0 {
				return signEither
			}
			if !v.IsKnown() {
				return signEither
			}
		}
	case *sema.BUnary:
		switch e.Op {
		case "+", "~":
			return effectiveSign(e.X)
		case "-":
			return signSigned
		}
	case *sema.BBinary:
		switch e.Op {
		case "+", "-", "*", "/", "%", "&", "|", "^", "~^", "^~":
			return both(effectiveSign(e.X), effectiveSign(e.Y))
		case "<<", ">>", "<<<", ">>>", "**":
			return effectiveSign(e.X)
		case "==", "!=", "===", "!==", "<", "<=", ">", ">=", "==?", "!=?", "&&", "||", "->", "<->":
			return signEither
		}
	case *sema.BCond:
		return both(effectiveSign(e.Then), effectiveSign(e.Else))
	}
	return signOf(be.Type())
}
