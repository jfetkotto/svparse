package lint

import (
	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
	"github.com/jfetkotto/svparse/v2/elab"
	"github.com/jfetkotto/svparse/v2/sema"
)

// operandCheck looks at a binary operator op, at "at", with operands x and y
// whose own types, before the operator converts them (LRM 11.6, 11.8), are xt
// and yt. It reports whether it reported, so one site is reported once.
type operandCheck func(w *operandWalker, op string, at ast.Position, x, y sema.BoundExpr, xt, yt sema.Type) bool

// compoundOps maps an assignment operator to the binary operator it applies:
// "a op= b" is "a = a op b" (LRM 11.4.1).
var compoundOps = map[string]string{
	"+=": "+", "-=": "-", "*=": "*", "/=": "/", "%=": "%", "&=": "&", "|=": "|", "^=": "^",
}

// eachOperands runs check on every operator in ops. An untyped parameter takes
// the type of its value (LRM 6.20.2), so each specialization is checked with
// its own values, generate conditions included; code no instance reaches is
// checked with the defaults when there is no design, and otherwise only
// outside modules, interfaces and programs (packages and $unit), since a
// module no instance reaches is not elaborated.
func eachOperands(c *Context, ops map[string]bool, check operandCheck) {
	seen := map[ast.Position]bool{}
	visited := map[ast.Node]bool{}
	var dflt *sema.Instance
	c.eachSpecialization(func(_ *elab.Node, nodes []specNode) {
		for _, n := range nodes {
			w := &operandWalker{c: c, ops: ops, check: check, inst: n.inst, scope: n.node.Scope, seen: seen, visited: visited, dflt: &dflt}
			for _, d := range n.body {
				ast.Walk(w, d)
			}
		}
	})
	for _, f := range c.Files() {
		us, _ := c.Model.UnitScope(f.Path)
		ast.Walk(&operandWalker{c: c, ops: ops, check: check, scope: us, seen: seen, visited: visited, dflt: &dflt, rest: true}, f)
	}
}

type operandWalker struct {
	c       *Context
	ops     map[string]bool
	check   operandCheck
	inst    *sema.Instance // nil: the defaults
	scope   *sema.Scope
	seen    map[ast.Position]bool
	visited map[ast.Node]bool // checked in some specialization
	dflt    **sema.Instance   // the defaults, made when first needed
	rest    bool              // checking what no specialization reached
	// covered holds the operators found by binding the expression the walker
	// is inside, which need no binding of their own.
	covered map[*ast.Binary]bool
}

func (w *operandWalker) Visit(n ast.Node) ast.Visitor {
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
		if w.covered == nil && w.ops[x.Op] {
			if covered := w.expression(x); covered != nil {
				v := *w
				v.covered = covered
				return &v
			}
		}
		if w.ops[x.Op] && !w.covered[x] {
			w.operands(x, x.Op, x.X, x.Y, x.OpPos)
		}
	case *ast.Assign:
		if op, ok := compoundOps[x.Op]; ok && w.ops[op] {
			w.operands(x, op, x.LHS, x.RHS, ast.Position{})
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
func (w *operandWalker) generateConditions(n ast.Node) {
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

func (w *operandWalker) query(e ast.Expr) (sema.BoundExpr, []diag.Diagnostic) {
	if w.inst != nil {
		return w.inst.Query(w.scope, e)
	}
	return w.c.Model.Query(w.scope, e)
}

// constant is be's value if be is a constant expression.
func (w *operandWalker) constant(be sema.BoundExpr) (sema.Const, bool) {
	inst := w.inst
	if inst == nil {
		if *w.dflt == nil {
			*w.dflt = w.c.Model.NewInstance(nil)
		}
		inst = *w.dflt
	}
	c, ds := inst.EvalBound(be)
	return c, len(ds) == 0
}

// operands binds each operand on its own: within the operator the binder has
// already converted both to their common type, which hides the difference.
// opPos is where the operator is, if the parser recorded it.
func (w *operandWalker) operands(n ast.Node, op string, xe, ye ast.Expr, opPos ast.Position) {
	if w.scope == nil || xe == nil || ye == nil || w.seen[n.Pos()] || (w.rest && w.visited[n]) {
		return
	}
	if !w.rest {
		w.visited[n] = true
	}
	x, ds := w.query(xe)
	if len(ds) != 0 {
		return
	}
	y, ds := w.query(ye)
	if len(ds) != 0 {
		return
	}
	at := opPos
	if at.File == "" {
		at = between(n.Pos(), xe.Pos(), ye.Pos())
	}
	if w.check(w, op, at, x, y, x.Type(), y.Type()) {
		w.seen[n.Pos()] = true
	}
}

// expression binds e, an operator outside any other the walker has bound, once
// and checks every operator in it from the bound tree: binding each operator's
// operands apart binds a chain "a + b + c + ..." again at every level. It
// returns the operators it found, or nil if e could not be bound, and then each
// is bound on its own.
func (w *operandWalker) expression(e *ast.Binary) map[*ast.Binary]bool {
	if w.scope == nil {
		return nil
	}
	be, _ := w.query(e)
	if _, bad := be.(*sema.BBad); bad {
		return nil
	}
	covered := map[*ast.Binary]bool{}
	sema.WalkBound(be, func(n sema.BoundExpr) bool {
		bb, ok := n.(*sema.BBinary)
		if !ok || !w.ops[bb.Op] {
			return true
		}
		src, ok := bb.Source().(*ast.Binary)
		if !ok {
			return true
		}
		covered[src] = true
		if w.seen[src.Pos()] || (w.rest && w.visited[src]) || bb.X == nil || bb.Y == nil {
			return true
		}
		if !w.rest {
			w.visited[src] = true
		}
		at := src.OpPos
		if at.File == "" {
			at = between(src.Pos(), src.X.Pos(), src.Y.Pos())
		}
		if w.check(w, bb.Op, at, bb.X, bb.Y, bb.XSelf, bb.YSelf) {
			w.seen[src.Pos()] = true
		}
		return true
	})
	return covered
}

// between is the span from the end of x to the start of y, where the operator
// is, so an operator in an expression over several lines is reported on its
// own line. A span that is empty or backwards gives way to all of n.
func between(n, x, y ast.Position) ast.Position {
	at := ast.Position{File: n.File, Line: x.EndLine, Character: x.EndCharacter, EndLine: y.Line, EndCharacter: y.Character}
	if at.File != x.File || x.File != y.File || at.Line > at.EndLine || at.Line == at.EndLine && at.Character >= at.EndCharacter {
		return n
	}
	return at
}
