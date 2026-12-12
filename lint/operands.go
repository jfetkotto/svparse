package lint

import (
	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
	"github.com/jfetkotto/svparse/v2/elab"
	"github.com/jfetkotto/svparse/v2/sema"
)

// operandCheck looks at a binary operator op, at "at", with operands x and y
// whose own types, before the operator converts them (LRM 11.6, 11.8), are xt
// and yt. It reports with w.report, and returns whether it did, so one site is
// reported once.
type operandCheck func(w *operandWalker, op string, at ast.Position, x, y sema.BoundExpr, xt, yt sema.Type) bool

// compoundOps maps an assignment operator to the binary operator it applies:
// "a op= b" is "a = a op b" (LRM 11.4.1).
var compoundOps = map[string]string{
	"+=": "+", "-=": "-", "*=": "*", "/=": "/", "%=": "%", "&=": "&", "|=": "|", "^=": "^",
}

// operandRule is a rule that checks the operands of the operators in ops.
type operandRule struct {
	name  string
	ops   map[string]bool
	check operandCheck
}

// operandRules are the rules registered with registerOperandRule.
var operandRules []operandRule

// operandState is an operand rule's part of a walk: what it has reported, by
// site, and its findings.
type operandState struct {
	operandRule
	seen  map[ast.Position]bool
	found []operandFinding
}

// operandFinding is one finding of an operand rule, kept until that rule runs.
type operandFinding struct {
	at     ast.Position
	format string
	args   []any
}

// registerOperandRule registers r to run check on every operator in ops. The
// operand rules are worked out together by the first of them to run, in one
// walk of the design that binds each expression once for all of them, as
// slang binds an expression once for all its analyses; each rule keeps what
// it has reported apart, and then reports its own findings.
func registerOperandRule(r Rule, ops map[string]bool, check operandCheck) {
	operandRules = append(operandRules, operandRule{r.Name, ops, check})
	r.Check = func(c *Context) {
		for _, f := range c.operandFindings()[c.rule.Name] {
			c.Report(f.at, f.format, f.args...)
		}
	}
	Register(r)
}

// operandFindings returns each enabled operand rule's findings, worked out on
// first use. An untyped parameter takes the type of its value (LRM 6.20.2), so
// each specialization is checked with its own values, generate conditions
// included; code no instance reaches is checked with the defaults when there
// is no design, and otherwise only outside modules, interfaces and programs
// (packages and $unit), since a module no instance reaches is not elaborated.
func (c *Context) operandFindings() map[string][]operandFinding {
	if c.sh != nil && c.sh.operands != nil {
		return c.sh.operands
	}
	var rules []*operandState
	ops := map[string]bool{}
	for _, r := range operandRules {
		if c.sh != nil && c.sh.off[r.name] {
			continue
		}
		rules = append(rules, &operandState{operandRule: r, seen: map[ast.Position]bool{}})
		for op := range r.ops {
			ops[op] = true
		}
	}
	walkElaborated(c, operandWalker{ops: ops, rules: rules})
	found := map[string][]operandFinding{}
	for _, r := range rules {
		found[r.name] = r.found
	}
	if c.sh != nil {
		c.sh.operands = found
	}
	return found
}

// eachNode runs f on every node of what is elaborated, as operandFindings
// describes, with the walker's scope and parameter values. f calls w.first to
// look at each site once.
func eachNode(c *Context, f func(w *operandWalker, n ast.Node)) {
	walkElaborated(c, operandWalker{onNode: f})
}

// walkElaborated walks what is elaborated with a copy of proto, as
// operandFindings describes.
func walkElaborated(c *Context, proto operandWalker) {
	seen := map[ast.Position]bool{}
	visited := map[ast.Node]bool{}
	var dflt *sema.Instance
	c.eachSpecialization(func(_ *elab.Node, nodes []specNode) {
		for _, n := range nodes {
			w := proto
			w.c, w.inst, w.scope, w.seen, w.visited, w.dflt = c, n.inst, n.node.Scope, seen, visited, &dflt
			for _, p := range n.node.Params {
				if p.Overridden {
					if w.overridden == nil {
						w.overridden = map[*sema.Symbol]bool{}
					}
					w.overridden[p.Sym] = true
				}
			}
			for _, d := range n.params {
				ast.Walk(&w, d)
			}
			for _, d := range n.body {
				ast.Walk(&w, d)
			}
		}
	})
	for _, f := range c.Files() {
		us, _ := c.Model.UnitScope(f.Path)
		w := proto
		w.c, w.scope, w.seen, w.visited, w.dflt, w.rest = c, us, seen, visited, &dflt, true
		ast.Walk(&w, f)
	}
}

type operandWalker struct {
	c       *Context
	ops     map[string]bool // the operators any of rules checks
	rules   []*operandState
	cur     *operandState  // the rule whose check is running
	inst    *sema.Instance // nil: the defaults
	scope   *sema.Scope
	seen    map[ast.Position]bool
	visited map[ast.Node]bool // checked in some specialization
	dflt    **sema.Instance   // the defaults, made when first needed
	rest    bool              // checking what no specialization reached
	// covered holds the operators found by binding the expression the walker
	// is inside, which need no binding of their own.
	covered map[*ast.Binary]bool
	// onNode, if set, is called on each node.
	onNode func(w *operandWalker, n ast.Node)
	// overridden are the parameters the instance gives values to: their
	// defaults are not elaborated, so not checked (LRM 23.10).
	overridden map[*sema.Symbol]bool
}

// first reports whether n is to be checked now: not yet reported, and, when
// checking what no specialization reached, not checked in one.
func (w *operandWalker) first(n ast.Node) bool {
	if w.scope == nil || w.seen[n.Pos()] || (w.rest && w.visited[n]) {
		return false
	}
	if !w.rest {
		w.visited[n] = true
	}
	return true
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
	case *ast.Parameter:
		if w.overridden != nil && w.scope != nil {
			if sym, ok := w.scope.Own(x.Name); ok && w.overridden[sym] {
				return nil
			}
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
	if w.onNode != nil {
		w.onNode(w, n)
	}
	if s, ok := w.c.Model.ScopeOf(n); ok {
		v := *w
		v.scope = s
		return &v
	}
	return w
}

// report records a finding of the operand rule whose check is running.
func (w *operandWalker) report(at ast.Position, format string, args ...any) {
	w.cur.found = append(w.cur.found, operandFinding{at, format, args})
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
			*w.dflt = w.c.defaultInstance()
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
	if w.scope == nil || xe == nil || ye == nil || (w.rest && w.visited[n]) || !w.wanted(op, n.Pos()) {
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
	w.dispatch(op, n.Pos(), at, x, y, x.Type(), y.Type())
}

// wanted reports whether some rule checks op and has not reported at pos.
func (w *operandWalker) wanted(op string, pos ast.Position) bool {
	for _, r := range w.rules {
		if r.ops[op] && !r.seen[pos] {
			return true
		}
	}
	return false
}

// dispatch runs the check of each rule that checks op and has not reported
// at pos, the operator's site; a rule that reports there is done with it.
func (w *operandWalker) dispatch(op string, pos, at ast.Position, x, y sema.BoundExpr, xt, yt sema.Type) {
	for _, r := range w.rules {
		if !r.ops[op] || r.seen[pos] {
			continue
		}
		w.cur = r
		if r.check(w, op, at, x, y, xt, yt) {
			r.seen[pos] = true
		}
	}
	w.cur = nil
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
		if (w.rest && w.visited[src]) || bb.X == nil || bb.Y == nil || !w.wanted(bb.Op, src.Pos()) {
			return true
		}
		if !w.rest {
			w.visited[src] = true
		}
		at := src.OpPos
		if at.File == "" {
			at = between(src.Pos(), src.X.Pos(), src.Y.Pos())
		}
		w.dispatch(bb.Op, src.Pos(), at, bb.X, bb.Y, bb.XSelf, bb.YSelf)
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
