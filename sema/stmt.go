package sema

import (
	"fmt"
	"slices"
	"strings"
	"unicode/utf16"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
	"github.com/jfetkotto/svparse/v2/internal/ident"
)

// CheckStatements applies the statement-level rules of the LRM to every
// process, subroutine and continuous assignment in the compilation and returns
// what it finds, sorted by position:
//
//   - the target of an assignment is something assignable (LRM 10.3, 10.4): not
//     an input port, parameter, enum constant or genvar, and not a net when the
//     assignment is procedural (LRM 6.5);
//   - break and continue are inside a loop (LRM 12.8);
//   - return gives a value exactly when a function returns one (LRM 13.4);
//   - a function has no delays, event controls or waits (LRM 13.4.4);
//   - a variable's drivers are compatible: one that a continuous assignment
//     drives, or that always_comb, always_latch or always_ff writes, has no
//     other driver (LRM 6.5, 9.2.2).
//
// It also applies the rules of enumerations (value width and 2-state values,
// LRM 6.19), classes (abstract, interface and pure members, randc, "new", LRM
// 8), assignment-pattern initializers (LRM 10.9), streaming operators (LRM
// 11.4.14) and subroutine arguments. Names it cannot resolve are skipped:
// CheckNames reports them.
func (m *Model) CheckStatements() []diag.Diagnostic { return m.CheckStatementsIn(nil) }

// CheckStatementsIn is CheckStatements for the files whose path is in files
// (nil means all of them).
func (m *Model) CheckStatementsIn(files map[string]bool) []diag.Diagnostic {
	c := &checker{m: m}
	for _, f := range m.comp.files {
		if files != nil && !files[f.Path] {
			continue
		}
		us, _ := m.UnitScope(f.Path)
		c.checkEnums(us, f)
		for _, d := range f.Decls {
			c.decl(us, d)
		}
		c.drivers(us, f)
	}
	return c.set.Sorted()
}

type checker struct {
	m        *Model
	in       *Instance           // whose values to judge with, nil for those of the declarations
	quiet    bool                // see asker
	genLoops []string            // the genvars of the generate loops being walked
	labeled  map[*ast.Block]bool // blocks that a statement label names
	// root is the statement being walked and rootIn the scope it is in, and
	// notReached is decidedIn of it once a stream was met there.
	root       ast.Stmt
	rootIn     *Scope
	notReached map[ast.Node]bool

	set      diag.Set
	external map[string]bool // see externalDefinitions

	// What gather finds: the writes of each variable, the variables in the order
	// they were first written, for determinism, the generate blocks, and whether there
	// are nested design elements.
	writes map[*Symbol][]write
	order  []*Symbol
	blocks map[*Scope]genBlock
	nests  bool

	// evals and spans are what is left of the work for a write and of
	// maxVariableSpans, or nil for no limit.
	evals *work
	spans *int
	// runsOf is what loopValues found for the variables of for loops, and changed
	// what changes and control did, which is the same for every instance.
	runsOf map[*Symbol]loopRun
	// passing, coming, flows, verdicts, cases and calls are what passed, comes,
	// flow, passes, passesCase and callOf found, and design what the work for a
	// call is taken from, nil for no limit.
	passing  map[*guarded]passed
	coming   map[comesAt]coming
	flows    map[*guardTree]*bodyFlow
	verdicts map[guardAt]verdict // of a guard in iterations
	cases    map[caseAt]caseRun
	at       loopsAt // for a checker of an iteration, which one
	calls    map[*calledFunction]*callSite
	design   *Drivers
	el       *elementDrivers // the element that is read, while it is (see disabling)
	changed  map[loopBody]bool
	controls map[*ast.For]control
	shared   int // what is left of textWork for the writes that gather finds
}

type procInfo struct {
	kind string
	node ast.Node
	s    *Scope // that node is in
}

type subInfo struct {
	kind    string // "function" or "task"
	name    string
	sym     *Symbol
	returns bool // a function whose return gives a value
}

func (c *checker) errorf(code, clause string, at ast.Position, format string, args ...any) {
	c.set.Add(diag.Diagnostic{Code: code, Clause: clause, Severity: diag.Error, Range: at, Message: fmt.Sprintf(format, args...), Form: format})
}

// decl checks one declaration found in scope s.
func (c *checker) decl(s *Scope, d ast.Decl) {
	if s == nil || shadowedDefinition(c.m, d) {
		return
	}
	switch n := d.(type) {
	case *ast.Variable:
		c.checkPatternInit(s, n)
		if isStream(n.InitialExpr) {
			c.whereWritten(func(c *checker) { c.streamValue(s, n, Reached) })
		}
	case *ast.Container:
		c.decls(c.scopeOf(n, s), n.Body)
	case *ast.Package:
		c.packageRules(c.scopeOf(n, s), n)
		c.decls(c.scopeOf(n, s), n.Body)
	case *ast.Class:
		cs := c.scopeOf(n, s)
		c.classRules(cs, n)
		c.decls(cs, n.Body)
	case *ast.Constraint:
		if cs := c.m.outOfBlock(s, n); cs != nil {
			c.constraintValues(cs, n)
		}
	case *ast.Function:
		c.argumentRules(s, n.Lifetime, n.Args, n.Scope != "" || n.Prototype)
		c.subroutineDecls(c.scopeOf(n, s), n.Decls)
		c.subroutine(c.scopeOf(n, s), "function", n.Name, n.Scope, n.ReturnType, n.Stmts)
		if n.Scope == "" {
			c.thisRules(c.scopeOf(n, s), n.Static, n.Stmts)
			if n.Virtual && enclosingClass(s) == nil {
				c.errorf(diag.CodeClassRule, "8.20", n.Pos(), "\"virtual\" belongs to a class method")
			}
		} else if !n.Prototype {
			c.outOfBlockRules(s, c.scopeOf(n, s), n.Name, n.Scope, n.ReturnType, n.Args, true, n.Pos())
		}
	case *ast.Task:
		c.argumentRules(s, n.Lifetime, n.Args, n.Scope != "" || n.Prototype)
		c.subroutineDecls(c.scopeOf(n, s), n.Decls)
		c.subroutine(c.scopeOf(n, s), "task", n.Name, n.Scope, ast.Type{}, n.Stmts)
		if n.Scope == "" {
			c.thisRules(c.scopeOf(n, s), n.Static, n.Stmts)
			if n.Virtual && enclosingClass(s) == nil {
				c.errorf(diag.CodeClassRule, "8.20", n.Pos(), "\"virtual\" belongs to a class method")
			}
		} else if !n.Prototype {
			c.outOfBlockRules(s, c.scopeOf(n, s), n.Name, n.Scope, ast.Type{}, n.Args, false, n.Pos())
		}
	case *ast.Initial:
		c.procedureRules(s, n)
		c.process(s, &procInfo{"initial", n, s}, n.Body)
		c.thisRules(s, false, []ast.Stmt{n.Body})
	case *ast.Final:
		c.procedureRules(s, n)
		c.process(s, &procInfo{"final", n, s}, n.Body)
		c.thisRules(s, false, []ast.Stmt{n.Body})
	case *ast.Always:
		c.procedureRules(s, n)
		c.process(s, &procInfo{n.Kind, n, s}, n.Body)
		c.thisRules(s, false, []ast.Stmt{n.Body})
	case *ast.AssertionItem:
		c.clockRule(s, n)
		c.process(s, &procInfo{"assertion", n, s}, n.Body)
	case *ast.ContinuousAssign:
		for i := range n.Assigns {
			a := &n.Assigns[i]
			c.genvarUse(s, a.LHS)
			c.genvarUse(s, a.RHS)
			c.assignTarget(s, nil, &procInfo{"continuous", a, s}, a.LHS, "continuous")
			c.continuousIndexRule(s, a.LHS)
			ast.Inspect(a.RHS, func(x ast.Node) bool {
				switch x.(type) {
				case *ast.IncDec, *ast.AssignExpr:
					c.errorf(diag.CodeInvalidExpression, "11.4.2", x.Pos(), "a continuous assignment cannot change a variable in its expression")
				}
				return true
			})
			c.checkPatternAssign(s, a.LHS, a.RHS)
			if streams(a.LHS, a.RHS) {
				c.whereWritten(func(c *checker) { c.continuousStream(s, a, Reached) })
			}
		}
	case *ast.GenerateRegion:
		c.decls(s, n.Body)
	case *ast.GenerateBlock:
		c.decls(c.scopeOf(n, s), n.Body)
	case *ast.GenerateIf:
		c.decl(s, n.Then)
		if n.Else != nil {
			c.decl(s, n.Else)
		}
	case *ast.GenerateFor:
		c.generateForRules(n)
		c.genLoops = append(c.genLoops, n.Var)
		c.decl(s, n.Body)
		c.genLoops = c.genLoops[:len(c.genLoops)-1]
	case *ast.GenerateCase:
		defaults := 0
		for i := range n.Items {
			if n.Items[i].Default {
				defaults++
				if defaults == 2 {
					c.errorf(diag.CodeInvalidStatement, "27.5", n.Items[i].Pos(), "a case generate has one default item")
				}
			}
		}
		for i := range n.Items {
			c.decl(s, n.Items[i].Body)
		}
	}
}

func (c *checker) decls(s *Scope, list []ast.Decl) {
	for _, d := range list {
		c.decl(s, d)
	}
}

func (c *checker) scopeOf(n ast.Node, fallback *Scope) *Scope {
	if s, ok := c.m.ScopeOf(n); ok {
		return s
	}
	return fallback
}

func (c *checker) process(s *Scope, p *procInfo, body ast.Stmt) {
	if body != nil {
		c.walk(stmtCtx{scope: s, proc: p}, body)
	}
}

func (c *checker) subroutine(s *Scope, kind, name, class string, ret ast.Type, stmts []ast.Stmt) {
	info := &subInfo{kind: kind, name: name}
	if kind == "function" {
		info.returns = ret.Name != "void" && name != "new"
	}
	switch {
	case s != nil && s.Parent != nil && class == "":
		info.sym, _ = s.Parent.Own(name)
	case s != nil && class != "":
		// An out-of-block method (LRM 8.24): its symbol is the prototype in
		// the class, which the method's names resolve into.
		if r := s.Lookup(name); r.Symbol != nil && r.Symbol.Kind == SymFunction && r.Symbol.Scope != nil &&
			r.Symbol.Scope.Kind == ScopeClass && ident.Same(r.Symbol.Scope.Name, lastSegment(class)) {
			info.sym = r.Symbol
		}
	}
	for _, st := range stmts {
		c.walk(stmtCtx{scope: s, sub: info}, st)
	}
}

// lastSegment is the last name of a "::"-qualified name.
func lastSegment(q string) string {
	if i := strings.LastIndex(q, "::"); i >= 0 {
		return q[i+2:]
	}
	return q
}

// stmtCtx is what a statement is checked against: the scope its names resolve
// in, how many loops enclose it, and whether it is in a process or subroutine.
type stmtCtx struct {
	scope   *Scope
	loops   int
	forks   int  // enclosing fork ... join blocks
	spawned bool // in a fork ... join_none, whose processes may wait (LRM 13.4.4)
	randSeq bool // in a randsequence code block
	sub     *subInfo
	proc    *procInfo
}

type stmtWalker struct {
	c   *checker
	ctx stmtCtx
}

// walk checks root, a statement of a process or subroutine, in ctx.
func (c *checker) walk(ctx stmtCtx, root ast.Stmt) {
	c.root, c.rootIn, c.notReached = root, ctx.scope, nil
	ast.Walk(&stmtWalker{c: c, ctx: ctx}, root)
}

// reach is that of n, a statement or declaration in c.root.
func (c *checker) reach(n ast.Node) Reach {
	if c.notReached == nil {
		c.notReached = c.m.decidedIn(c.rootIn, c.root)
	}
	if c.notReached[n] {
		return ReachedHere
	}
	return Reached
}

func (w *stmtWalker) with(f func(*stmtCtx)) *stmtWalker {
	n := *w
	f(&n.ctx)
	return &n
}

func (w *stmtWalker) Visit(n ast.Node) ast.Visitor {
	c, ctx := w.c, w.ctx
	switch n := n.(type) {
	case *ast.Labeled:
		if b, ok := n.Body.(*ast.Block); ok {
			if c.labeled == nil {
				c.labeled = map[*ast.Block]bool{}
			}
			c.labeled[b] = true
		}
	case *ast.Block:
		if n.EndLabel != "" && n.Label == "" && !c.labeled[n] {
			c.errorf(diag.CodeInvalidStatement, "9.3.4", endLabelPos(n), "end label %q has no matching label on the block", n.EndLabel)
		}
		if n.Fork && ctx.sub != nil && ctx.sub.kind == "function" && n.Join != "join_none" {
			c.errorf(diag.CodeInvalidStatement, "13.4", n.Pos(), "function %q can only contain fork ... join_none", ctx.sub.name)
		}
		s, hasScope := c.m.ScopeOf(n)
		if hasScope || n.Fork {
			return w.with(func(x *stmtCtx) {
				if hasScope {
					x.scope = s
				}
				if n.Fork {
					x.loops = 0 // a jump cannot leave a fork (LRM 9.3.2)
					x.forks++
					x.spawned = x.spawned || n.Join == "join_none"
				}
			})
		}
	case *ast.For:
		return w.with(func(x *stmtCtx) {
			x.loops++
			if s, ok := c.m.ScopeOf(n); ok {
				x.scope = s
			}
		})
	case *ast.Foreach:
		if ctx.scope != nil {
			c.whereWritten(func(c *checker) { c.foreachDims(ctx.scope, n.Array, n.Vars, n.Pos()) })
		}
		return w.with(func(x *stmtCtx) {
			x.loops++
			if s, ok := c.m.ScopeOf(n); ok {
				x.scope = s
			}
		})
	case *ast.While, *ast.DoWhile, *ast.Repeat, *ast.Forever:
		return w.with(func(x *stmtCtx) { x.loops++ })
	case *ast.RandCode:
		// "break" and "return" end the production here (LRM 18.17.6).
		return w.with(func(x *stmtCtx) { x.loops++; x.randSeq = true })
	case *ast.Break:
		if ctx.loops == 0 {
			c.errorf(diag.CodeBreakOutsideLoop, "12.8", n.Pos(), "break is not inside a loop")
		}
	case *ast.Continue:
		if ctx.loops == 0 {
			c.errorf(diag.CodeContinueOutsideLoop, "12.8", n.Pos(), "continue is not inside a loop")
		}
	case *ast.Return:
		c.checkReturn(ctx, n)
	case *ast.If:
		if n.Pattern != nil && ctx.scope != nil {
			if x, _ := c.m.Query(ctx.scope, n.Cond); x != nil {
				c.checkPattern12(x.Type(), n.Pattern)
			}
		}
		if x, _ := c.m.Query(ctx.scope, n.Cond); x != nil && ctx.scope != nil && n.Pattern == nil {
			switch Resolve(x.Type()).(type) {
			case *Struct, *Union, *UnpackedArray, *DynamicArray, *Queue, *AssocArray:
				if !IsIntegral(x.Type()) {
					c.errorf(diag.CodeInvalidExpression, "12.4", n.Cond.Pos(), "the condition of an if is a value that is true or false, not %s", x.Type())
				}
			}
		}
	case *ast.ConcurrentAssert:
		if n.Kind == "expect" && ctx.sub != nil && ctx.sub.kind == "function" {
			c.errorf(diag.CodeInvalidExpression, "16.17", n.Pos(), "expect blocks, so it is allowed in a task and not in a function")
		}
	case *ast.Case:
		if n.Kind == "case" && !n.Inside && !n.Matches {
			byType := caseTypeRef(n.Subject)
			for i := range n.Items {
				for _, e := range n.Items[i].Exprs {
					if e != nil && caseTypeRef(e) != byType {
						c.errorf(diag.CodeInvalidExpression, "6.23", e.Pos(), mixedTypeCase)
					}
				}
			}
		}
	case *ast.RandCase:
		for i := range n.Items {
			if x, _ := c.m.Query(ctx.scope, n.Items[i].Weight); x != nil && ctx.scope != nil && IsReal(x.Type()) {
				c.errorf(diag.CodeInvalidExpression, "18.16", n.Items[i].Weight.Pos(), "a randcase weight is an integral expression, not %s", x.Type())
			}
		}
	case *ast.Assign:
		if m, ok := n.LHS.(*ast.MemberSelect); ok && (m.Member == "rand_mode" || m.Member == "constraint_mode") && !c.aggregateMember(ctx.scope, m) {
			c.errorf(diag.CodeInvalidLValue, "18.8, 18.9", n.LHS.Pos(), "%s is a method and cannot be assigned", m.Member)
		}
		kind := "blocking"
		if n.Nonblocking() {
			kind = "nonblocking"
		}
		c.assignOpRules(ctx.scope, n)
		c.assignTarget(ctx.scope, ctx.sub, ctx.procFor(), n.LHS, kind)
		if kind == "nonblocking" {
			c.nonblockingTarget(ctx.scope, n.LHS)
		}
		c.checkEnumAssign(ctx.scope, n)
		c.checkConstProperty(&ctx, n)
		if s := ctx.scope; streams(n.LHS, n.RHS) {
			reach := c.reach(n)
			c.whereWritten(func(c *checker) { c.streamStatement(s, n, reach) })
		}
		if n.Control != nil {
			c.timing(ctx, n.Control.Pos())
		}
	case *ast.Variable:
		c.checkPatternInit(ctx.scope, n)
		c.staticInitializer(ctx.scope, n)
		if isStream(n.InitialExpr) {
			s := ctx.scope
			reach := c.reach(n)
			c.whereWritten(func(c *checker) { c.streamValue(s, n, reach) })
		}
	case *ast.ProcAssign:
		c.procAssignRules(ctx.scope, n)
		c.assignTarget(ctx.scope, ctx.sub, nil, n.LHS, "force")
	case *ast.AssignExpr:
		c.assignTarget(ctx.scope, ctx.sub, ctx.procFor(), n.LHS, "blocking")
	case *ast.IncDec:
		c.assignTarget(ctx.scope, ctx.sub, ctx.procFor(), n.X, "blocking")
	case *ast.Disable:
		if id, ok := n.Target.(*ast.Ident); ok && ctx.scope != nil {
			if sym := ctx.scope.Lookup(id.Name).Symbol; sym != nil && (sym.Kind == SymVariable || sym.Kind == SymNet || sym.Kind == SymParameter) {
				c.errorf(diag.CodeInvalidStatement, "9.6.2", n.Pos(), "disable names a block or a task, not the %s %q", sym.Kind, id.Name)
			}
		}
	case *ast.ExprStmt:
		if call, ok := n.X.(*ast.Call); ok {
			c.covergroupCall(ctx.scope, call)
			c.untypedPatternArg(call)
			if blocks, _ := c.interprocessCall(ctx.scope, call); blocks && ctx.sub != nil && ctx.sub.kind == "function" && !ctx.spawned {
				c.errorf(diag.CodeInvalidStatement, "15.3, 15.4", n.Pos(), "function %q calls a method that blocks", ctx.sub.name)
			}
		}
		if call, ok := n.X.(*ast.Call); ok && ctx.sub != nil && ctx.sub.kind == "function" && !ctx.spawned && ctx.scope != nil {
			if id, ok := call.Func.(*ast.Ident); ok {
				if sym := ctx.scope.Lookup(id.Name).Symbol; sym != nil && sym.Kind == SymTask {
					c.errorf(diag.CodeInvalidStatement, "13.4", n.Pos(), "function %q calls the task %q, which may block", ctx.sub.name, id.Name)
				}
			}
		}
		if mem := readMemTarget(n); mem != nil {
			c.assignTarget(ctx.scope, ctx.sub, ctx.procFor(), mem, "blocking")
		}
	case *ast.TimedStmt:
		c.timing(ctx, n.Pos())
	case *ast.Wait:
		c.timing(ctx, n.Pos())
	case *ast.WaitFork:
		c.timing(ctx, n.Pos())
	case *ast.WaitOrder:
		c.timing(ctx, n.Pos())
		for _, e := range n.Events {
			c.eventOperand(ctx.scope, e, "wait_order")
		}
	case *ast.EventTrigger:
		c.eventOperand(ctx.scope, n.Event, "event trigger")
	}
	return w
}

// readMemTarget is the memory that n writes, if it is a call of $readmemh or
// $readmemb, which write the one they load (LRM 21.4).
func readMemTarget(n *ast.ExprStmt) ast.Expr {
	if call, ok := n.X.(*ast.Call); ok && len(call.Args) >= 2 {
		if id, ok := call.Func.(*ast.Ident); ok && (id.Name == "$readmemh" || id.Name == "$readmemb") {
			return call.Args[1]
		}
	}
	return nil
}

func (ctx stmtCtx) procFor() *procInfo { return ctx.proc }

func (c *checker) timing(ctx stmtCtx, at ast.Position) {
	if ctx.sub != nil && ctx.sub.kind == "function" && !ctx.spawned {
		c.errorf(diag.CodeTimingInFunction, "13.4", at, "function %q cannot contain a delay, event control or wait", ctx.sub.name)
	}
}

func (c *checker) checkReturn(ctx stmtCtx, n *ast.Return) {
	if ctx.randSeq {
		return // leaves the production, and may give its value
	}
	if ctx.forks > 0 {
		c.errorf(diag.CodeInvalidStatement, "9.3.2", n.Pos(), "return cannot leave a fork ... join block")
	}
	switch {
	case ctx.sub == nil:
		c.errorf(diag.CodeReturnOutsideSubroutine, "12.8", n.Pos(), "return is not inside a function or task")
	case n.Value != nil && !ctx.sub.returns:
		c.errorf(diag.CodeReturnValueInVoid, "13.4.1", n.Pos(), "%s %q does not return a value", ctx.sub.kind, ctx.sub.name)
	case n.Value == nil && ctx.sub.returns:
		c.errorf(diag.CodeMissingReturnValue, "13.4.1", n.Pos(), "function %q must return a value", ctx.sub.name)
	}
}

// target is one variable or net an assignment writes.
type target struct {
	sym   *Symbol
	whole bool
	hier  bool // reached through a hierarchical or scoped name
	// astray is set if the name may begin at another scope than the one that sym
	// was found from (see startsHere), so nothing is known of what it writes.
	astray bool
	// elsewhere is set if the name may not end at sym, an instance or a design
	// element, but at something in it or in another place (see endsAt).
	elsewhere bool
	// part is the element of a concatenation that names sym, or nil if it is all
	// of the target.
	part ast.Expr
}

// lvalues finds what an assignment target writes. ok is false if the
// expression cannot be assigned to at all.
func (c *checker) lvalues(s *Scope, e ast.Expr, whole bool) (ts []target, ok bool) {
	switch e := e.(type) {
	case *ast.Ident:
		if strings.HasPrefix(e.Name, "$") {
			return nil, false
		}
		if sym := s.valueAt(e.Name, e.Pos(), e); sym != nil {
			return []target{{sym: sym, whole: whole}}, true
		}
		return nil, true // undeclared: reported when the name is bound
	case *ast.Paren:
		return c.lvalues(s, e.X, whole)
	case *ast.Index:
		// "mem[a]" writes the longest static prefix, "mem" (LRM 11.5.3): with
		// an index that is not constant, it may be any element. The prefix
		// ends at the first such select from the variable, so the select
		// next to the variable decides ("mem[a][3:0]" is any element too).
		return c.lvalues(s, e.X, whole && (isSelect(e.X) || !c.staticIndex(s, e.Index)))
	case *ast.RangeSelect:
		return c.lvalues(s, e.X, whole && (isSelect(e.X) || !(c.staticIndex(s, e.Left) && c.staticIndex(s, e.Right))))
	case *ast.WithRange:
		return c.lvalues(s, e.X, false)
	case *ast.MemberSelect:
		switch e.X.(type) {
		case *ast.This, *ast.Super:
			return nil, true // a member of the object: not tracked here
		}
		if path, isPath := dottedPath(e); isPath && !c.ofResult(s, path[0]) {
			if first := s.Lookup(path[0]).Symbol; first == nil || !isValueKind(first.Kind) {
				if sym, rest := s.LookupPath(path); sym != nil {
					return []target{{sym: sym, hier: true, astray: !c.startsHere(s, path[0]), elsewhere: len(rest) > 0 || !c.endsAt(s, path, sym)}}, true
				}
				return nil, true
			}
		}
		if id := selectBase(e.X); id != nil {
			if sym := s.Lookup(id.Name).Symbol; sym != nil && !isValueKind(sym.Kind) && !c.ofResult(s, id.Name) {
				// "u[1].x" or "g[2].v": a hierarchical name through an
				// element of an instance or block array (LRM 23.6).
				return nil, true
			}
		}
		if indexedBlock(s, e.X) {
			return nil, true // "m.g[2].v" too
		}
		return c.lvalues(s, e.X, whole && isSelect(e.X))
	case *ast.ScopedName:
		if path, isPath := scopedPath(e); isPath {
			if sym := s.LookupQualifiedAt(path, e.Pos()).Symbol; sym != nil {
				return []target{{sym: sym, hier: true}}, true
			}
		}
		return nil, true
	case *ast.Concat:
		for _, el := range e.Elems {
			sub, ok := c.lvalues(s, el, whole)
			if !ok {
				return nil, false
			}
			for i := range sub {
				if sub[i].part == nil {
					sub[i].part = el
				}
			}
			ts = append(ts, sub...)
		}
		return ts, true
	case *ast.AssignPattern, *ast.Streaming:
		return nil, true
	case *ast.This, *ast.Super:
		return nil, false
	case *ast.BadExpr:
		return nil, true
	}
	return nil, false
}

// indexedBlock reports whether e goes through an iteration of a generate loop or an
// element of an instance array that a hierarchical name reaches, "m.g[0]" or
// "m.g[0].h".
func indexedBlock(s *Scope, e ast.Expr) bool {
	for {
		switch x := e.(type) {
		case *ast.MemberSelect:
			e = x.X
		case *ast.Index:
			if path, ok := dottedPath(x.X); ok {
				if first := s.Lookup(path[0]).Symbol; first != nil && isValueKind(first.Kind) {
					return false
				}
				sym, rest := s.LookupPath(path)
				return sym != nil && (sym.Kind == SymGenerateBlock || sym.Kind == SymInstance) && len(rest) == 0
			}
			e = x.X
		default:
			return false
		}
	}
}

// staticSelect reports whether a select's index is a constant expression
// (LRM 11.2.1) by the names in it: parameters, enum members and genvars, so a
// select by it is part of the longest static prefix (LRM 11.5.3). A missing
// index counts as constant, as there is nothing more to report.
//
// The variable of a for or foreach loop counts too. slang unrolls a loop with
// constant bounds and finds the elements each iteration writes; taking the
// loop's writes as parts, which are not compared with other parts, keeps
// "for (i = 0; i < 2; i++) m[i] <= d;" beside "m[3] <= d;" in another
// always_ff from being reported, while "m[a]" (any element) still is.
func staticSelect(s *Scope, e ast.Expr) bool {
	static := true
	ast.Inspect(e, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.Ident:
			if sym := s.Lookup(n.Name).Symbol; sym != nil {
				switch sym.Kind {
				case SymParameter, SymEnumMember, SymGenvar, SymTypeParam, SymTypedef, SymLoopVar:
				default:
					if !loopVariable(sym) {
						static = false
					}
				}
			}
		case *ast.ScopedName:
			return false // "pkg::P": a package's or class's constant
		case *ast.Call:
			id, ok := n.Func.(*ast.Ident)
			if !ok || !strings.HasPrefix(id.Name, "$") {
				static = false
			} else if typeQueries[id.Name] {
				return false // "$bits(v)" is constant whatever v is (LRM 20.6)
			}
		}
		return static
	})
	return static
}

// isSelect reports whether e selects from something else, an element, part or
// member, rather than naming a variable.
func isSelect(e ast.Expr) bool {
	for {
		p, ok := e.(*ast.Paren)
		if !ok {
			break
		}
		e = p.X
	}
	switch e.(type) {
	case *ast.Index, *ast.RangeSelect, *ast.MemberSelect:
		return true
	}
	return false
}

// loopVariable reports whether sym is declared in a for loop's header.
func loopVariable(sym *Symbol) bool {
	if sym.Scope == nil {
		return false
	}
	_, loop := sym.Scope.Node.(*ast.For)
	return loop
}

// selectBase is the identifier under a chain of element, range and member
// selects ("u" in "u[1].x[2]"), or nil.
func selectBase(e ast.Expr) *ast.Ident {
	for i := 0; i < 1000; i++ {
		switch x := e.(type) {
		case *ast.Ident:
			return x
		case *ast.Index:
			e = x.X
		case *ast.RangeSelect:
			e = x.X
		case *ast.MemberSelect:
			e = x.X
		default:
			return nil
		}
	}
	return nil
}

// isNetSymbol reports whether the symbol is a net (as opposed to a variable).
func isNetSymbol(sym *Symbol) bool {
	switch sym.Kind {
	case SymNet:
		return true
	case SymVariable:
		// "rsumnet b;" declares a net whose data type is user-defined (LRM
		// 6.6.7): several drivers are resolved, not an error.
		if v, ok := sym.Decl.(*ast.Variable); ok && v.NetType == "" {
			return namesNettype(sym.Scope, &v.Type)
		}
	case SymPort:
		p := sym.Port
		if p == nil {
			return false
		}
		if v, ok := sym.Redeclared.(*ast.Variable); ok {
			return isNet(v.NetType, v.Type.Name) // "output q; reg q;" makes q a variable
		}
		if p.Direction == ast.DirInout {
			return true
		}
		if p.Var {
			return false
		}
		return p.Type.Name == "" || isNet(p.NetType, p.Type.Name) || p.NetType == "" && namesNettype(sym.Scope, &p.Type)
	}
	return false
}

// namesNettype reports whether name, seen from s, is a user-defined nettype
// (LRM 6.6.7).
func namesNettype(s *Scope, t *ast.Type) bool {
	if s == nil || !namesUserType(t) {
		return false
	}
	sym := s.Lookup(t.Name).Symbol
	return sym != nil && sym.Kind == SymNettype
}

// aggregateMember reports whether m, as bound in s, names a member of a struct
// or union: "s.rand_mode" is then that member, not the built-in method of a
// random variable that the name otherwise means (LRM 7.2, 18.8).
func (c *checker) aggregateMember(s *Scope, m *ast.MemberSelect) bool {
	if s == nil {
		return false
	}
	x, ds := c.m.Query(s, m.X)
	if len(ds) > 0 || x == nil {
		return false
	}
	var members []Member
	switch t := Resolve(x.Type()).(type) {
	case *Struct:
		members = t.Members
	case *Union:
		members = t.Members
	}
	for _, f := range members {
		if ident.Same(f.Name, m.Member) {
			return true
		}
	}
	return false
}

// RefusesTarget reports whether checking the source has an error for an assignment in s
// to lhs, a dotted name, because it is of a block or subroutine, whatever it goes on
// to: what an elaborated design has to say of the same name is then no news.
func (m *Model) RefusesTarget(s *Scope, lhs ast.Expr) bool {
	path, ok := dottedPath(unparen(lhs))
	if !ok || len(path) < 2 {
		return false
	}
	sym, _ := s.LookupPath(path)
	if sym == nil {
		return false
	}
	switch sym.Kind {
	case SymFunction:
		if sym.Child == nil || sym.Child.around(s) {
			return false // its return value
		}
	case SymBlock, SymGenerateBlock, SymTask:
	default:
		return false
	}
	return (&checker{m: m}).startsHere(s, path[0])
}

// assignTarget checks the target of one assignment. kind is "blocking",
// "nonblocking", "continuous" or "force"; proc is the process (nil inside a
// subroutine, whose writes are not attributed to a process).
func (c *checker) assignTarget(s *Scope, sub *subInfo, proc *procInfo, lhs ast.Expr, kind string) {
	if lhs == nil || s == nil {
		return
	}
	if m, isMember := unparen(lhs).(*ast.MemberSelect); isMember && m.Member == "triggered" {
		if x, ds := c.m.Query(s, m.X); len(ds) == 0 && x != nil && x.Type() == Event {
			c.errorf(diag.CodeAssignToConstant, "15.5.3", lhs.Pos(), "\"triggered\" is a property of an event and cannot be assigned")
			return
		}
	}
	c.m.modportWrite(&c.set, s, lhs)
	ts, ok := c.lvalues(s, lhs, true)
	if !ok {
		c.errorf(diag.CodeInvalidLValue, "10.4", lhs.Pos(), "this expression cannot be assigned to")
		return
	}
	for _, t := range ts {
		if t.astray {
			continue
		}
		sym := t.sym
		switch sym.Kind {
		case SymArg:
			if a, isArg := sym.Decl.(*ast.Arg); isArg && inheritedArg(sym.Scope, a).Const {
				c.errorf(diag.CodeAssignToConstant, "13.5.2", lhs.Pos(), "%q is a const ref argument and cannot be assigned", sym.Name)
				continue
			}
		case SymLoopVar:
			if _, bare := unparen(lhs).(*ast.Ident); !bare {
				continue // a member of an object the variable holds
			}
			c.errorf(diag.CodeAssignToConstant, "12.7.3", lhs.Pos(), "foreach variable %q is read only", sym.Name)
			continue
		case SymParameter, SymEnumMember, SymTypeParam:
			c.errorf(diag.CodeAssignToConstant, "6.20", lhs.Pos(), "%s %q is a constant", sym.Kind, sym.Name)
			continue
		case SymGenvar:
			c.errorf(diag.CodeAssignToConstant, "27.4", lhs.Pos(), "genvar %q cannot be assigned outside a generate loop header", sym.Name)
			continue
		case SymFunction:
			if sub != nil && sub.sym == sym {
				continue // "f = value;" sets a function's return value
			}
			c.errorf(diag.CodeInvalidLValue, "13.4.1", lhs.Pos(), "function %q cannot be assigned to", sym.Name)
			continue
		case SymCovergroup:
			if sym.Scope != nil && sym.Scope.Kind == ScopeClass {
				// A covergroup declared in a class also declares a variable
				// of its type, which the class's constructor makes by
				// assigning it "new" and nothing else may assign (LRM 19.4).
				if sub == nil || sub.name != "new" || sub.sym == nil || sub.sym.Scope != sym.Scope {
					c.errorf(diag.CodeInvalidLValue, "19.4", lhs.Pos(), "embedded covergroup %q can only be assigned in the constructor of its class", sym.Name)
				}
				continue
			}
			c.errorf(diag.CodeInvalidLValue, "10.4", lhs.Pos(), "%s %q cannot be assigned to", sym.Kind, sym.Name)
			continue
		case SymInstance, SymModule, SymProgram, SymInterface:
			if t.elsewhere {
				// "u.x = v": the name of an instance, of the nested module u
				// or one further up (LRM 23.4, 23.8), or of a top. Elaboration knows which
				// there is, and says if it has no x.
				continue
			}
			if _, bare := lhs.(*ast.Ident); !bare && !t.hier && sym.Kind == SymInstance {
				// "u[0] = v": CheckNames reports the name of an instance of a
				// module (LRM 23.6), and the missing module of any other.
				if def, ok := c.m.comp.Lookup(sym.Target); !ok || def.Kind == DefModule {
					continue
				}
			}
			c.errorf(diag.CodeInvalidLValue, "10.4", lhs.Pos(), "%s %q cannot be assigned to", sym.Kind, sym.Name)
			continue
		case SymTask, SymClass, SymTypedef, SymBlock,
			SymGenerateBlock, SymModport, SymProperty, SymSequence, SymLet, SymNettype, SymClocking, SymUDP:
			c.errorf(diag.CodeInvalidLValue, "10.4", lhs.Pos(), "%s %q cannot be assigned to", sym.Kind, sym.Name)
			continue
		}
		if v, isVar := sym.Decl.(*ast.Variable); isVar && v.Const && sym.Scope != nil && sym.Scope.Kind != ScopeClass && kind != "force" {
			c.errorf(diag.CodeAssignToConstant, "6.20.6", lhs.Pos(), "%q is declared const and cannot be assigned", sym.Name)
			continue
		}
		if v, isVar := sym.Decl.(*ast.Variable); isVar && kind == "continuous" && v.Type.Name == "chandle" {
			c.errorf(diag.CodeInvalidLValue, "6.14", lhs.Pos(), "a chandle cannot be driven by a continuous assignment")
			continue
		}
		if t.hier {
			continue
		}
		if sym.Kind == SymPort {
			if p := sym.Port; p != nil && p.Direction == ast.DirInput && sym.Scope.Kind != ScopeSubroutine {
				// An input net driven from inside is coerced to inout, with a
				// warning; an input variable cannot be (LRM 23.3.3).
				if kind == "continuous" && inputIsNet(sym) {
					c.set.Add(diag.Diagnostic{Code: diag.CodeAssignToInput, Clause: "23.3.3", Severity: diag.Warning, Range: lhs.Pos(),
						Message: fmt.Sprintf("input port %q is assigned inside its module, which makes it an inout", sym.Name)})
				} else {
					c.errorf(diag.CodeAssignToInput, "23.3.3", lhs.Pos(), "input port %q cannot be assigned inside its module", sym.Name)
				}
				continue
			}
		}
		net := isNetSymbol(sym)
		if net && (kind == "blocking" || kind == "nonblocking") {
			c.errorf(diag.CodeProceduralNet, "10.4", lhs.Pos(), "net %q cannot be assigned in a procedural statement; declare it as a variable", sym.Name)
			continue
		}
	}
}

// ofResult reports whether a name in s that begins with name and goes on with a
// member is one of the result of the function around s (LRM 13.4.1).
func (c *checker) ofResult(s *Scope, name string) bool {
	sym := s.Lookup(name).Symbol
	if sym == nil || sym.Kind != SymFunction || sym.Child == nil || !inScope(s, sym.Child) {
		return false
	}
	fn, ok := sym.Decl.(*ast.Function)
	if !ok {
		return false
	}
	t, _ := c.m.ResolveType(sym.Child, &fn.ReturnType)
	for depth := 0; depth < maxDepth; depth++ {
		switch u := Resolve(t).(type) {
		case *Struct, *Union:
			return true
		case *PackedArray:
			t = u.Elem
		case *UnpackedArray:
			t = u.Elem
		default:
			return false
		}
	}
	return false
}

// partPath is the path of the part of t.sym that lhs writes as t, or nil for a
// write of the whole, and the expression with its selects.
func (c *checker) partPath(s *Scope, lhs ast.Expr, t target) (path []step, part ast.Expr) {
	if t.whole {
		return nil, nil
	}
	if _, ok := unparen(lhs).(*ast.Concat); ok && t.part != nil {
		lhs = t.part
	}
	return c.writePath(s, lhs), lhs
}

// ownsDrivers reports whether writes to the symbol are tracked for the driver
// rules: variables of design elements and packages, not class members or
// locals of subroutines.
func (c *checker) ownsDrivers(sym *Symbol) bool {
	if sym.Kind != SymVariable && sym.Kind != SymPort && !(sym.Kind == SymNet && isUwire(sym)) {
		return false
	}
	for s := sym.Scope; s != nil; s = s.Parent {
		switch s.Kind {
		case ScopeClass, ScopeSubroutine:
			return false
		}
	}
	return true
}

// portDrivers records what each output or inout port connection of an
// instantiation drives: like a continuous assignment, it may be the only
// driver of a variable (LRM 6.5, 23.3.3). Each connection is its own driver,
// so a variable on the outputs of two instances has two. A ".*" connection
// drives the signals of the ports' names (see wildcardDrivers).
func (c *checker) portDrivers(s *Scope, n *ast.Instantiation) {
	def, ok := c.m.NestedDefinition(s, n.ModuleType)
	if !ok {
		def, ok = c.m.comp.Lookup(n.ModuleType)
	}
	if !ok || def.Kind != DefModule && def.Kind != DefInterface && def.Kind != DefProgram {
		return
	}
	ds, ok := c.m.DefinitionScope(def)
	cont, isCont := def.Decl.(*ast.Container)
	if !ok || !isCont {
		return
	}
	head := c.m.headerOf(ds, cont)
	for i := range n.Instances {
		inst := &n.Instances[i]
		var wildcard *ast.PortConnection
		named := map[string]bool{}
		for k := range inst.Connections {
			conn := &inst.Connections[k]
			if conn.Wildcard {
				wildcard = conn
				continue
			}
			named[canonName(conn.Name)] = true
			if conn.Edge != "" {
				continue
			}
			name := conn.Name
			if name == "" {
				p, ok := orderedPort(head, k)
				if !ok {
					continue
				}
				name = p.Name
			}
			sym, ok := ds.Own(name)
			if !ok || sym.Kind != SymPort || sym.Port == nil {
				continue
			}
			if d := sym.Port.Direction; d != ast.DirOutput && d != ast.DirInout {
				if d == ast.DirInput {
					c.calledIn(s, conn.ConnExpr) // LRM 23.3.3.2
				}
				continue
			}
			e := conn.ConnExpr
			if conn.Implicit {
				id := &ast.Ident{Name: name}
				id.SetPos(conn.Position)
				e = id
			}
			if e != nil {
				c.recordDriver(s, &procInfo{"port", conn, s}, e)
			}
		}
		if wildcard != nil {
			c.wildcardDrivers(s, ds, head, wildcard, named)
		}
	}
}

// orderedPort is the port that the connection at place k of an ordered list is
// to: a null port has a place in the list too (LRM 23.2.2.1, 23.3.2.1).
func orderedPort(h Header, k int) (*ast.Port, bool) {
	i := k
	for _, null := range h.NullPorts {
		if null == k {
			return nil, false
		}
		if null < k {
			i--
		}
	}
	if i >= len(h.Ports) {
		return nil, false
	}
	return &h.Ports[i], true
}

// wildcardDrivers records what ".*" connects to the output and inout ports
// not connected by name: the signal of the port's name, as ".name" would
// (LRM 23.3.2.4).
func (c *checker) wildcardDrivers(s, ds *Scope, h Header, conn *ast.PortConnection, named map[string]bool) {
	for k := range h.Ports {
		name := h.Ports[k].Name
		if name == "" || named[canonName(name)] || s.Lookup(name).Symbol == nil {
			continue
		}
		sym, ok := ds.Own(name)
		if !ok || sym.Kind != SymPort || sym.Port == nil {
			continue
		}
		if d := sym.Port.Direction; d != ast.DirOutput && d != ast.DirInout {
			continue
		}
		id := &ast.Ident{Name: name}
		id.SetPos(conn.Position)
		c.recordDriver(s, &procInfo{"port", conn, s}, id)
	}
}

// recordDriver records the variables lhs writes as written by proc, for the
// driver rules, as assignTarget does for an assignment it has checked.
func (c *checker) recordDriver(s *Scope, proc *procInfo, lhs ast.Expr) {
	ts, ok := c.lvalues(s, lhs, true)
	if !ok {
		return
	}
	for _, t := range ts {
		if !t.hier {
			c.recordWrite(t, proc, lhs.Pos(), s, s, lhs, false, nil)
		}
	}
}

// recordWrite records the write t, by lhs in scope in, by proc at position at in
// scope s. shared is set for a static function's own variable, which every call
// writes.
func (c *checker) recordWrite(t target, proc *procInfo, at ast.Position, s, in *Scope, lhs ast.Expr, shared bool, via *calledFunction) {
	sym := t.sym
	if !shared && (isNetSymbol(sym) && !isUwire(sym) || !c.ownsDrivers(sym)) {
		return
	}
	if sym.Kind == SymPort && sym.Port != nil && sym.Port.Direction == ast.DirInput {
		return // reported, if at all, as an input driven from inside
	}
	if _, seen := c.writes[sym]; !seen {
		c.order = append(c.order, sym)
	}
	spans := maxVariableSpans
	c.evals, c.spans = newWork(&c.shared), &spans
	path, part := c.partPath(in, lhs, t)
	c.writes[sym] = append(c.writes[sym], write{kind: proc.kind, proc: proc.node, whole: t.whole, path: path, open: isOpen(path), part: part, at: at, scope: s, in: in, lhs: lhs, home: proc.s, via: via})
}

func exclusiveKind(kind string) bool {
	return kind == "always_comb" || kind == "always_latch" || kind == "always_ff"
}

func before(a, b ast.Position) bool {
	return a.Line < b.Line || (a.Line == b.Line && a.Character < b.Character)
}

// drivers reports the drivers in f, whose unit scope is us, that the LRM does not
// allow together wherever they are (LRM 6.5, 9.2.2.2, 9.2.2.4); the others are for
// elaboration to find (see drivers.go).
func (c *checker) drivers(us *Scope, f *ast.File) {
	report := func(el *elementDrivers) {
		for _, x := range el.found {
			c.set.Add(x.diagnostic(x.sym))
		}
	}
	for _, d := range f.Decls {
		s, ok := c.m.ScopeOf(d)
		if ok && s.Def != nil {
			report(c.m.elementDrivers(s.Def, s))
		}
	}
	// What is written outside every design element, which is no place for it.
	loose := slices.DeleteFunc(slices.Clone(f.Decls), func(d ast.Decl) bool {
		switch d.(type) {
		case *ast.Initial, *ast.Final, *ast.Always, *ast.ContinuousAssign, *ast.Instantiation:
			return false
		}
		return true
	})
	if len(loose) > 0 {
		report(c.m.findDrivers(us, loose))
	}
}

func (cf conflict) diagnostic(sym *Symbol) diag.Diagnostic {
	other := "the other driver"
	if cf.early.write == cf.late.write {
		other = "the other driver is this one in another instance or generate block"
	}
	clause := driverClause(sym, cf.early.kind, cf.late.kind)
	what, advice := fmt.Sprintf("%s %q", driverNoun(sym), sym.Name), ""
	if fn := functionOf(sym); fn != nil {
		// What the process writes is not to be seen where it is reported: it only
		// calls the function.
		clause += ", 13.4.2"
		v, _ := sym.Decl.(*ast.Variable)
		switch {
		case sym.Kind == SymArg:
			what = fmt.Sprintf("argument %q of static function %q, which every call shares,", sym.Name, fn.Name)
		case v == nil:
			what = fmt.Sprintf("the result of static function %q, which every call shares,", fn.Name)
		case v.IsStatic:
			what = fmt.Sprintf("static variable %q of function %q, which every call shares,", sym.Name, fn.Name)
		default:
			what = fmt.Sprintf("variable %q of static function %q, which every call shares,", sym.Name, fn.Name)
		}
		if v == nil || !v.IsStatic {
			advice = "; declare the function automatic to give each call its own"
		}
	}
	by := fmt.Sprintf("%s and by %s", describeDriver(cf.early.kind), describeDriver(cf.late.kind))
	if cf.early.proc == cf.late.proc {
		kind := strings.TrimPrefix(strings.TrimPrefix(describeDriver(cf.late.kind), "an "), "a ")
		by = fmt.Sprintf("the same %s in two generate iterations or instances", kind)
	}
	return diag.Diagnostic{
		Code: diag.CodeMultipleDrivers, Clause: clause,
		Severity: diag.Error,
		Range:    cf.late.at,
		Message:  fmt.Sprintf("%s is driven by %s%s", what, by, advice),
		Related:  []diag.Related{{Range: cf.early.at, Message: other}},
	}
}

// driverClause is the clause on drivers, with those of the kinds of driver
// that conflict.
func driverClause(sym *Symbol, early, late string) string {
	if isUwire(sym) {
		return "6.5, 6.6.2"
	}
	clauses := []string{"6.5"}
	for _, kind := range []string{late, early} {
		c := ""
		switch kind {
		case "continuous":
			c = "10.3.2"
		case "port":
			c = "23.3.3.2"
		case "always_comb":
			c = "9.2.2.2"
		case "always_latch":
			c = "9.2.2.3"
		case "always_ff":
			c = "9.2.2.4"
		}
		if c != "" && !slices.Contains(clauses, c) {
			clauses = append(clauses, c)
		}
	}
	return strings.Join(clauses, ", ")
}

func describeDriver(kind string) string {
	switch kind {
	case "continuous", "call":
		return "a continuous assignment"
	case "port":
		return "an output port connection"
	}
	return kind
}

// isUwire reports whether sym is a uwire net, which like a variable may have
// only one driver (LRM 6.6.2).
func isUwire(sym *Symbol) bool {
	if v, ok := sym.Redeclared.(*ast.Variable); ok {
		return v.NetType == "uwire" || v.Type.Name == "uwire"
	}
	switch d := sym.Decl.(type) {
	case *ast.Variable:
		return d.NetType == "uwire" || d.Type.Name == "uwire"
	case *ast.Port:
		if p := sym.Port; p != nil {
			return p.NetType == "uwire" || p.Type.Name == "uwire"
		}
	}
	return false
}

// driverNoun names what a multiple-drivers finding is about.
func driverNoun(sym *Symbol) string {
	if isUwire(sym) {
		return "uwire net"
	}
	return "variable"
}

// inputIsNet reports whether the input port sym is a net, which it is unless
// declared a variable: with no port kind written, an input is of the default
// net type whatever its data type (LRM 23.2.2.3).
func inputIsNet(sym *Symbol) bool {
	if v, ok := sym.Redeclared.(*ast.Variable); ok {
		return isNet(v.NetType, v.Type.Name)
	}
	return sym.Port != nil && !sym.Port.Var
}

// nonblockingTarget reports a nonblocking assignment to an element of a
// dynamic array, queue or associative array, or to an automatic variable
// (LRM 10.4.2): either may no longer exist when the update is made.
func (c *checker) nonblockingTarget(s *Scope, lhs ast.Expr) {
	if s == nil {
		return
	}
	for e := lhs; e != nil; {
		switch x := e.(type) {
		case *ast.Paren:
			e = x.X
		case *ast.MemberSelect:
			if b, _ := c.m.Query(s, x.X); b != nil {
				if _, handle := Resolve(b.Type()).(*Class); handle {
					return // a property of an object, which outlives any call
				}
			}
			e = x.X
		case *ast.RangeSelect:
			e = x.X
		case *ast.Index:
			if b, _ := c.m.Query(s, x.X); b != nil {
				switch Resolve(b.Type()).(type) {
				case *DynamicArray, *Queue, *AssocArray:
					c.errorf(diag.CodeInvalidLValue, "10.4.2", lhs.Pos(), "a nonblocking assignment cannot write an element of a dynamically sized array")
					return
				}
			}
			e = x.X
		case *ast.Ident:
			// An automatic variable may be gone by the time the update is
			// made (LRM 10.4.2, 13.3.2).
			if sym := s.Lookup(x.Name).Symbol; sym != nil && automaticSymbol(sym) {
				c.errorf(diag.CodeInvalidLValue, "10.4.2", lhs.Pos(), "a nonblocking assignment cannot write the automatic variable %q", x.Name)
			}
			return
		default:
			return
		}
	}
}

// subroutineDecls checks the variables a subroutine declares before its
// statements.
func (c *checker) subroutineDecls(s *Scope, decls []ast.Decl) {
	for _, d := range decls {
		if v, ok := d.(*ast.Variable); ok {
			c.checkPatternInit(s, v)
			c.staticInitializer(s, v)
			if isStream(v.InitialExpr) {
				c.whereWritten(func(c *checker) { c.streamValue(s, v, Reached) })
			}
		}
	}
}

// staticInitializer reports a static variable whose initializer reads an
// automatic one (LRM 6.21): the static one is initialized once, before any
// call or loop iteration makes the automatic one exist. A variable declared
// in a procedural block takes the lifetime of what encloses it unless it is
// declared "automatic" or "static", so "for (integer i ...) begin logic x =
// f[i];" in an always block reads the loop's automatic i from a static x.
func (c *checker) staticInitializer(s *Scope, v *ast.Variable) {
	if s == nil || v.InitialExpr == nil || v.Automatic || !v.IsStatic && defaultAutomatic(s) {
		return
	}
	if sym := s.Lookup(v.Name).Symbol; sym != nil && sym.Decl == ast.Node(v) && loopVariable(sym) {
		return // "for (int j = i + 1; ...)": a loop's variables are automatic (LRM 12.7.1)
	}
	ast.Inspect(v.InitialExpr, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.ScopedName:
			return false
		case *ast.MemberSelect:
			ast.Inspect(n.X, func(x ast.Node) bool { c.automaticRead(s, v, x); return true })
			return false
		case *ast.Call:
			for _, a := range n.Args {
				ast.Inspect(a, func(x ast.Node) bool { c.automaticRead(s, v, x); return true })
			}
			return false
		}
		c.automaticRead(s, v, n)
		return true
	})
}

func (c *checker) automaticRead(s *Scope, v *ast.Variable, n ast.Node) {
	id, ok := n.(*ast.Ident)
	if !ok {
		return
	}
	if sym := s.Lookup(id.Name).Symbol; sym != nil && automaticSymbol(sym) {
		c.errorf(diag.CodeInvalidStatement, "6.21", id.Pos(), "the initializer of static variable %q cannot read automatic %q", v.Name, id.Name)
	}
}

// automaticSymbol reports whether sym is an automatic variable: a loop's
// variable (LRM 12.7.1, 12.7.3), one declared "automatic", or an argument or
// variable of an automatic subroutine or block, by default lifetime (LRM 6.21).
// A "ref static" argument is not one: it can be given only what has a static
// lifetime, so it may be used where an automatic variable may not (LRM 13.5.2).
func automaticSymbol(sym *Symbol) bool {
	switch sym.Kind {
	case SymLoopVar:
		return true
	case SymArg:
		if a, ok := sym.Decl.(*ast.Arg); ok && inheritedArg(sym.Scope, a).Static {
			return false
		}
		return sym.Scope != nil && sym.Scope.Kind == ScopeSubroutine && defaultAutomatic(sym.Scope)
	case SymVariable:
	default:
		return false
	}
	if loopVariable(sym) {
		return true
	}
	v, ok := sym.Decl.(*ast.Variable)
	switch {
	case !ok || sym.Scope == nil || v.IsStatic:
		return false
	case v.Automatic:
		return true
	}
	switch sym.Scope.Kind {
	case ScopeSubroutine, ScopeBlock:
		return defaultAutomatic(sym.Scope)
	}
	return false // a variable of a module, package or class is static
}

// defaultAutomatic reports whether a variable declared in scope s without a
// lifetime is automatic: in a subroutine that is, or in a class method, or in
// the subroutines and procedural blocks of a module, interface, program or package
// declared automatic (LRM 6.21, 8.6, 13.4.2).
func defaultAutomatic(s *Scope) bool {
	for ; s != nil; s = s.Parent {
		switch n := s.Node.(type) {
		case *ast.Function:
			if n.Lifetime != "" {
				return n.Lifetime == "automatic"
			}
			if s.Parent != nil && s.Parent.Kind == ScopeClass || n.Scope != "" {
				return true // a class method (LRM 8.6)
			}
		case *ast.Task:
			if n.Lifetime != "" {
				return n.Lifetime == "automatic"
			}
			if s.Parent != nil && s.Parent.Kind == ScopeClass || n.Scope != "" {
				return true
			}
		case *ast.Container:
			return n.Lifetime == "automatic"
		case *ast.Package:
			return n.Lifetime == "automatic"
		}
		switch s.Kind {
		case ScopeClass:
			return true
		case ScopePackage, ScopeUnit:
			return false
		}
	}
	return false
}

// checkPattern12 checks a "matches" pattern against the type it is matched
// with: a tagged pattern names a member of the tagged union, and a struct
// pattern has an item for every member (LRM 12.6).
func (c *checker) checkPattern12(t Type, p ast.Expr) {
	switch pat := p.(type) {
	case *ast.PatternTagged:
		u, ok := Resolve(t).(*Union)
		if !ok || !u.Tagged {
			return
		}
		for _, m := range u.Members {
			if ident.Same(m.Name, pat.Member) {
				return
			}
		}
		c.errorf(diag.CodeInvalidExpression, "12.6", pat.Pos(), "%q is not a member of the tagged union", pat.Member)
	case *ast.PatternStruct:
		st, ok := Resolve(t).(*Struct)
		if !ok {
			return
		}
		positional := true
		for _, n := range pat.Names {
			if n != "" {
				positional = false
			}
		}
		if positional && len(pat.Items) != len(st.Members) {
			c.errorf(diag.CodeInvalidExpression, "12.6", pat.Pos(), "the pattern has %d item(s), but the struct has %d members", len(pat.Items), len(st.Members))
		}
	}
}

// endLabelPos is the span of the end label of b, "a" of "end : a": the last
// characters of the block. A block whose span ends elsewhere gives its own.
func endLabelPos(b *ast.Block) ast.Position {
	at := b.Pos()
	n := len(utf16.Encode([]rune(b.EndLabel)))
	if at.EndLine < at.Line || at.EndCharacter < n || b.EndLabel == "" {
		return at
	}
	return ast.Position{File: at.File, Line: at.EndLine, Character: at.EndCharacter - n, EndLine: at.EndLine, EndCharacter: at.EndCharacter, Expansion: at.Expansion}
}
