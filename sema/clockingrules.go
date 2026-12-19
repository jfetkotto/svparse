package sema

import (
	"strings"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
	"github.com/jfetkotto/svparse/v2/internal/ident"
)

// clockingRules checks the clocking blocks of a design element against LRM
// chapter 14: one default and one global clocking, a clocking event, skews
// that are not negative, output expressions that can be driven, and cycle
// delays that have a default clocking to count cycles of. The clockvars an
// expression names, and the drives of them, are checked where the name walker
// binds the expression (clockvars, clockingDrive), with its scope.
func (c *nameChecker) clockingRules(n *ast.Container) {
	if c.suppress > 0 {
		return
	}
	s, ok := c.m.ScopeOf(n)
	if !ok || s == nil {
		return
	}
	add := func(clause string, at ast.Position, msg string) {
		c.set.Add(diag.Diagnostic{Code: diag.CodeInvalidType, Clause: clause, Severity: diag.Error, Range: at, Message: msg})
	}
	defaults, disables, globals := 0, 0, 0
	for _, d := range n.Body {
		switch k := d.(type) {
		case *ast.Clocking:
			if k.Default {
				defaults++
				if defaults > 1 {
					add("14.12", k.Pos(), "a scope has one default clocking")
				}
			}
			if k.Global {
				globals++
				if globals > 1 {
					add("14.14", k.Pos(), "a scope has one global clocking")
				}
			}
			if k.Event == nil {
				add("14.3", k.Pos(), "a clocking block has a clocking event")
			}
			for i := range k.Items {
				it := &k.Items[i]
				for _, skew := range []string{it.InputSkew, it.OutputSkew} {
					if strings.HasPrefix(skew, "#-") || strings.HasPrefix(skew, "#(-") {
						add("14.4", it.Pos(), "a clocking skew is not negative")
					}
				}
				if strings.Contains(it.Direction, "output") || it.Direction == "inout" {
					for _, sg := range it.Signals {
						if sg.Expr != nil && !isLvalueExpr(sg.Expr) {
							add("14.5", sg.Pos(), "the expression of an output clockvar can be driven")
						}
					}
				}
			}
		case *ast.DefaultClocking:
			defaults++
			if defaults > 1 {
				add("14.12", k.Pos(), "a scope has one default clocking")
			}
			if sym := s.Lookup(k.Name).Symbol; sym == nil || sym.Kind != SymClocking {
				add("14.12", k.Pos(), "default clocking names "+k.Name+", which is not a clocking block")
			}
		case *ast.DefaultDisable:
			disables++
			if disables > 1 {
				add("16.15", k.Pos(), "a scope has one default disable iff")
			}
		case *ast.Modport:
			for _, o := range k.Others {
				if o.Kind == "clocking" {
					if sym := s.Lookup(o.Name).Symbol; sym == nil || sym.Kind != SymClocking {
						add("14.9", o.Pos(), "modport "+k.Name+" names "+o.Name+", which is not a clocking block")
					}
				}
			}
		}
	}
	if defaults == 0 {
		c.cycleDelays(n, add)
	}
}

// clockvarOf returns the clocking block whose clockvar e, "cb.x", names and
// the clockvar's name, or nil when e is not such a name as seen from s. The
// head is looked up, not matched by spelling: a variable, argument, class
// member or block item declared nearer hides a clocking block of the same name
// (LRM 23.9), and "cb.x" is then a member of that (LRM 14.7).
func (c *nameChecker) clockvarOf(s *Scope, e ast.Expr) (*ast.Clocking, string) {
	m, ok := unparen(e).(*ast.MemberSelect)
	if !ok || s == nil || m.Member == "" { // "cb." is a syntax error already
		return nil, ""
	}
	var name string
	switch x := m.X.(type) {
	case *ast.Ident:
		if c.ignore[canonName(x.Name)] {
			return nil, ""
		}
		for _, it := range c.iters {
			if ident.Same(it, x.Name) {
				return nil, ""
			}
		}
		name = x.Name
	case *ast.ScopedName:
		// "local::cb" in the constraints of randomize() with is cb of the
		// scope of the call, whatever the object's class declares (LRM
		// 18.7.1).
		path, ok := scopedPath(x)
		if !ok || len(path) != 2 || path[0] != "local" {
			return nil, ""
		}
		name = path[1]
	default:
		return nil, ""
	}
	if sym := s.Lookup(name).Symbol; sym != nil && sym.Kind == SymClocking {
		if k, ok := sym.Decl.(*ast.Clocking); ok {
			return k, m.Member
		}
	}
	return nil, ""
}

// clockvarDirection is the direction clocking block k declares its clockvar
// name with, and whether it declares one.
func clockvarDirection(k *ast.Clocking, name string) (string, bool) {
	for i := range k.Items {
		for _, sg := range k.Items[i].Signals {
			if ident.Same(sg.Name, name) {
				return k.Items[i].Direction, true
			}
		}
	}
	return "", false
}

// clockvars reports each "cb.x" of e, bound in s, whose clocking block
// declares no clockvar x: a clockvar is reached only through the clocking
// block that declares it (LRM 14.7). A design without clocking blocks is not
// looked into.
func (c *nameChecker) clockvars(s *Scope, e ast.Expr) {
	if !c.hasClocking() || c.suppress > 0 || s == nil || e == nil {
		return
	}
	c.cv = clockvarVisitor{c: c, s: s}
	ast.Walk(&c.cv, e)
}

// clockvarVisitor is the walk of clockvars, kept in the nameChecker so that
// looking into each expression does not allocate.
type clockvarVisitor struct {
	c *nameChecker
	s *Scope
}

func (v *clockvarVisitor) Visit(x ast.Node) ast.Visitor {
	if x == nil {
		return nil
	}
	if call, ok := x.(*ast.Call); ok && (call.Constraints != nil || call.With != nil) {
		v.call(call)
		return nil
	}
	if m, ok := x.(*ast.MemberSelect); ok {
		if k, member := v.c.clockvarOf(v.s, m); k != nil {
			if _, found := clockvarDirection(k, member); !found {
				v.c.clockingErr("14.7", m.Pos(), "clocking block "+k.Name+" has no signal "+member+"")
			}
		}
	}
	return v
}

// call walks a call with a "with" clause. The inline constraints of
// randomize are left to inlineConstraints, which walks them with the names of
// the object's class hidden, as they are searched first (LRM 18.7). The
// iterator of an array method, named by its argument or "item" when it has
// none, hides what is outside in its "with" expression (LRM 7.12).
func (v *clockvarVisitor) call(call *ast.Call) {
	ast.Walk(v, call.Func)
	for _, a := range call.Args {
		ast.Walk(v, a)
	}
	for _, a := range call.WithVars {
		ast.Walk(v, a)
	}
	if call.With == nil || call.Constraints != nil {
		return
	}
	iter := "item" // the default name of the iterator (LRM 7.12)
	if len(call.Args) > 0 {
		id, ok := call.Args[0].(*ast.Ident)
		if !ok {
			ast.Walk(v, call.With)
			return
		}
		iter = id.Name
	}
	v.c.iters = append(v.c.iters, iter)
	ast.Walk(v, call.With)
	v.c.iters = v.c.iters[:len(v.c.iters)-1]
}

// clockingDrive checks the target of an assignment in s: a clockvar is driven
// by a procedural nonblocking assignment, and only an output one (LRM 14.16).
// op is the assignment operator, "" for a continuous assignment.
func (c *nameChecker) clockingDrive(s *Scope, lhs ast.Expr, op string) {
	if c.suppress > 0 || s == nil || !c.hasClocking() {
		return
	}
	k, member := c.clockvarOf(s, lhs)
	if k == nil {
		return
	}
	if op == "" {
		c.clockingErr("14.16", lhs.Pos(), "a clocking drive is a procedural nonblocking assignment, not a continuous one")
		return
	}
	dir, found := clockvarDirection(k, member)
	switch {
	case !found: // reported by clockvars
	case op != "<=":
		c.clockingErr("14.16", lhs.Pos(), "a clocking drive is a nonblocking assignment")
	case dir == "input":
		c.clockingErr("14.16", lhs.Pos(), "clockvar "+member+" is an input and cannot be driven")
	}
}

// checkerClockvars applies clockvars and clockingDrive to the body of checker
// n, whose own scope is not modelled: its names are looked up in s, the scope
// around it, less the names declared in the checker where they are in scope.
// The checker's ports and items hide a clocking block of the scope around in
// the whole checker; a subroutine's arguments and locals, a block's, a
// generate block's or a loop's declarations and a nested checker's ports only
// inside that unit (LRM 17.2, 23.9).
func (c *nameChecker) checkerClockvars(s *Scope, n *ast.Checker) {
	if !c.hasClocking() || c.suppress > 0 || s == nil {
		return
	}
	saved := c.ignore
	defer func() { c.ignore = saved }()
	hide := map[string]bool{}
	for k := range saved {
		hide[canonName(k)] = true
	}
	ast.Walk(&checkerScopeVisitor{c: c, s: s, hide: hide}, n)
}

// checkerScopeVisitor walks a checker for checkerClockvars. hide holds the
// names declared in the units around the node visited.
type checkerScopeVisitor struct {
	c    *nameChecker
	s    *Scope
	hide map[string]bool
}

func (v *checkerScopeVisitor) Visit(x ast.Node) ast.Visitor {
	var names []string
	args := func(as []ast.Arg) {
		for i := range as {
			names = append(names, as[i].Name)
		}
	}
	var decls func(ds []ast.Decl)
	decls = func(ds []ast.Decl) {
		for _, d := range ds {
			switch k := d.(type) {
			case *ast.Clocking:
				names = append(names, k.Name)
			case *ast.GenerateRegion:
				// generate ... endgenerate brackets items and makes no
				// scope: what it declares is the enclosing unit's (LRM 27.3).
				decls(k.Body)
			}
			for _, dn := range declaredNames(d) {
				names = append(names, dn.name)
			}
		}
	}
	switch u := x.(type) {
	case nil:
		return nil
	case *ast.Checker:
		args(u.Ports)
		decls(u.Body)
	case *ast.Function:
		args(u.Args)
		decls(u.Decls)
	case *ast.Task:
		args(u.Args)
		decls(u.Decls)
	case *ast.Block:
		decls(u.Decls)
	case *ast.GenerateBlock:
		// A generate block is a scope of its own (LRM 23.9, 27.5).
		decls(u.Body)
	case *ast.GenerateFor:
		if u.Genvar {
			names = append(names, u.Var) // "for (genvar i ...)" (LRM 27.4)
		}
	case *ast.For:
		decls(u.InitDecls)
	case *ast.Foreach:
		names = append(names, u.Vars...)
	case *ast.PropertyDecl:
		args(u.Ports)
		decls(u.Decls)
	case *ast.SequenceDecl:
		args(u.Ports)
		decls(u.Decls)
	case *ast.Covergroup:
		args(u.Ports)
		args(u.SamplePorts)
	case *ast.Let:
		for i := range u.Ports {
			names = append(names, u.Ports[i].Name)
		}
	case *ast.Assign:
		v.c.ignore = v.hide
		v.c.clockingDrive(v.s, u.LHS, u.Op)
	case *ast.ContinuousAssign:
		v.c.ignore = v.hide
		for i := range u.Assigns {
			v.c.clockingDrive(v.s, u.Assigns[i].LHS, "")
		}
	case ast.Expr:
		v.c.ignore = v.hide
		v.c.clockvars(v.s, u)
		return nil
	}
	if len(names) == 0 {
		return v
	}
	hide := make(map[string]bool, len(v.hide)+len(names))
	for k := range v.hide {
		hide[k] = true
	}
	for _, name := range names {
		if name != "" {
			hide[canonName(name)] = true
		}
	}
	return &checkerScopeVisitor{c: v.c, s: v.s, hide: hide}
}

func (c *nameChecker) clockingErr(clause string, at ast.Position, msg string) {
	c.set.Add(diag.Diagnostic{Code: diag.CodeInvalidType, Clause: clause, Severity: diag.Error, Range: at, Message: msg})
}

// hasClocking reports whether the design declares a clocking block, worked out
// once per check: without one no "cb.x" can name a clockvar, and the
// expressions need not be looked into for them.
func (c *nameChecker) hasClocking() bool {
	if c.clockingSeen == 0 {
		c.findClocking()
	}
	return c.clockingSeen == 2
}

func (c *nameChecker) findClocking() {
	c.clockingSeen = 1
	for _, s := range c.m.nodes {
		if s.Kind == ScopeClocking {
			c.clockingSeen = 2
			return
		}
	}
}

// cycleDelays reports "##n" in a procedural statement of a scope that has no
// default clocking (LRM 14.11).
func (c *nameChecker) cycleDelays(n *ast.Container, add func(clause string, at ast.Position, msg string)) {
	for sc, ok := c.m.ScopeOf(n); ok && sc != nil; sc = sc.Parent {
		if hasDefaultClocking(sc.Node) {
			return
		}
	}
	ast.Inspect(n, func(x ast.Node) bool {
		if t, ok := x.(*ast.TimingControl); ok && t.CycleDelay {
			add("14.11", t.Pos(), "a cycle delay needs a default clocking")
		}
		return true
	})
}
