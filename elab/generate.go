package elab

import (
	"strconv"
	"strings"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
	"github.com/jfetkotto/svparse/v2/internal/ident"
	"github.com/jfetkotto/svparse/v2/sema"
	"github.com/jfetkotto/svparse/v2/svint"
)

// items elaborates the module items of a body that create hierarchy:
// instantiations, generate constructs and nested modules.
func (e *elaborator) items(n *Node, sc *sema.Scope, decls []ast.Decl) {
	for _, d := range decls {
		if e.cancelled() {
			return
		}
		switch d := d.(type) {
		case *ast.Instantiation:
			e.instantiate(n, sc, d)
		case *ast.GenerateRegion:
			e.items(n, sc, d.Body)
		case *ast.GenerateBlock:
			e.block(n, sc, d, nil, "")
		case *ast.GenerateIf:
			e.generateIf(n, sc, d)
		case *ast.GenerateCase:
			e.generateCase(n, sc, d)
		case *ast.GenerateFor:
			e.generateFor(n, sc, d)
		case *ast.ElabTask:
			e.elabTask(d)
		case *ast.Container:
			e.implicitInstance(n, sc, d)
		}
	}
}

// elabTask reports an elaboration system task in a scope being elaborated
// (LRM 20.10.1): $fatal and $error are errors, $warning a warning, and $info
// says nothing. The message is the task's format string, unformatted.
func (e *elaborator) elabTask(t *ast.ElabTask) {
	sev := diag.Error
	switch t.Name {
	case "$warning":
		sev = diag.Warning
	case "$info":
		return
	}
	args := t.Args
	if t.Name == "$fatal" && len(args) > 0 {
		args = args[1:] // the finish number
	}
	msg := t.Name
	if len(args) > 0 {
		if lit, ok := args[0].(*ast.Literal); ok && lit.Kind == ast.LitString {
			if s, err := strconv.Unquote(lit.Text); err == nil {
				msg += ": " + s
			} else {
				msg += ": " + lit.Text
			}
		}
	}
	e.emit(diag.Diagnostic{Code: diag.CodeElaborationTask, Clause: "20.10.1", Severity: sev, Range: t.Pos(), Message: msg})
}

// evalIn evaluates a constant expression in the node's environment.
func (e *elaborator) evalIn(n *Node, sc *sema.Scope, x ast.Expr, env *sema.Env) (sema.Const, bool) {
	c, ds := e.model.Eval(sc, x, env)
	e.addAll(ds)
	return c, len(ds) == 0 && !isEmpty(c)
}

func isEmpty(c sema.Const) bool { return c.Invalid() }

func (e *elaborator) generateIf(n *Node, sc *sema.Scope, g *ast.GenerateIf) {
	c, ok := e.evalIn(n, sc, g.Cond, n.Env)
	if !ok {
		return
	}
	// A condition with an unknown bit counts as false (LRM 27.5).
	if truthy(c) {
		e.block(n, sc, g.Then, nil, "")
		return
	}
	switch els := g.Else.(type) {
	case nil:
	case *ast.GenerateIf:
		e.generateIf(n, sc, els)
	case *ast.GenerateBlock:
		e.block(n, sc, els, nil, "")
	}
}

func truthy(c sema.Const) bool {
	switch c.Kind {
	case sema.ConstReal:
		return c.Real != 0
	case sema.ConstString:
		return strings.Trim(c.Str, "\x00") != "" // a vector of zeros has characters
	}
	return svint.Truth(c.Int) == svint.Bit1
}

func (e *elaborator) generateCase(n *Node, sc *sema.Scope, g *ast.GenerateCase) {
	var exprs []ast.Expr
	var bodies []*ast.GenerateBlock // of the item each is in
	var selected *ast.GenerateBlock
	for i := range g.Items {
		item := &g.Items[i]
		if item.Default {
			selected = item.Body
			continue
		}
		for _, x := range item.Exprs {
			exprs, bodies = append(exprs, x), append(bodies, item.Body)
		}
	}
	match, ok, ds := e.model.EvalCase(sc, g.Expr, exprs, n.Env)
	e.addAll(ds)
	if !ok {
		return
	}
	if match >= 0 {
		selected = bodies[match]
	}
	if selected != nil {
		e.block(n, sc, selected, nil, "")
	}
}

// loopVar is the genvar of a loop iteration and its value.
type loopVar struct {
	sym *sema.Symbol
	val sema.Const
}

// evalGenvar applies the integer assignment context before checking for x or z.
// Bits discarded on assignment are not part of the genvar (LRM 27.4, 6.11.2).
func (e *elaborator) evalGenvar(sc *sema.Scope, expr ast.Expr, env *sema.Env) (sema.Const, bool) {
	c, ds := e.model.EvalAssign(sc, sema.NewIntegral(sema.BaseInteger), expr, env)
	e.addAll(ds)
	return c, len(ds) == 0 && !isEmpty(c) && c.Kind == sema.ConstInt
}

func (e *elaborator) generateFor(n *Node, sc *sema.Scope, g *ast.GenerateFor) {
	if _, ok := e.model.ScopeOf(g.Body); !ok {
		return
	}
	header := e.model.HeaderScope(sc, g)
	gv := header.Lookup(g.Var).Symbol
	if gv == nil || gv.Kind != sema.SymGenvar {
		e.errorf(diag.CodeUndeclared, "27.4", g.Pos(), "%q is not a genvar", g.Var)
		return
	}
	env := n.Env
	c, ok := e.evalGenvar(header, g.Init, env)
	if !ok {
		return
	}
	cur := c
	for iter := 0; ; iter++ {
		if e.cancelled() {
			return
		}
		// LRM 27.4 forbids x or z even when the condition would end the loop.
		if !cur.Int.IsKnown() {
			e.errorf(diag.CodeNotConstant, "27.4", g.Pos(), "genvar %q contains x or z", g.Var)
			return
		}
		iterEnv := e.newEnv(env.Params, env.Genvars.With(gv, cur), env.Types)
		iterEnv.Instance = instanceEnv(env)
		cond, ok := e.evalIn(n, header, g.Cond, iterEnv)
		if !ok || !truthy(cond) {
			return
		}
		if iter >= e.opts.MaxGenerateIters {
			e.errorf(diag.CodeGenerateLimit, "", g.Pos(), "generate loop over %q ran more than %d iterations", g.Var, e.opts.MaxGenerateIters)
			return
		}
		idx, ok := cur.Int64()
		if !ok {
			e.errorf(diag.CodeNotConstant, "27.4", g.Pos(), "genvar %q is not a known integer", g.Var)
			return
		}
		e.block(n, sc, g.Body, &loopVar{gv, cur}, "["+strconv.FormatInt(idx, 10)+"]")
		next, ok := e.step(header, g, iterEnv)
		if !ok {
			return
		}
		cur = next
	}
}

// step computes the genvar's next value from the loop's iteration statement.
func (e *elaborator) step(sc *sema.Scope, g *ast.GenerateFor, env *sema.Env) (sema.Const, bool) {
	var expr ast.Expr
	ident := &ast.Ident{Name: g.Var}
	ident.SetPos(g.Pos())
	lit := func(text string) ast.Expr {
		l := &ast.Literal{Kind: ast.LitInt, Text: text}
		l.SetPos(g.Pos())
		return l
	}
	bin := func(op string, x, y ast.Expr) ast.Expr {
		b := &ast.Binary{Op: op, X: x, Y: y}
		b.SetPos(g.Pos())
		return b
	}
	switch s := g.Step.(type) {
	case *ast.Assign:
		if s.Op == "=" {
			expr = s.RHS
		} else {
			expr = bin(s.Op[:len(s.Op)-1], ident, s.RHS)
		}
	case *ast.ExprStmt:
		if id, ok := s.X.(*ast.IncDec); ok {
			op := "+"
			if id.Op == "--" {
				op = "-"
			}
			expr = bin(op, ident, lit("1"))
		}
	}
	if expr == nil {
		e.errorf(diag.CodeNotConstant, "27.4", g.Pos(), "the iteration of a generate loop must assign its genvar")
		return sema.Const{}, false
	}
	return e.evalGenvar(sc, expr, env)
}

// block elaborates one generate block as a child of n: a selected branch, a
// loop iteration (loop and suffix set) or a bare begin/end.
func (e *elaborator) block(n *Node, sc *sema.Scope, blk *ast.GenerateBlock, loop *loopVar, suffix string) {
	if e.cancelled() {
		return
	}
	if !e.reserve(blk.Pos()) {
		return
	}
	bs, ok := e.model.ScopeOf(blk)
	if !ok {
		return
	}
	node := &Node{Kind: KindBlock, Name: ident.Elem(bs.Name, suffix), Parent: n, Scope: bs, Decl: blk}
	n.Children = append(n.Children, node)
	if e.prevD != nil && n.old != nil {
		if node.old = e.oldChild(n.old, KindBlock, node.Name); node.old != nil {
			e.matched = append(e.matched, node)
		}
	}
	if loop != nil {
		idx, _ := loop.val.Int64()
		node.Index, node.HasIndex = int(idx), true
	}
	depth := 0
	for p := n; p != nil; p = p.Parent {
		depth++
	}
	if depth >= e.opts.MaxDepth {
		e.events++
		e.errorf(diag.CodeInstantiationDepth, "", blk.Pos(), "the hierarchy is nested more than %d deep at %s", e.opts.MaxDepth, node.Path())
		return
	}
	node.Env = e.newEnv(n.Env.Params, n.Env.Genvars, n.Env.Types)
	node.Env.Instance = instanceEnv(n.Env)
	node.Env.Interface, node.Env.Block = e.interfaceLookup(node), blockLookup(node)
	if loop != nil {
		node.Env.Genvars = node.Env.Genvars.With(loop.sym, loop.val)
	}
	e.evalParams(node, bs, paramSymbols(bs), nil, nil)
	e.collectDefparams(node, bs, blk.Body)
	// Defparams of the enclosing node that name this block reach its contents.
	base := bs.Name
	for _, dp := range forwardedFor(n, base) {
		node.defparams = append(node.defparams, dp)
	}
	e.implicitNets(node, bs, blk.Body)
	e.items(node, bs, blk.Body)
}

// instanceEnv is the environment of the module instance that env belongs to:
// env itself for an instance, the instance's for a generate block.
func instanceEnv(env *sema.Env) *sema.Env {
	if env.Instance != nil {
		return env.Instance
	}
	return env
}
