package elab

import (
	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
	"github.com/jfetkotto/svparse/v2/sema"
)

// checkAssignments reports an assignment, continuous or procedural, whose
// right side cannot be assigned to its left, or can only with a cast (LRM
// 6.22.3, 6.22.4, 7.6). Sizes and element types depend on parameters, and a
// generate branch may be there only for some of their values, so this is
// decided per elaborated node and not when the module is first read.
//
// It reports nothing it is not sure of: a side whose type the binder cannot
// work out, and a right side that takes its type from its target (a pattern,
// "new", a concatenation into an unpacked array, a streaming concatenation),
// are left alone.
func (e *elaborator) checkAssignments(d *Design) {
	analysed := map[string]bool{}
	d.Walk(func(n *Node) bool {
		if e.cancelled() {
			return false
		}
		if n.Scope == nil || n.Env == nil {
			return true
		}
		key := n.SpecializationKey()
		if key != "" && analysed[key] {
			return true
		}
		// A scratch environment, so the types worked out for the check are
		// not kept with the design; parameter values still come from the
		// instance's own.
		env := e.newEnv(n.Env.Params, n.Env.Vars, n.Env.Types)
		env.Instance = instanceEnv(n.Env)
		env.Interface, env.Hierarchy = n.Env.Interface, n.Env.Hierarchy
		c := &assignChecker{e: e, inst: e.model.NewInstance(env)}
		for _, decl := range nodeBody(n) {
			c.walk(n.Scope, decl)
		}
		// One that names something elsewhere in the design is its own case.
		if key != "" && !c.inst.UsedHierarchy() {
			analysed[key] = true
		}
		return true
	})
}

// nodeBody is the declarations a node elaborates.
func nodeBody(n *Node) []ast.Decl {
	if x, ok := n.Decl.(*ast.GenerateBlock); ok {
		return x.Body
	}
	if n.Def != nil {
		if c, ok := n.Def.Decl.(*ast.Container); ok {
			return c.Body
		}
	}
	return nil
}

type assignChecker struct {
	e    *elaborator
	inst *sema.Instance
}

// walk checks the assignments under root, which is in scope s. Names are
// looked up in the innermost scope that encloses them.
func (c *assignChecker) walk(s *sema.Scope, root ast.Node) {
	switch root.(type) {
	case *ast.Function, *ast.Task, ast.Stmt:
		if own, ok := c.e.model.ScopeOf(root); ok {
			s = own // a subroutine or block's locals
		}
	}
	ast.Inspect(root, func(x ast.Node) bool {
		if x != root {
			if inner, ok := c.e.model.ScopeOf(x); ok && inner != s {
				switch x.(type) {
				case *ast.GenerateIf, *ast.GenerateFor, *ast.GenerateCase, *ast.GenerateBlock:
					return false
				}
				c.walk(inner, x)
				return false
			}
		}
		switch x := x.(type) {
		case *ast.GenerateIf, *ast.GenerateFor, *ast.GenerateCase, *ast.GenerateBlock:
			return false // elaborated as nodes of their own
		case *ast.Class:
			return false // may be parameterised; not elaborated here
		case *ast.ContinuousAssign:
			for i := range x.Assigns {
				c.assign(s, x.Assigns[i].LHS, x.Assigns[i].RHS)
				c.comparisons(s, x.Assigns[i].RHS)
			}
			return false
		case *ast.Assign:
			if x.Op == "=" || x.Op == "<=" {
				c.assign(s, x.LHS, x.RHS)
			}
			c.comparisons(s, x.RHS)
			return false
		case *ast.Binary:
			c.comparison(s, x)
		case *ast.Call:
			if x.With != nil {
				return false // its iterator is not a name outside it
			}
		}
		return true
	})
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
	be, _ := c.inst.Bind(s, e)
	if sema.BadComparison(be) {
		b := be.(*sema.BBinary)
		c.e.errorf(diag.CodeIncompatibleTypes, e.Pos(), "cannot compare %s with %s", b.X.Type(), b.Y.Type())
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
	l, ds := c.inst.Bind(s, lhs)
	if len(ds) != 0 || sema.IsInvalid(l.Type()) || !typedByItself(rhs, l.Type()) {
		return
	}
	r, ds := c.inst.Bind(s, rhs)
	if len(ds) != 0 || sema.IsInvalid(r.Type()) {
		return
	}
	switch sema.Assignment(l.Type(), r.Type()) {
	case sema.Incompatible:
		c.e.errorf(diag.CodeIncompatibleTypes, rhs.Pos(), "cannot assign %s to %s", r.Type(), l.Type())
	case sema.CastRequired:
		c.e.errorf(diag.CodeCastRequired, rhs.Pos(), "assigning %s to %s needs a cast", r.Type(), l.Type())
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
