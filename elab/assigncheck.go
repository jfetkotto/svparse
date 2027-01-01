package elab

import (
	"fmt"
	"runtime"
	"slices"
	"strings"
	"sync"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
	"github.com/jfetkotto/svparse/v2/internal/ident"
	"github.com/jfetkotto/svparse/v2/sema"
)

// checkAssignments reports an assignment (continuous, procedural or an
// initializer) whose right side cannot be assigned to its left, or can only
// with a cast (LRM 6.22.3, 6.22.4, 7.6), and checks what surrounds it:
// comparisons between incompatible types, tagged-union members, member
// selects, hierarchical names and the direction of part-selects. Sizes and element types depend on parameters, and a
// generate branch may be there only for some of their values, so this is
// decided per elaborated node and not when the module is first read.
//
// It reports nothing it is not sure of: a side whose type the binder cannot
// work out, and a right side that takes its type from its target (a pattern,
// "new", a concatenation into an unpacked array, a streaming concatenation),
// are left alone.
func (e *elaborator) checkAssignments(d *Design) {
	sp := &specs{}
	e.checkNodes(d, sp)
	e.checkIgnored(func(x ignored, inst *sema.Instance, open bool) (ds []diag.Diagnostic) {
		c := &assignChecker{e: e, inst: inst, body: &ds, ignored: &x}
		if open {
			c.specs = sp // those it names whatever its parameters are
		}
		for _, item := range x.items() {
			c.walk(x.scope, item)
		}
		c.checkSizes()
		return ds
	})
	e.checkOutsideDesign(sp)
	e.checkSpecializations(sp)
	e.checkUnspecialized(sp)
}

// nodeCheck is what checking one node found, kept until every node is checked
// and then taken in the order the walk met the nodes.
type nodeCheck struct {
	n        *Node
	key      string
	replayed bool // its findings came from the last elaboration
	diags    []diag.Diagnostic
	specs    specs
	upward   bool // it read a hierarchical name, so others of its key are checked too
}

// checkNodes checks the body of each node with a distinct specialization key,
// once, on a pool of goroutines: each binds with an Instance of its own on the
// shared model (sema/concurrent.go) and keeps what it finds to itself. Which
// nodes are checked is what checking them in turn decides: the first of a key,
// and the next one while those before it read a hierarchical name (their
// findings may depend on where they are). So the nodes of each key are taken
// in rounds, and what was found is merged in walk order, the same as checking
// them one after another.
func (e *elaborator) checkNodes(d *Design, sp *specs) {
	// The walk notes every node with a body, in order, and the nodes of each
	// key; a nodeCheck is made only for one that is checked or replayed, most
	// nodes sharing the findings of the first of their key.
	var seq []*Node
	var all []int // the unkeyed ones
	byKey := map[string][]int{}
	var keys []string
	var keyer Keyer
	d.Walk(func(n *Node) bool {
		if e.cancelled() {
			return false
		}
		if n.Scope == nil || n.Env == nil {
			return true
		}
		i := len(seq)
		seq = append(seq, n)
		key := keyer.Key(n)
		if key == "" {
			all = append(all, i)
			return true
		}
		if _, ok := byKey[key]; !ok {
			keys = append(keys, key)
		}
		byKey[key] = append(byKey[key], i)
		return true
	})
	run := make([]*nodeCheck, len(seq))
	made := func(i int, key string) *nodeCheck {
		nc := &nodeCheck{n: seq[i], key: key}
		run[i] = nc
		return nc
	}
	// take is the node of a key to check next: none if the findings of the
	// key are kept from the last elaboration and replayed for it instead; the
	// classes the node names are noted again.
	take := func(nc *nodeCheck) bool {
		if !e.replay(passAssignments, nc.key) {
			return true
		}
		nc.replayed = true
		c := &assignChecker{e: e, inst: e.model.NewInstance(e.nodeEnv(nc.n)), specs: &nc.specs}
		for _, decl := range nc.n.Body() {
			c.noteTypes(nc.n.Scope, decl)
		}
		return false
	}
	var round []*nodeCheck
	next := map[string]int{}
	for _, k := range keys {
		next[k] = 1
		if first := made(byKey[k][0], k); take(first) {
			round = append(round, first)
		}
	}
	for _, i := range all {
		round = append(round, made(i, ""))
	}
	for len(round) > 0 && !e.cancelled() {
		e.checkInParallel(round)
		var more []*nodeCheck
		for _, nc := range round {
			if nc.key == "" || !nc.upward {
				continue
			}
			if i := next[nc.key]; i < len(byKey[nc.key]) {
				next[nc.key] = i + 1
				if nn := made(byKey[nc.key][i], nc.key); take(nn) {
					more = append(more, nn)
				}
			}
		}
		round = more
	}
	for _, nc := range run {
		if nc == nil {
			continue
		}
		sp.merge(&nc.specs)
		if nc.replayed {
			continue
		}
		for _, dg := range nc.diags {
			e.emit(dg)
		}
		if nc.key != "" && !nc.upward {
			e.storeFindings(passAssignments, nc.key, nc.n, nc.diags)
		}
	}
}

// checkWorkers, if positive, is how many goroutines check nodes; tests set it
// to 1 to compare with checking them in turn.
var checkWorkers = 0

// checkInParallel checks each node of round on a pool of goroutines.
func (e *elaborator) checkInParallel(round []*nodeCheck) {
	work := make(chan *nodeCheck)
	var wg sync.WaitGroup
	workers := runtime.GOMAXPROCS(0)
	if checkWorkers > 0 {
		workers = checkWorkers
	}
	for w := min(workers, len(round)); w > 0; w-- {
		wg.Add(1)
		go func() {
			defer wg.Done()
			// Forks of the environments the worker reaches: other workers
			// read the same interface and instance nodes, and the build,
			// which is done, wrote them. A fork reads the types the build
			// worked out and keeps the check's own apart from the design;
			// the worker keeps its forks for all its nodes, so what they
			// resolve is resolved once (sema.EnvForks).
			forks := sema.NewEnvForks()
			for nc := range work {
				c := &assignChecker{e: e, inst: e.model.NewInstance(forks.Env(nc.n.Env)), specs: &nc.specs, node: nc.n, out: &nc.diags}
				if cont, ok := nodeContainer(nc.n); ok {
					for i := range cont.Ports {
						for _, d := range c.inst.CheckDeclaration(nc.n.Scope, &cont.Ports[i]) {
							c.report(d)
						}
						c.sized = append(c.sized, sizedDecl{nc.n.Scope, &cont.Ports[i]})
						c.headerTypes(nc.n.Scope, &cont.Ports[i])
					}
					for i := range cont.Params {
						c.headerTypes(nc.n.Scope, &cont.Params[i])
					}
				}
				for _, decl := range nc.n.Body() {
					c.walk(nc.n.Scope, decl)
				}
				c.checkSizes()
				nc.upward = c.inst.UsedHierarchy() || c.upward
			}
		}()
	}
	for _, nc := range round {
		work <- nc
	}
	close(work)
	wg.Wait()
}

// nodeEnv is a scratch environment for checking n, so the types worked out for
// the check are not kept with the design; parameter values still come from the
// instance's own.
func (e *elaborator) nodeEnv(n *Node) *sema.Env {
	env := e.newEnv(n.Env.Params, n.Env.Genvars, n.Env.Types)
	env.Unset = n.Env.Unset
	env.Instance = instanceEnv(n.Env)
	env.Interface, env.Block, env.Hierarchy, env.Missing = n.Env.Interface, n.Env.Block, n.Env.Hierarchy, n.Env.Missing
	env.Subroutines = n.Env.Subroutines
	env.Definition = n.Env.Definition
	return env
}

// checkOutsideDesign checks the assignments that no instance elaborates: those
// of packages and of the compilation unit, functions, tasks and classes
// included (LRM 26.2, 3.12.1). Nothing there depends on an instance's
// parameters, so one environment does for all.
func (e *elaborator) checkOutsideDesign(sp *specs) {
	c := &assignChecker{e: e, inst: e.model.NewInstance(e.newEnv(nil, nil, nil)), specs: sp}
	for _, f := range e.comp.Files() {
		if e.cancelled() {
			return
		}
		us, _ := e.model.UnitScope(f.Path)
		for _, decl := range f.Decls {
			switch d := decl.(type) {
			case *ast.Package:
				if ps, ok := e.model.ScopeOf(d); ok {
					for _, item := range d.Body {
						c.walk(ps, item)
					}
				}
			case *ast.Container, *ast.UDP, *ast.ExternContainer, *ast.Config, *ast.Bind:
				// Elaborated where it is instantiated, or nothing to check.
			default:
				if us != nil {
					c.walk(us, decl)
				}
			}
		}
	}
	c.checkSizes()
}

// nodeContainer is the module, interface or program a node is an instance of.
func nodeContainer(n *Node) (*ast.Container, bool) {
	if n.Def == nil {
		return nil, false
	}
	c, ok := n.Def.Decl.(*ast.Container)
	return c, ok
}

type assignChecker struct {
	e    *elaborator
	inst *sema.Instance
	// specs collects the parameterized classes named, and spec is the one
	// whose body this checker checks, if any (see classspec.go).
	specs *specs
	spec  *ast.Class
	// node is the instance or block checked, if any: its instances give
	// the parameter values virtualInterfaceParams compares.
	node *Node
	// out, if set, collects what is reported, for a checker on a worker
	// goroutine (see checkNodes); otherwise it goes to the elaborator.
	out *[]diag.Diagnostic
	// body, if set, collects instead what is reported in the body of a
	// specialization (see checkSpecializations).
	body *[]diag.Diagnostic
	// upward is set when the check asked the elaborated design about a
	// hierarchical name that leaves the instance checked (see hierarchical):
	// like a name the binder follows into another instance
	// (sema.Instance.UsedHierarchy), the answer depends on where the body
	// sits, so its findings are not kept for its key.
	upward bool
	// sized are the declarations whose dimensions checkSizes looks at once
	// the body has been checked, when the types of the names it used are
	// known.
	sized []sizedDecl
	// untaken is set in a branch that a constant condition does not take, and
	// unmatched in an item that a constant case does not.
	untaken, unmatched bool
	// ignored is set to the nested element checked, if that has no instance.
	ignored *ignored
	// refused is set in the target of an assignment that is an error already (see
	// sema.Model.RefusesTarget).
	refused bool
	// branches holds the if and case statements around what is walked.
	branches []branch
}

// branch is an if or case statement n in scope s. known is set if what is walked
// is run as far as the statement decides: this instance takes it, or which is
// taken is known only once the design runs.
type branch struct {
	s     *sema.Scope
	n     ast.Node
	known bool
}

// inBranch walks the parts of the statement of b below the condition.
func (c *assignChecker) inBranch(b branch, walk func()) {
	c.branches = append(c.branches, b)
	walk()
	c.branches = c.branches[:len(c.branches)-1]
}

// reach is how sure it is that what is walked is run (see sema.Reach).
func (c *assignChecker) reach() sema.Reach {
	if c.untaken || c.unmatched {
		return sema.Unreached
	}
	reach := sema.Reached
	for _, b := range c.branches {
		if c.e.model.Decides(b.s, b.n) {
			if !b.known {
				return sema.Unreached
			}
			reach = sema.ReachedHere
		}
	}
	return reach
}

// sizedDecl is a declaration and the scope it is written in.
type sizedDecl struct {
	s *sema.Scope
	d ast.Node
}

// checkSizes reports the dimensions of the declarations met that are more
// than svparse allows, for this instance (sema.Instance.CheckSizes).
func (c *assignChecker) checkSizes() {
	for _, sd := range c.sized {
		for _, d := range c.inst.CheckSizes(sd.s, sd.d) {
			c.report(d)
		}
	}
	c.sized = c.sized[:0]
}

// report records a finding of the check.
func (c *assignChecker) report(d diag.Diagnostic) {
	if c.body != nil {
		*c.body = append(*c.body, d)
		return
	}
	if c.out != nil {
		*c.out = append(*c.out, d)
		return
	}
	c.e.emit(d)
}

func (c *assignChecker) errorf(code, clause string, at ast.Position, format string, args ...any) {
	c.report(diag.Diagnostic{Code: code, Clause: clause, Severity: diag.Error, Range: at, Message: fmt.Sprintf(format, args...), Form: format})
}

// walk checks the assignments under root, which is in scope s. Names are
// looked up in the innermost scope that encloses them.
func (c *assignChecker) walk(s *sema.Scope, root ast.Node) {
	s, skip := c.e.home(s, root, c.spec, c.specs)
	if skip {
		return
	}
	switch root.(type) {
	case *ast.Function, *ast.Task, *ast.Class, ast.Stmt:
		if own, ok := c.e.model.ScopeOf(root); ok {
			s = own // a subroutine, class or block's own names
		}
	}
	ast.Inspect(root, func(x ast.Node) bool {
		switch x.(type) {
		case *ast.GenerateIf, *ast.GenerateFor, *ast.GenerateCase:
			c.typeOperands(s, x)
			return false
		case *ast.GenerateBlock:
			return false // elaborated as a node of its own
		}
		if x != root {
			if in, skip := c.e.home(s, x, c.spec, c.specs); skip {
				return false
			} else if in != s {
				c.walk(in, x)
				return false
			}
			if inner, ok := c.e.model.ScopeOf(x); ok && inner != s {
				c.walk(inner, x)
				return false
			}
		}
		if c.untaken {
			switch x := x.(type) {
			case *ast.Call:
				if x.With != nil && x.Constraints == nil {
					c.typeOperands(s, x)
					return false
				}
			case *ast.TypeRef:
				// The operand is never evaluated, even on a taken path (LRM 6.23).
				c.typeOperand(s, x)
			case *ast.Variable, *ast.Typedef, *ast.Struct, *ast.Union, *ast.Assign, *ast.Foreach:
				c.values(s, x)
			}
			return true
		}
		switch x := x.(type) {
		case *ast.Struct, *ast.Union, *ast.Alias, *ast.GateInstantiation, *ast.PathDecl, *ast.SequenceDecl, *ast.PropertyDecl, *ast.ConcurrentAssert,
			*ast.ConstraintUnique, *ast.ConstraintForeach, *ast.Foreach:
			c.values(s, x)
		case *ast.Class:
			// A class with parameters is a type per specialization: its
			// body is checked with their values (see classspec.go).
			c.noteType(s, x)
			return len(x.Params) == 0 || x == c.spec
		case *ast.Typedef:
			c.sized = append(c.sized, sizedDecl{s, x})
			c.values(s, x)
		case *ast.TypeRef:
			c.typeOperand(s, x)
		case *ast.TypeAlias:
			c.noteType(s, x)
			c.interfaceTypedef(s, x)
			for _, d := range c.inst.CheckDeclaration(s, x) {
				c.report(d)
			}
		case *ast.Arg:
			c.noteType(s, x)
			c.values(s, x)
		case *ast.TypeExpr, *ast.ParameterizedName:
			c.noteType(s, x)
		case *ast.Case:
			// An item that is not run is judged like the branch of an if that
			// is not, below, but for the types in it, which are wrong whether
			// it is run or not (LRM 6.22).
			c.walk(s, x.Subject)
			item, known, runs := -1, false, false
			if c.e.model.Decides(s, x) {
				item, known, runs = c.inst.QueryCaseItem(s, x)
			}
			c.inBranch(branch{s, x, known || runs}, func() {
				for i := range x.Items {
					was := c.unmatched
					c.unmatched = was || known && i != item
					c.walk(s, &x.Items[i])
					c.unmatched = was
				}
			})
			return false
		case *ast.ExprStmt:
			if x.X != nil {
				_, ds := c.inst.Bind(s, x.X)
				c.operands(ds)
			}
		case *ast.Return:
			if x.Value != nil {
				_, ds := c.inst.Bind(s, x.Value)
				c.operands(ds)
			}
		case *ast.If:
			if x.Cond != nil {
				_, ds := c.inst.Bind(s, x.Cond)
				c.operands(ds)
			}
			if x.Pattern != nil {
				return true
			}
			for _, e := range []ast.Expr{x.Cond, x.Guard} {
				if e != nil {
					c.walk(s, e)
				}
			}
			taken, known, runs := c.constantCondition(s, x)
			c.branches = append(c.branches, branch{s, x, known || runs})
			defer func() { c.branches = c.branches[:len(c.branches)-1] }()
			if known {
				// The branch a constant condition does not take is never
				// evaluated, so what only evaluation shows wrong in it (a
				// part-select that runs the other way, an assignment that
				// does not fit) is not reported, as slang does not either.
				// A pattern or concatenation of too many items for its
				// target is no value of it, evaluated or not (LRM 10.9, 10.10),
				// and neither is a type there well formed (LRM 7.3.1).
				run, not := x.Then, x.Else
				if !taken {
					run, not = not, run
				}
				if run != nil {
					c.walk(s, run)
				}
				if not != nil {
					c.untaken = true
					c.walk(s, not)
					c.untaken = false
				}
				return false
			}
			if x.Then != nil {
				c.walk(s, x.Then)
			}
			if x.Else != nil {
				c.walk(s, x.Else)
			}
			return false
		case *ast.Parameter:
			for _, d := range c.inst.CheckDeclaration(s, x) {
				c.report(d)
			}
			c.sized = append(c.sized, sizedDecl{s, x})
			// A default converts to the parameter's declared type (LRM 6.20.2).
			if x.DefaultExpr != nil && x.Name != "" && !x.IsSpecparam && x.Type.Name != "type" && x.Type.Name != "" {
				name := &ast.Ident{Name: x.Name}
				name.SetPos(x.Pos())
				c.assign(s, name, x.DefaultExpr)
			}
		case *ast.Variable:
			c.noteType(s, x)
			c.sized = append(c.sized, sizedDecl{s, x})
			// What a type parameter an instance may override decides about a
			// net's data type (LRM 6.7.1).
			for _, d := range c.inst.CheckDeclaration(s, x) {
				c.report(d)
			}
			c.values(s, x)
			// An initializer is an assignment to the variable (LRM 6.8).
			if x.InitialExpr != nil && x.Name != "" {
				name := &ast.Ident{Name: x.Name}
				name.SetPos(x.Pos())
				c.assign(s, name, x.InitialExpr)
			}
		case *ast.ContinuousAssign:
			c.values(s, x)
			for i := range x.Assigns {
				c.target(s, x.Assigns[i].LHS)
				c.selects(s, x.Assigns[i].RHS)
				c.assign(s, x.Assigns[i].LHS, x.Assigns[i].RHS)
				c.comparisons(s, x.Assigns[i].RHS)
				c.indexedCallees(s, x.Assigns[i].LHS)
				c.indexedCallees(s, x.Assigns[i].RHS)
			}
			return false
		case *ast.Assign:
			c.values(s, x)
			c.target(s, x.LHS)
			c.selects(s, x.RHS)
			if x.Op == "=" || x.Op == "<=" {
				c.assign(s, x.LHS, x.RHS)
			}
			c.comparisons(s, x.RHS)
			c.indexedCallees(s, x.LHS)
			c.indexedCallees(s, x.RHS)
			return false
		case *ast.Binary:
			c.comparison(s, x)
		case *ast.MemberSelect:
			c.selects(s, x)
			c.indexedCallees(s, x.X)
			return false
		case *ast.RangeSelect:
			c.selects(s, x)
			c.indexedCallees(s, x)
			return false
		case *ast.Call:
			c.indexedCallee(s, x, nil)
			if x.With != nil || x.Constraints != nil {
				// Check the clause in its iterator scope (see withCallees).
				c.withCallees(s, x, nil)
				return false
			}
		}
		return true
	})
}

// typeOperands checks where an override can make a selection dynamic
// (LRM 6.23) in expressions skipped by walk. The enclosing instance owns
// a generate header, while each selected block is checked separately.
func (c *assignChecker) typeOperands(s *sema.Scope, root ast.Node) {
	if root == nil || c.node != nil && len(c.node.Env.Types) == 0 {
		return
	}
	if loop, ok := root.(*ast.GenerateFor); ok {
		s = c.e.model.HeaderScope(s, loop)
	}
	ast.Inspect(root, func(x ast.Node) bool {
		switch x := x.(type) {
		case *ast.GenerateBlock:
			return false
		case *ast.Call:
			if x.With != nil && x.Constraints == nil {
				c.typeOperands(s, x.Func)
				bound, _ := c.inst.Query(s, x)
				c.withTypeOperands(s, x, bound)
				return false
			}
		case *ast.TypeRef:
			c.typeOperand(s, x)
		}
		return true
	})
}

// Only the with expression sees the iterator. Its type comes from
// the receiver in this specialization (LRM 7.12).
func (c *assignChecker) withTypeOperands(s *sema.Scope, x *ast.Call, bound sema.BoundExpr) {
	if call, ok := bound.(*sema.BCall); ok && call.Iter != nil {
		s = call.Iter.Scope
	}
	c.typeOperands(s, x.With)
}

func (c *assignChecker) typeOperand(s *sema.Scope, x *ast.TypeRef) {
	for _, d := range c.inst.CheckDeclaration(s, x) {
		c.report(d)
	}
}

// values reports what the values of the parameters decide is wrong with x (see
// sema.Instance.CheckValues).
func (c *assignChecker) values(s *sema.Scope, x ast.Node) {
	if c.ignored != nil {
		return // what is wrong for any values is reported where it is written
	}
	reach := sema.Reached
	if (len(c.branches) > 0 || c.untaken) && fromStream(x) {
		reach = c.reach()
	}
	for _, d := range c.inst.CheckValues(s, x, reach) {
		c.report(d)
	}
}

// headerTypes checks aggregates and type references written in the header item x.
func (c *assignChecker) headerTypes(s *sema.Scope, x ast.Node) {
	c.typeOperands(s, x)
	ast.Inspect(x, func(x ast.Node) bool {
		switch x.(type) {
		case *ast.Struct, *ast.Union:
			c.values(s, x)
		}
		return true
	})
}

func fromStream(x ast.Node) bool {
	var from ast.Expr
	switch x := x.(type) {
	case *ast.Variable:
		from = x.InitialExpr
	case *ast.Assign:
		if _, ok := unparen(x.LHS).(*ast.Streaming); ok {
			return true
		}
		from = x.RHS
	}
	_, ok := unparen(from).(*ast.Streaming)
	return ok
}

// indexedCallees checks each call within e as indexedCallee does. shadow holds
// the iterator names of the with clauses e is inside of: a call through one
// is not a hierarchical name.
func (c *assignChecker) indexedCallees(s *sema.Scope, e ast.Node, shadow ...string) {
	if e == nil {
		return
	}
	ast.Inspect(e, func(x ast.Node) bool {
		// This walk also visits receivers and indexes skipped by walk.
		// withCallees checks the clause in its own iterator scope (LRM 7.12).
		if ref, ok := x.(*ast.TypeRef); ok && len(shadow) == 0 {
			c.typeOperand(s, ref)
		}
		if pn, ok := x.(*ast.ParameterizedName); ok {
			c.noteType(s, pn)
		}
		if call, ok := x.(*ast.Call); ok {
			c.indexedCallee(s, call, shadow)
			if call.With != nil || call.Constraints != nil {
				c.withCallees(s, call, shadow)
				return false
			}
		}
		return true
	})
}

// withCallees checks the indexed calls in the callee, arguments and with
// clause of call, "q.sum() with (item + g[1].v(1))" (LRM 7.12), with the
// iterator names of the clause, "item" or those its arguments give, added to
// shadow. In "randomize() with (a) { ... }" the names listed are the object's
// (LRM 18.7), and are shadowed in its constraints; with no list, names begin
// in the object's class, which is not followed yet, so those constraints are
// not checked (see sema.ObjectInlineConstraints).
func (c *assignChecker) withCallees(s *sema.Scope, call *ast.Call, shadow []string) {
	if call.Constraints != nil {
		if f, ok := call.Func.(*ast.MemberSelect); ok {
			c.indexedCallees(s, f.X, shadow...)
		}
		if sema.ObjectInlineConstraints(s, call) {
			return
		}
		names := append([]string(nil), shadow...)
		for _, v := range append([]ast.Expr{call.With}, call.WithVars...) {
			if id, ok := unparen(v).(*ast.Ident); ok {
				names = append(names, id.Name)
			}
		}
		c.indexedCallees(s, call.Constraints, names...)
		return
	}
	// Only the enclosing call binds the iterator in its with clause
	// (LRM 7.12). It binds any nested clauses at the same time.
	if len(shadow) == 0 {
		bound, ds := c.inst.Query(s, call)
		c.withTypeOperands(s, call, bound)
		for _, d := range ds {
			if d.Code == diag.CodeInvalidExpression && d.Clause == "11.3" {
				c.report(d)
			}
		}
	}
	inner := append(append([]string(nil), shadow...), "item")
	for _, a := range call.Args {
		if id, ok := a.(*ast.Ident); ok {
			inner = append(inner, id.Name)
		}
	}
	if f, ok := call.Func.(*ast.MemberSelect); ok {
		c.indexedCallees(s, f.X, shadow...)
	}
	for _, a := range call.Args {
		c.indexedCallees(s, a, shadow...)
	}
	c.indexedCallees(s, call.With, inner...)
}

// indexedCallee reports the call e of what an element of an instance array or
// an iteration of a generate loop holds, "u[1].v(1)", when that is not a task
// or function (LRM 13.5). Only an instance's environment says what such a
// name reaches, so the name check, which binds without one, cannot.
func (c *assignChecker) indexedCallee(s *sema.Scope, e *ast.Call, shadow []string) {
	// Both the statement walk and the separate walk of assignment operands
	// reach calls here. A query dimension can be a genvar (LRM 20.7.1, 27.4).
	if len(shadow) == 0 {
		c.values(s, e)
	}
	f, ok := e.Func.(*ast.MemberSelect)
	if !ok || !ast.SelectsElement(f.X) {
		return
	}
	// The name it starts from, "g" of "g[1].v", is an iterator's if shadowed.
	x := f.X
	for {
		if ix, ok := x.(*ast.Index); ok {
			x = ix.X
		} else if ms, ok := x.(*ast.MemberSelect); ok {
			x = ms.X
		} else {
			break
		}
	}
	if root, ok := x.(*ast.Ident); ok && slices.Contains(shadow, root.Name) {
		return
	}
	// Query, not Bind: this only asks, and must not record the upward
	// references Bind would note for names it cannot place, such as a with
	// clause's iterator in the arguments, "u[1].f(item.v)".
	_, ds := c.inst.Query(s, e)
	for _, d := range ds {
		// Only the callee's own report: what the arguments give the name
		// check reports.
		if d.Code == diag.CodeInvalidExpression && d.Clause == "13.5" && d.Range.Line == f.Pos().Line && d.Range.Character == f.Pos().Character {
			c.report(d)
		}
	}
}

// comparisons checks every comparison within e.
func (c *assignChecker) comparisons(s *sema.Scope, e ast.Expr) {
	if e == nil {
		return
	}
	ast.Inspect(e, func(x ast.Node) bool {
		switch x := x.(type) {
		case *ast.Binary:
			c.comparison(s, x)
		case *ast.Call:
			return x.With == nil // as above
		}
		return true
	})
}

// comparison reports an equality between aggregates of types that are not
// equivalent (LRM 11.2.2). Like an assignment's, their sizes depend on
// parameters, so it is decided per elaborated node.
func (c *assignChecker) comparison(s *sema.Scope, e *ast.Binary) {
	switch e.Op {
	case "==", "!=", "===", "!==":
	default:
		return
	}
	be, ds := c.inst.Bind(s, e)
	// A type argument can make this case equality's operand real
	// (LRM 11.3, Table 11-1). Nested operators get their own visit.
	for _, d := range ds {
		if d.Code == diag.CodeInvalidExpression && d.Clause == "11.3" && d.Range == e.Pos() {
			c.report(d)
		}
	}
	if sema.BadComparison(be) {
		b := be.(*sema.BBinary)
		c.errorf(diag.CodeIncompatibleTypes, "11.2.2", e.Pos(), "cannot compare %s with %s", b.X.Type(), b.Y.Type())
	}
}

func (c *assignChecker) assign(s *sema.Scope, lhs, rhs ast.Expr) {
	if lhs == nil || rhs == nil {
		return
	}
	switch unparen(lhs).(type) {
	case *ast.Concat, *ast.AssignPattern, *ast.Streaming:
		return
	}
	// A string literal fills an array of bytes (LRM 5.9).
	if lit, ok := unparen(rhs).(*ast.Literal); ok && lit.Kind == ast.LitString {
		if l, ds := c.inst.Bind(s, lhs); len(ds) == 0 {
			switch sema.Resolve(l.Type()).(type) {
			case *sema.UnpackedArray, *sema.DynamicArray, *sema.Queue:
				return
			}
		}
	}
	l, ds := c.inst.Bind(s, lhs)
	if tg, ok := unparen(rhs).(*ast.Tagged); ok && len(ds) == 0 {
		if u, ok := sema.Resolve(l.Type()).(*sema.Union); ok && u.Tagged {
			i := slices.IndexFunc(u.Members, func(m sema.Member) bool { return ident.Same(m.Name, tg.Member) })
			switch {
			case i < 0:
				c.errorf(diag.CodeUndeclared, sema.MemberClause(u), tg.Pos(), "%s has no member %q", u, tg.Member)
			case u.Members[i].Type == sema.Void && tg.X != nil:
				c.errorf(diag.CodeIncompatibleTypes, "13.4.1", tg.Pos(), "member %q of %s is void and takes no value", tg.Member, u)
			case u.Members[i].Type != sema.Void && tg.X == nil:
				c.errorf(diag.CodeIncompatibleTypes, "13.4.1", tg.Pos(), "member %q of %s needs a value", tg.Member, u)
			}
		}
	}
	// A typedef whose type could not be worked out is no surer than no type.
	if len(ds) != 0 || sema.IsInvalid(sema.Resolve(l.Type())) || !typedByItself(rhs, l.Type()) {
		return
	}
	r, ds := c.inst.Bind(s, rhs)
	c.operands(ds)
	if len(ds) != 0 {
		return
	}
	if _, isInst := c.instanceNode(s, rhs); isInst {
		// An interface instance has no type of its own here.
		c.virtualInterfaceParams(s, rhs, l.Type(), nil)
		return
	}
	if sema.IsInvalid(sema.Resolve(r.Type())) {
		return
	}
	switch sema.AssignmentOf(l.Type(), rhs, r.Type()) {
	case sema.Incompatible:
		if c.inst.OpenBase(r.Type()) {
			return // it may derive from the target by way of what is missing
		}
		c.errorf(diag.CodeIncompatibleTypes, sema.AssignClause(l.Type(), r.Type()), rhs.Pos(), "cannot assign %s to %s%s", r.Type(), l.Type(), sema.ClassDifference(r.Type(), l.Type()))
	case sema.CastRequired:
		c.errorf(diag.CodeCastRequired, sema.CastClause(l.Type()), rhs.Pos(), "assigning %s to %s needs a cast", r.Type(), l.Type())
	default:
		c.virtualInterfaceParams(s, rhs, l.Type(), r.Type())
	}
}

// typedByItself reports whether the type of e does not depend on the target of
// the assignment it is the right side of.
func typedByItself(e ast.Expr, target sema.Type) bool {
	switch x := unparen(e).(type) {
	case *ast.AssignPattern, *ast.Tagged, *ast.New, *ast.Streaming:
		return false
	case *ast.Concat, *ast.Replicate:
		return sema.IsIntegral(target)
	case *ast.Conditional:
		return typedByItself(x.Then, target) && typedByItself(x.Else, target)
	}
	return true
}

// hiddenFromConnection reports whether e is in the connection of an interface
// port and its first name, looked up in s, is a declaration that the connection
// does not see: one further down, as a variable s below "hop h(s.mp)" (LRM
// 6.10, 23.7).
func (c *assignChecker) hiddenFromConnection(s *sema.Scope, e *ast.MemberSelect) bool {
	inst := connectedInstance(c.node, e)
	if inst == nil {
		return false
	}
	parts, ok := connParts(e)
	if !ok {
		return false
	}
	sym := s.Lookup(parts[0].name).Symbol
	return sym != nil && sym.Scope != connectionScope(c.node, inst, parts[0].name).Scope
}

// connectedInstance is the instance in n with an interface port connected to e,
// or to something that starts with e, or nil. Elaboration has then looked e up
// among the names declared before the instance, as LRM 23.7 has it, and has
// reported what is wrong. A search of the finished design would start at the
// instance itself in "hop s(s.mp)", where s is an interface around the block.
func connectedInstance(n *Node, e ast.Expr) *Node {
	if n == nil {
		return nil
	}
	for _, c := range n.Children {
		in, ok := c.Decl.(*ast.Instance)
		if !ok || c.Scope == nil {
			continue
		}
		var ports []*sema.Symbol
		for i := range c.Ports {
			b := &c.Ports[i]
			if b.Interface == nil && len(b.Elements) == 0 && !b.Failed {
				continue
			}
			if ports == nil {
				ports = portSymbols(c.Scope)
			}
			if startsWith(connectionOf(in, ports, b.Port), e) {
				return c
			}
		}
	}
	return nil
}

// startsWith reports whether x is e with any further selects on it.
func startsWith(x, e ast.Expr) bool {
	for x != nil {
		x = unparen(x)
		if x == e {
			return true
		}
		switch n := x.(type) {
		case *ast.MemberSelect:
			x = n.X
		case *ast.Index:
			x = n.X
		case *ast.RangeSelect:
			x = n.X
		default:
			return false
		}
	}
	return false
}

// selects checks the member and part selects within e, per node: both depend on
// types that parameters may change.
func (c *assignChecker) selects(s *sema.Scope, e ast.Expr) {
	if e == nil {
		return
	}
	ast.Inspect(e, func(x ast.Node) bool {
		switch x := x.(type) {
		case *ast.MemberSelect:
			c.member(s, x)
		case *ast.RangeSelect:
			if x.Kind == ast.RangeColon && !c.unmatched {
				c.direction(s, x)
			}
		case *ast.Call:
			return x.With == nil // its iterator is not a name outside it
		}
		return true
	})
}

// target is selects for the target of an assignment.
func (c *assignChecker) target(s *sema.Scope, lhs ast.Expr) {
	c.refused = c.e.model.RefusesTarget(s, lhs)
	c.selects(s, lhs)
	c.refused = false
}

// member reports a member selected from a value whose type has none of that
// name (LRM 6.16, 6.19.5, 7.2, 7.5, 7.9, 7.10, 7.12).
func (c *assignChecker) member(s *sema.Scope, e *ast.MemberSelect) {
	if c.hierarchical(s, e) {
		return
	}
	x, ds := c.inst.Bind(s, e.X)
	if len(ds) != 0 || e.Member == "" {
		return
	}
	if _, isType := x.(*sema.BTypeRef); isType {
		return
	}
	if t := sema.Resolve(x.Type()); !hasMember(t, e.Member) && !c.hiddenFromConnection(s, e) {
		c.errorf(diag.CodeUndeclared, sema.MemberClause(t), e.Pos(), "%s has no member %q", t, e.Member)
	}
}

// direction reports a part-select whose bounds run the other way to the range
// it selects from (LRM 11.5.1).
func (c *assignChecker) direction(s *sema.Scope, e *ast.RangeSelect) {
	x, ds := c.inst.Bind(s, e.X)
	if len(ds) != 0 {
		return
	}
	var of sema.Range
	switch t := sema.Resolve(x.Type()).(type) {
	case *sema.Integral:
		if !t.HasRange {
			return
		}
		of = t.Range
	case *sema.PackedArray:
		of = t.Range
	default:
		return // a queue's slice that runs backwards is empty
	}
	bound := func(b ast.Expr) (int64, bool) {
		v, ds := c.inst.Eval(s, b)
		if len(ds) != 0 || v.Kind != sema.ConstInt || !v.Int.IsKnown() {
			return 0, false
		}
		return v.Int64()
	}
	l, lok := bound(e.Left)
	r, rok := bound(e.Right)
	if lok && rok && l != r && of.Left != of.Right && (l > r) != (of.Left > of.Right) {
		c.errorf(diag.CodeInvalidExpression, "11.5.1", e.Pos(), "part-select [%d:%d] runs the other way to [%d:%d]", l, r, of.Left, of.Right)
	}
}

// constantCondition reports which way an if with a constant condition goes:
// taken is whether its then branch is the one run, known whether the condition
// is constant at all, with the parameters of this instance. runs is set if it
// is not, and only the run of the design decides.
func (c *assignChecker) constantCondition(s *sema.Scope, x *ast.If) (taken, known, runs bool) {
	if x.Cond == nil || x.Pattern != nil {
		return false, false, x.Pattern != nil
	}
	v, ds := c.inst.Eval(s, x.Cond)
	if len(ds) != 0 || v.Kind != sema.ConstInt || !v.Int.IsKnown() {
		return false, false, sema.NeedsRun(ds)
	}
	n, ok := v.Int.Uint64()
	if !ok {
		return false, false, false
	}
	return n != 0, true, false
}

// hasMember reports whether a value of type t may have a member or method
// called name. It says yes of any type whose members are not known here, and
// of rand_mode, which every random variable of a class has, whatever its type
// (LRM 18.8).
func hasMember(t sema.Type, name string) bool {
	if name == "rand_mode" {
		return true
	}
	switch t := t.(type) {
	case *sema.Integral, *sema.Real:
		return false
	case *sema.Enum:
		return enumMethods[name]
	case *sema.Struct:
		return slices.ContainsFunc(t.Members, func(m sema.Member) bool { return ident.Same(m.Name, name) })
	case *sema.Union:
		return slices.ContainsFunc(t.Members, func(m sema.Member) bool { return ident.Same(m.Name, name) })
	case *sema.UnpackedArray:
		return arrayMethods[name] || name == "size"
	case *sema.DynamicArray:
		return arrayMethods[name] || name == "size" || name == "delete"
	case *sema.Queue:
		return arrayMethods[name] || queueMethods[name]
	case *sema.AssocArray:
		return arrayMethods[name] || assocMethods[name]
	}
	if t == sema.String {
		return stringMethods[name]
	}
	return true
}

func words(s string) map[string]bool {
	m := map[string]bool{}
	for _, w := range strings.Fields(s) {
		m[w] = true
	}
	return m
}

var (
	enumMethods   = words("first last next prev num name")
	stringMethods = words("len putc getc toupper tolower compare icompare substr atoi atohex atooct atobin atoreal itoa hextoa octtoa bintoa realtoa")
	arrayMethods  = words("find find_index find_first find_first_index find_last find_last_index min max unique unique_index reverse sort rsort shuffle sum product and or xor map")
	queueMethods  = words("size insert delete pop_front pop_back push_front push_back")
	assocMethods  = words("num size delete exists first last next prev")
)

// operands reports, from what binding an expression found, the operands that
// an operator cannot take together and the $bits calls past the integer they
// return, which outside a constant expression nothing evaluates. Its other
// diagnostics have checks of their own, or are not sure enough to report from
// here: a limit of evaluation is reported where it trips.
func (c *assignChecker) operands(ds []diag.Diagnostic) {
	for _, d := range ds {
		if d.Code == diag.CodeIncompatibleTypes || d.Code == diag.CodeBitsLimit {
			c.report(d)
		}
	}
}

// interfaceTypedef reports what is wrong with "typedef p.T t;" for the
// interface connected to p (LRM 6.18). Behind a generic "interface p" port only
// the elaborated design says which interface that is.
func (c *assignChecker) interfaceTypedef(s *sema.Scope, x *ast.TypeAlias) {
	if x.Type.InterfacePort == "" {
		return
	}
	te := &ast.TypeExpr{Type: x.Type}
	te.SetPos(x.Type.Position)
	_, ds := c.inst.ResolveTypeExpr(s, te)
	for _, d := range ds {
		c.report(d)
	}
}

// hierarchical reports a hierarchical name that reaches a place of the design
// and then names something it does not have (LRM 23.6), and says whether e is
// a hierarchical name at all.
func (c *assignChecker) hierarchical(s *sema.Scope, e *ast.MemberSelect) bool {
	var path []string
	var walk func(x ast.Expr) bool
	walk = func(x ast.Expr) bool {
		switch x := x.(type) {
		case *ast.Ident:
			path = append(path, x.Name)
			return true
		case *ast.MemberSelect:
			if !walk(x.X) {
				return false
			}
			path = append(path, x.Member)
			return true
		}
		return false
	}
	if !walk(e) || len(path) < 2 {
		return false
	}
	if sym := s.Lookup(path[0]).Symbol; sym != nil {
		if sema.IsValueSymbol(sym) {
			return false // a member of a variable
		}
		if k := sym.Scope.Kind; k == sema.ScopeUnit || k == sema.ScopePackage {
			return true // of no instance
		}
	}
	local, lacks := s.StartsLocally(path)
	if (!local || lacks) && (c.node == nil || !c.e.withinInstance(c.node, path)) {
		c.upward = true
	}
	missing := false
	if local && !lacks {
		// Declared around it.
	} else if lacks {
		// Only an error if nothing further out has it, see search.
		if c.node != nil {
			_, has := c.e.search(c.node, path)
			missing = !has
		}
	} else if c.ignored != nil && c.ignored.missing(c.e, path) || c.inst.MissingName(path) && connectedInstance(c.node, e) == nil {
		missing = true
	}
	if missing && !c.refused {
		c.errorf(diag.CodeUndeclared, "23.6", e.Pos(), "could not resolve the hierarchical name %s", strings.Join(path, "."))
	}
	return true
}
