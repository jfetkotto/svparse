package sema

import (
	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
)

// timedIn reports the first statement in st that blocks: a delay, event
// control or wait (LRM 9.4). An assignment with an intra-assignment control
// counts unless passes accepts it. Subroutine calls are not followed.
func timedIn(st ast.Stmt, passes func(*ast.Assign) bool) ast.Stmt {
	var found ast.Stmt
	ast.Inspect(st, func(x ast.Node) bool {
		if found != nil {
			return false
		}
		switch v := x.(type) {
		case *ast.TimedStmt:
			found = v
		case *ast.Wait:
			found = v
		case *ast.Assign:
			if v.Control != nil && (passes == nil || !passes(v)) {
				found = v
			}
		}
		return found == nil
	})
	return found
}

// nonblocking accepts the controls of nonblocking assignments, which delay the
// update and never the process (LRM 10.4.2).
func nonblocking(a *ast.Assign) bool { return a.Nonblocking() }

// nonblockingDelay accepts only their delays: always_ff has one event control,
// and an intra-assignment event control would be a second (LRM 9.2.2.4).
func nonblockingDelay(a *ast.Assign) bool { return a.Nonblocking() && a.Control.Delay != nil }

// procedureRules checks what an always_comb, always_latch, always_ff or final
// procedure may contain (LRM 9.2.2, 9.2.3), and that a procedure is in a
// scope that has them (LRM 9.2).
func (c *checker) procedureRules(s *Scope, d ast.Decl) {
	switch d.(type) {
	case *ast.Initial, *ast.Always, *ast.Final:
		if s != nil && (s.Kind == ScopePackage || s.Kind == ScopeUnit) {
			c.errorf(diag.CodeInvalidStatement, "3.12.1, 9.2", d.Pos(), "a package or the compilation unit holds no procedures")
		}
	}
	switch n := d.(type) {
	case *ast.Always:
		switch n.Kind {
		case "always_comb", "always_latch":
			if t := timedIn(n.Body, nonblocking); t != nil {
				c.errorf(diag.CodeInvalidStatement, "9.2.2.2", t.Pos(), "%s has no blocking timing control", n.Kind)
			}
		case "always_ff":
			ts, ok := n.Body.(*ast.TimedStmt)
			if !ok || ts.Control == nil || !ts.Control.Star && len(ts.Control.Events) == 0 {
				c.errorf(diag.CodeInvalidStatement, "9.2.2.4", n.Pos(), "always_ff has an event control")
				return
			}
			if t := timedIn(ts.Body, nonblockingDelay); t != nil {
				c.errorf(diag.CodeInvalidStatement, "9.2.2.4", t.Pos(), "always_ff has no blocking timing control after its event control")
			}
		}
	case *ast.Final:
		if t := timedIn(n.Body, nil); t != nil {
			c.errorf(diag.CodeInvalidStatement, "9.2.3", t.Pos(), "a final procedure takes no time")
		}
	}
}

// argumentRules checks the formal arguments of a subroutine: ref belongs to an
// automatic one, and a default value has a type the argument takes (LRM 13.3,
// 13.5.3).
func (c *checker) argumentRules(s *Scope, lifetime string, args []ast.Arg, outOfBlock bool) {
	if s == nil {
		return
	}
	automatic := lifetime == "automatic" || outOfBlock
	for sc := s; sc != nil && !automatic && lifetime == ""; sc = sc.Parent {
		if sc.Kind == ScopeClass {
			automatic = true
		}
		if ct, ok := sc.Node.(*ast.Container); ok && ct.Lifetime == "automatic" {
			automatic = true
		}
	}
	for i := range args {
		a := &args[i]
		if a.Direction == ast.DirRef && !automatic {
			c.errorf(diag.CodeInvalidStatement, "13.5.2", a.Pos(), "ref argument %q needs an automatic subroutine", a.Name)
		}
		if a.DefaultExpr != nil && a.Type.Name != "" {
			ft, _ := c.m.ResolveType(s, &a.Type)
			x, _ := c.m.Query(s, a.DefaultExpr)
			if lit, isLit := unparen(a.DefaultExpr).(*ast.Literal); isLit && ft == String && (lit.Kind == ast.LitInt || lit.Kind == ast.LitReal) {
				c.errorf(diag.CodeIncompatibleTypes, "13.5.3", a.DefaultExpr.Pos(), "the default of %q is a number, but the argument is a string", a.Name)
			}
			if ft != nil && x != nil && !IsInvalid(ft) && !IsInvalid(x.Type()) && !unknownType(ft) && !unknownType(x.Type()) && !isTypeParam(Resolve(ft)) && len(a.UnpackedDims) == 0 {
				if Assignment(ft, x.Type()) == Incompatible {
					c.errorf(diag.CodeIncompatibleTypes, "13.5.3", a.DefaultExpr.Pos(), "the default of %q is %s, which does not convert to %s", a.Name, x.Type(), ft)
				}
			}
		}
	}
}

// eventOperand reports an event trigger or wait_order operand that is not an
// event (LRM 15.5.1, 15.5.4). An operand whose type is unknown passes.
func (c *checker) eventOperand(s *Scope, e ast.Expr, what string) {
	if s == nil || e == nil {
		return
	}
	x, ds := c.m.Query(s, e)
	if len(ds) > 0 || x == nil || IsInvalid(x.Type()) || unknownType(x.Type()) {
		return
	}
	switch Resolve(x.Type()).(type) {
	case *Integral, *PackedArray, *Enum, *Struct, *UnpackedArray, *DynamicArray, *Queue, *AssocArray:
		c.errorf(diag.CodeIncompatibleTypes, "15.5", e.Pos(), "the %s operand is %s, not an event", what, x.Type())
	}
}

// interprocessMethods are the methods of the built-in semaphore and mailbox
// classes with their argument counts, and whether they may block (LRM 15.3,
// 15.4).
var interprocessMethods = map[string]map[string]struct {
	lo, hi int
	blocks bool
}{
	"semaphore": {
		"new": {0, 1, false}, "put": {0, 1, false}, "get": {0, 1, true}, "try_get": {0, 1, false},
	},
	"mailbox": {
		"new": {0, 1, false}, "num": {0, 0, false}, "put": {1, 1, false}, "try_put": {1, 1, false},
		"get": {1, 1, true}, "try_get": {1, 1, false}, "peek": {1, 1, true}, "try_peek": {1, 1, false},
	},
}

// interprocessCall checks "s.method(args)" on a semaphore or mailbox: the
// method exists and takes that many arguments. It reports whether the method
// may block (LRM 15.3, 15.4).
func (c *checker) interprocessCall(s *Scope, call *ast.Call) (blocks, found bool) {
	m, ok := call.Func.(*ast.MemberSelect)
	if !ok || s == nil {
		return false, false
	}
	x, ds := c.m.Query(s, m.X)
	if len(ds) > 0 || x == nil || x.Type() == nil {
		return false, false
	}
	cl, ok := Resolve(x.Type()).(*Class)
	if !ok || builtinClasses[cl.Name] != cl.declared() {
		return false, false
	}
	methods := interprocessMethods[cl.Name]
	if methods == nil {
		return false, false
	}
	sig, known := methods[m.Member]
	if !known {
		c.errorf(diag.CodeInvalidExpression, syncClause(cl.Name), m.Pos(), "%s has no method %q", cl.Name, m.Member)
		return false, true
	}
	if n := len(call.Args); n < sig.lo || n > sig.hi {
		c.errorf(diag.CodeArgumentCount, syncClause(cl.Name), call.Pos(), "%s.%s takes %d to %d argument(s), not %d", cl.Name, m.Member, sig.lo, sig.hi, n)
	} else if cl.Elem != nil && len(call.Args) == 1 {
		// A typed mailbox carries one type: a message put in it converts to it,
		// and one taken out is read into a variable of that type (LRM 15.4).
		if a, ds := c.m.Query(s, call.Args[0]); len(ds) == 0 && a != nil && !unknownType(a.Type()) && !isTypeParam(Resolve(a.Type())) {
			switch m.Member {
			case "put", "try_put":
				if Assignment(cl.Elem, a.Type()) == Incompatible {
					c.errorf(diag.CodeIncompatibleTypes, "15.4", call.Args[0].Pos(), "%s cannot be put in a mailbox of %s", a.Type(), cl.Elem)
				}
			default:
				if !Equivalent(cl.Elem, a.Type()) {
					c.errorf(diag.CodeIncompatibleTypes, "15.4", call.Args[0].Pos(), "a mailbox of %s gives its message to a variable of that type, not %s", cl.Elem, a.Type())
				}
			}
		}
	}
	return sig.blocks, true
}

// syncClause is the clause of the built-in class name, semaphore or mailbox.
func syncClause(name string) string {
	if name == "semaphore" {
		return "15.3"
	}
	return "15.4"
}
