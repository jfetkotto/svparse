package sema

import (
	"strconv"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
)

// assertionRules checks a property or sequence declaration, or a concurrent
// assertion, against LRM chapter 16: operand counts of instances, constant
// delays and repetition counts, which operators take which ranges, and where
// disable iff, a clock and expect are allowed.
func (c *nameChecker) assertionRules(s *Scope, n ast.Node) {
	if s == nil || c.suppress > 0 {
		return
	}
	if d, ok := n.(*ast.ConcurrentAssert); ok && d.Spec != nil {
		ast.Inspect(d.Spec, func(x ast.Node) bool {
			c.overlapAcrossClocks(x)
			return true
		})
	}
	switch d := n.(type) {
	case *ast.SequenceDecl:
		formals := portNames(d.Ports)
		c.sequenceOperators(s, d.Body, formals)
		c.assertionCalls(s, d.Body, formals)
		ast.Inspect(d.Body, func(x ast.Node) bool {
			if dis, ok := x.(*ast.DisableIff); ok {
				c.assertErr(dis.Pos(), "disable iff is not allowed in a sequence (LRM 16.15)")
			}
			return true
		})
		if refersTo(d.Body, d.Name) {
			c.assertErr(d.Pos(), "sequence "+d.Name+" instantiates itself (LRM 16.8.2)")
		}
	case *ast.PropertyDecl:
		ast.Inspect(d.Body, func(x ast.Node) bool {
			c.overlapAcrossClocks(x)
			return true
		})
		formals := portNames(d.Ports)
		c.sequenceOperators(s, d.Body, formals)
		c.assertionCalls(s, d.Body, formals)
		c.propertyOperators(d.Body)
		if refersTo(d.Body, d.Name) && !advancesClock(d.Body) {
			c.assertErr(d.Pos(), "recursive property "+d.Name+" needs a clock advance before the recursive call (LRM 16.12.17)")
		}
	case *ast.ConcurrentAssert:
		if d.Spec == nil {
			return
		}
		c.sequenceOperators(s, d.Spec, nil)
		c.assertionCalls(s, d.Spec, nil)
		c.propertyOperators(d.Spec)
		c.nestedDisable(s, d.Spec)
	}
}

func (c *nameChecker) assertErr(at ast.Position, msg string) {
	c.set.Add(diag.Diagnostic{Code: diag.CodeInvalidExpression, Severity: diag.Error, Range: at, Message: msg})
}

func portNames(ports []ast.Arg) map[string]bool {
	m := map[string]bool{}
	for _, p := range ports {
		m[p.Name] = true
	}
	return m
}

// refersTo reports whether e names or calls name.
func refersTo(e ast.Expr, name string) bool {
	found := false
	ast.Inspect(e, func(x ast.Node) bool {
		if id, ok := x.(*ast.Ident); ok && id.Name == name {
			found = true
		}
		return !found
	})
	return found
}

// advancesClock reports whether a property has a temporal step, so a recursive
// call in it comes at a later tick (LRM 16.12.17).
func advancesClock(e ast.Expr) bool {
	found := false
	ast.Inspect(e, func(x ast.Node) bool {
		switch n := x.(type) {
		case *ast.SeqDelay:
			found = true
		case *ast.PropPrefix:
			if n.Op == "nexttime" || n.Op == "s_nexttime" {
				found = true
			}
		case *ast.Binary:
			if n.Op == "|=>" || n.Op == "#=#" {
				found = true
			}
		}
		return !found
	})
	return found
}

// nonConstant reports an expression that names a variable, which cannot give
// a constant count (LRM 16.7, 16.9.2).
func (c *nameChecker) nonConstant(s *Scope, e ast.Expr, formals map[string]bool) bool {
	bad := false
	ast.Inspect(e, func(x ast.Node) bool {
		if id, ok := x.(*ast.Ident); ok && !formals[id.Name] {
			if sym := s.Lookup(id.Name).Symbol; sym != nil && (sym.Kind == SymVariable || sym.Kind == SymNet || sym.Kind == SymPort) {
				if v, isVar := sym.Decl.(*ast.Variable); !isVar || !v.Const {
					bad = true
				}
			}
		}
		return !bad
	})
	return bad
}

func (c *nameChecker) constRange(s *Scope, lo, hi ast.Expr) (int64, int64, bool) {
	if lo == nil || hi == nil {
		return 0, 0, false
	}
	if l, ok := hi.(*ast.Literal); ok && l.Kind == ast.LitUnbounded {
		return 0, 0, false
	}
	a, _ := c.m.Eval(s, lo, nil)
	b, _ := c.m.Eval(s, hi, nil)
	if a.Kind != ConstInt || b.Kind != ConstInt {
		return 0, 0, false
	}
	x, ok1 := a.Int64()
	y, ok2 := b.Int64()
	return x, y, ok1 && ok2
}

// sequenceOperators checks the delays and repetitions of an expression.
func (c *nameChecker) sequenceOperators(s *Scope, e ast.Expr, formals map[string]bool) {
	ast.Inspect(e, func(x ast.Node) bool {
		switch n := x.(type) {
		case *ast.SeqDelay:
			for _, b := range []ast.Expr{n.Min, n.Max} {
				if b != nil && c.nonConstant(s, b, formals) {
					c.assertErr(b.Pos(), "a cycle delay is a constant expression (LRM 16.7)")
				}
			}
			if lo, hi, ok := c.constRange(s, n.Min, n.Max); ok && lo > hi {
				c.assertErr(n.Pos(), "the range of a cycle delay runs from low to high (LRM 16.7)")
			}
		case *ast.SeqRepeat:
			for _, b := range []ast.Expr{n.Min, n.Max} {
				if b != nil && c.nonConstant(s, b, formals) {
					c.assertErr(b.Pos(), "a repetition count is a constant expression (LRM 16.9.2)")
				}
			}
			if lo, hi, ok := c.constRange(s, n.Min, n.Max); ok && lo > hi {
				c.assertErr(n.Pos(), "the range of a repetition runs from low to high (LRM 16.9.2)")
			}
		case *ast.Call:
			c.sampledArgs(s, n, formals)
		case *ast.MemberSelect:
			if id, ok := n.X.(*ast.Ident); ok && n.Member != "triggered" && n.Member != "matched" && !formals[id.Name] {
				if sym := s.Lookup(id.Name).Symbol; sym != nil {
					if _, isSeq := sym.Decl.(*ast.SequenceDecl); isSeq {
						c.assertErr(n.Pos(), "a sequence has the methods triggered and matched, not "+n.Member+" (LRM 16.13.6)")
					}
				}
			}
		}
		return true
	})
}

// sampledArgs checks the count argument of $past (LRM 16.9.3).
func (c *nameChecker) sampledArgs(s *Scope, n *ast.Call, formals map[string]bool) {
	id, ok := n.Func.(*ast.Ident)
	if !ok || id.Name != "$past" || len(n.Args) < 2 || n.Args[1] == nil {
		return
	}
	if c.nonConstant(s, n.Args[1], formals) {
		c.assertErr(n.Args[1].Pos(), "the number of ticks of $past is a constant expression (LRM 16.9.3)")
		return
	}
	if v, _ := c.m.Eval(s, n.Args[1], nil); v.Kind == ConstInt {
		if k, ok := v.Int64(); ok && k < 1 {
			c.assertErr(n.Args[1].Pos(), "the number of ticks of $past is at least 1 (LRM 16.9.3)")
		}
	}
}

// assertionCalls checks the instances of sequences and properties: the number
// of actual arguments, and that a sequence is not given for a typed one.
func (c *nameChecker) assertionCalls(s *Scope, e ast.Expr, formals map[string]bool) {
	ast.Inspect(e, func(x ast.Node) bool {
		call, ok := x.(*ast.Call)
		if !ok {
			return true
		}
		id, ok := call.Func.(*ast.Ident)
		if !ok || formals[id.Name] {
			return true
		}
		sym := s.Lookup(id.Name).Symbol
		if sym == nil {
			return true
		}
		var ports []ast.Arg
		switch d := sym.Decl.(type) {
		case *ast.SequenceDecl:
			ports = d.Ports
		case *ast.PropertyDecl:
			ports = d.Ports
		default:
			return true
		}
		required := 0
		for _, p := range ports {
			if p.DefaultExpr == nil && len(p.Default) == 0 {
				required++
			}
		}
		if len(call.Args) > len(ports) || len(call.Args) < required {
			c.assertErr(call.Pos(), id.Name+" takes "+strconv.Itoa(len(ports))+" argument(s), not "+strconv.Itoa(len(call.Args))+" (LRM 16.8.2)")
			return true
		}
		for i, a := range call.Args {
			if i >= len(ports) {
				break
			}
			switch ports[i].Type.Name {
			case "", "sequence", "property", "untyped":
				continue
			}
			switch a.(type) {
			case *ast.SeqDelay, *ast.SeqRepeat:
				c.assertErr(a.Pos(), "a sequence cannot be the argument of the typed formal "+ports[i].Name+" (LRM 16.8.2)")
			}
		}
		return true
	})
}

// propertyOperators checks the ranges of the temporal prefix operators
// (LRM 16.12.11).
func (c *nameChecker) propertyOperators(e ast.Expr) {
	ast.Inspect(e, func(x ast.Node) bool {
		n, ok := x.(*ast.PropPrefix)
		if !ok {
			return true
		}
		unbounded := n.Range && func() bool { l, ok := n.Max.(*ast.Literal); return ok && l.Kind == ast.LitUnbounded }()
		switch n.Op {
		case "eventually":
			if !n.Range || unbounded {
				c.assertErr(n.Pos(), "the weak eventually operator needs a bounded range (LRM 16.12.13)")
			}
		case "s_always":
			if !n.Range || unbounded {
				c.assertErr(n.Pos(), "the strong always operator needs a bounded range (LRM 16.12.11)")
			}
		}
		return true
	})
}

// nestedDisable reports a disable iff in an assertion whose property already
// has one (LRM 16.15).
func (c *nameChecker) nestedDisable(s *Scope, spec ast.Expr) {
	has := false
	ast.Inspect(spec, func(x ast.Node) bool {
		if _, ok := x.(*ast.DisableIff); ok {
			has = true
		}
		return !has
	})
	if !has {
		return
	}
	ast.Inspect(spec, func(x ast.Node) bool {
		var name string
		switch n := x.(type) {
		case *ast.Ident:
			name = n.Name
		case *ast.Call:
			if id, ok := n.Func.(*ast.Ident); ok {
				name = id.Name
			}
		}
		if name == "" {
			return true
		}
		if sym := s.Lookup(name).Symbol; sym != nil {
			if p, ok := sym.Decl.(*ast.PropertyDecl); ok {
				inner := false
				ast.Inspect(p.Body, func(y ast.Node) bool {
					if _, ok := y.(*ast.DisableIff); ok {
						inner = true
					}
					return !inner
				})
				if inner {
					c.assertErr(x.Pos(), "disable iff cannot be nested in property "+name+", which has its own (LRM 16.15)")
				}
			}
		}
		return true
	})
}

// clockRule reports a concurrent assertion at module level that has no clock:
// none in its own specification and no default clocking around it (LRM 16.14.7).
func (c *checker) clockRule(s *Scope, n *ast.AssertionItem) {
	body := n.Body
	if l, ok := body.(*ast.Labeled); ok {
		body = l.Body
	}
	ca, ok := body.(*ast.ConcurrentAssert)
	if !ok || ca.Spec == nil || s == nil {
		return
	}
	switch s.Kind {
	case ScopeModule, ScopeInterface, ScopeProgram:
	default:
		return
	}
	clocked := false
	ast.Inspect(ca.Spec, func(x ast.Node) bool {
		switch v := x.(type) {
		case *ast.ClockedProp:
			clocked = true
		case *ast.Ident:
			// A named property or sequence may carry its own clock, and so
			// may any name this layer cannot see through.
			if sym := s.Lookup(v.Name).Symbol; sym == nil || !isValueKind(sym.Kind) {
				clocked = true
			}
		case *ast.Call:
			if id, ok := v.Func.(*ast.Ident); ok && !isSystemName(id.Name) {
				clocked = true
			}
		case *ast.TypeOrExpr:
			return true
		}
		return !clocked
	})
	if clocked {
		return
	}
	for sc := s; sc != nil; sc = sc.Parent {
		if hasDefaultClocking(sc.Node) {
			return
		}
	}
	c.errorf(diag.CodeInvalidExpression, ca.Pos(), "this assertion has no clock: write one or declare a default clocking (LRM 16.14.7)")
}

func isSystemName(n string) bool { return len(n) > 0 && n[0] == '$' }

func hasDefaultClocking(n ast.Node) bool {
	ct, ok := n.(*ast.Container)
	if !ok {
		return false
	}
	for _, d := range ct.Body {
		switch cl := d.(type) {
		case *ast.Clocking:
			if cl.Default {
				return true
			}
		case *ast.DefaultClocking:
			return true
		}
	}
	return false
}

// overlapAcrossClocks reports "a |-> @(clk2) b": an overlapping implication
// cannot change the clock between its sides (LRM 16.13).
func (c *nameChecker) overlapAcrossClocks(x ast.Node) {
	if b, ok := x.(*ast.Binary); ok && (b.Op == "|->" || b.Op == "->") {
		if _, clocked := b.Y.(*ast.ClockedProp); clocked && b.Op == "|->" {
			c.assertErr(b.Pos(), "a multiclocked property uses |=> where the clock changes (LRM 16.13)")
		}
	}
}
