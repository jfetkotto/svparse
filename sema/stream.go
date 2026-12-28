package sema

import (
	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
)

// Reach says what is known of whether an assignment is run. LRM 11.4.14.3 makes a
// stream of the wrong width an error and says nothing of code that is not run, so
// what follows is a choice, and slang's too. A generate block that is not
// selected, and a branch that a constant condition does not take, is how one
// module is written for several widths: each instance has its own answer, so what
// is there is reported only by an instance that has the block or takes the branch
// (see silent). Nothing else counts: code after a return, or in a loop that never
// runs, is reported like any other.
type Reach uint8

const (
	// Reached is for what is in no such block or branch.
	Reached Reach = iota
	// ReachedHere is for a branch of a constant condition, which this instance
	// takes.
	ReachedHere
	// Unreached is for a branch that this instance does not take, or of a
	// condition that is constant but whose value is not known.
	Unreached
)

// maybeConstant reports whether elaboration may know the value of the condition
// e: it names no variable, or none in what decides whether the rest of it is
// evaluated (LRM 11.4.7, 11.4.11), as in "DEBUG && valid".
func (m *Model) maybeConstant(s *Scope, e ast.Expr) bool {
	switch x := unparen(e).(type) {
	case *ast.Unary:
		if x.Op == "!" {
			return m.maybeConstant(s, x.X)
		}
	case *ast.Binary:
		if x.Op == "&&" || x.Op == "||" || x.Op == "->" {
			return m.maybeConstant(s, x.X)
		}
	case *ast.Conditional:
		return m.maybeConstant(s, x.Cond)
	}
	return e != nil && s != nil && !(&nameChecker{m: m}).nonConstant(s, e, nil)
}

// Decides reports whether n, written in s, is an if or a case whose condition
// may be constant, so that what is in it is not Reached. The items of a case are
// compared in turn until one matches (LRM 12.5), so only the first has to be.
func (m *Model) Decides(s *Scope, n ast.Node) bool {
	switch n := n.(type) {
	case *ast.If:
		return n.Pattern == nil && m.maybeConstant(s, n.Cond)
	case *ast.Case:
		if n.Matches || !m.maybeConstant(s, n.Subject) {
			return false
		}
		for i := range n.Items {
			if exprs := n.Items[i].Exprs; len(exprs) > 0 && !n.Items[i].Default {
				return m.maybeConstant(s, exprs[0])
			}
		}
		return true
	}
	return false
}

// decidedIn is the assignments and variables in root, written in s, that are in
// something that Decides whether they are run. A statement is asked about only
// for a stream, of which there are few, so this is worked out once for each
// statement that holds one, and nothing is noted on the way to the others.
func (m *Model) decidedIn(s *Scope, root ast.Stmt) map[ast.Node]bool {
	found := map[ast.Node]bool{}
	type open struct {
		s       *Scope
		decided bool
	}
	at := []open{{s: s}}
	ast.Inspect(root, func(x ast.Node) bool {
		if x == nil {
			at = at[:len(at)-1]
			return false
		}
		in := at[len(at)-1]
		switch x.(type) {
		case *ast.Assign, *ast.Variable:
			if in.decided {
				found[x] = true
			}
		}
		if own, ok := m.ScopeOf(x); ok {
			in.s = own
		}
		in.decided = in.decided || m.Decides(in.s, x)
		at = append(at, in)
		return true
	})
	return found
}

// decided reports whether s is in a generate block.
func decided(s *Scope) bool {
	for ; s != nil; s = s.Parent {
		if s.Kind == ScopeGenerate {
			return true
		}
	}
	return false
}

// ofInstance reports whether c judges with the values of an instance.
func (c *checker) ofInstance() bool { return c.in != nil && !c.in.undecided() }

// silent reports whether what is found of a stream is not for c to say: with no
// instance, whether its block is selected or its branch taken is not known.
func (c *checker) silent(s *Scope, reach Reach) bool {
	return reach == Unreached || !c.ofInstance() && (reach == ReachedHere || decided(s))
}

// streamAssign checks a streaming concatenation that is the source or target of
// the assignment of rhs to lhs.
func (c *checker) streamAssign(s *Scope, lhs, rhs ast.Expr, reach Reach) {
	if s == nil {
		return
	}
	to, unpack := unparen(lhs).(*ast.Streaming)
	from, pack := unparen(rhs).(*ast.Streaming)
	switch {
	case unpack:
		if !c.silent(s, reach) {
			c.unpackStream(s, to, rhs)
		} else if c.ofInstance() {
			c.streamOperands(s, to)
		}
	case pack:
		c.streamOperands(s, from)
		if c.silent(s, reach) {
			return
		}
		c.checkStream(s, c.operandType(s, lhs), from)
	}
}

// isStream reports whether e is a streaming concatenation, in parentheses or not.
func isStream(e ast.Expr) bool {
	_, ok := unparen(e).(*ast.Streaming)
	return ok
}

// streams reports whether a side of an assignment is a streaming concatenation.
func streams(lhs, rhs ast.Expr) bool {
	return isStream(lhs) || isStream(rhs)
}

// streamStatement is streamAssign for the procedural assignment a. The operands of
// a blocking one are judged where it is written, those of a nonblocking one where
// its width is.
func (c *checker) streamStatement(s *Scope, a *ast.Assign, reach Reach) {
	if a.Op == "=" || a.Op == "<=" && (c.ofInstance() || !c.silent(s, reach)) {
		c.streamAssign(s, a.LHS, a.RHS, reach)
	}
}

// continuousStream is streamAssign for the continuous assignment a.
func (c *checker) continuousStream(s *Scope, a *ast.Assign, reach Reach) {
	if !c.silent(s, reach) {
		c.streamAssign(s, a.LHS, a.RHS, reach)
	}
}

// streamValue is streamAssign for the initializer of v. That of a static variable
// is run whether its block is or not (LRM 6.21), so one of integral values that is
// too wide whatever the parameters are is reported in a branch that is not taken
// too: where it is written, or by the instances that have the generate block. That
// of an automatic variable is as well: it is wrong in any design that runs it.
func (c *checker) streamValue(s *Scope, v *ast.Variable, reach Reach) {
	st, ok := unparen(v.InitialExpr).(*ast.Streaming)
	if !ok || s == nil {
		return
	}
	c.streamOperands(s, st)
	if !c.silent(s, reach) {
		if t := c.ask().declType(s, v); t != nil {
			c.checkStream(s, t, st)
		}
		return
	}
	if decided(s) != c.ofInstance() {
		return
	}
	any := &checker{m: c.m, in: c.m.undecided(), quiet: c.quiet}
	if t := any.ask().declType(s, v); t != nil && IsIntegral(t) && any.streamed(s, st).integral {
		any.checkStream(s, t, st)
		c.set.AddAll(any.set.Sorted())
	}
}

// checkStream reports a streaming concatenation wider than the fixed-size
// variable it is packed into (LRM 11.4.14). A width that is not known skips the
// check.
func (c *checker) checkStream(s *Scope, target Type, st *ast.Streaming) {
	to, from := streamedType(target), c.streamed(s, st)
	if !to.exact || !from.ok || from.bits <= to.bits {
		return
	}
	c.errorf(diag.CodeInvalidExpression, "11.4.14", st.Pos(), "the stream is %d bits wide and does not fit the %d-bit target", from.bits, to.bits)
}

// unpackStream reports a source with fewer bits than the streaming concatenation
// st it is unpacked into needs (LRM 11.4.14.3).
func (c *checker) unpackStream(s *Scope, st *ast.Streaming, source ast.Expr) {
	c.streamOperands(s, st)
	to, from := c.streamed(s, st), c.streamed(s, source)
	if to.ok && from.exact && from.bits < to.bits {
		c.errorf(diag.CodeInvalidExpression, "11.4.14.3", source.Pos(), "the source is %d bits wide, but the stream it is unpacked into needs %d", from.bits, to.bits)
	}
}

// streamWidth is how many bits a value has in a stream (LRM 11.4.14.1). It is ok
// if it has a fixed size, and exact if that is known: where it rests on a
// parameter with no value, bits is the least it can be. integral is set for
// integral values alone.
type streamWidth struct {
	bits                int
	ok, exact, integral bool
}

// plus is the width of a value of width w followed by one of width o.
func (w streamWidth) plus(o streamWidth) streamWidth {
	if !w.ok || !o.ok || w.bits > maxBitCount-o.bits {
		return streamWidth{}
	}
	return streamWidth{w.bits + o.bits, true, w.exact && o.exact, w.integral && o.integral}
}

// streamed is the width of e in a stream: that of all in it, for one that is a
// stream.
func (c *checker) streamed(s *Scope, e ast.Expr) streamWidth {
	st, ok := unparen(e).(*ast.Streaming)
	if !ok {
		if _, with := e.(*ast.WithRange); with {
			return streamWidth{}
		}
		return streamedType(c.operandType(s, e))
	}
	w := streamWidth{ok: true, exact: true, integral: true}
	for _, el := range st.Elems {
		of := c.streamed(s, el)
		if isStream(el) {
			of.integral = false
		}
		w = w.plus(of)
	}
	return w
}

// operandType is the type of e, or nil. Code in no design element, a class of the
// compilation unit, say, may name a signal of an instance (LRM 23.6), but has no
// place in the hierarchy to find that instance from: the name is then typed with
// the defaults of its module, which the instance may override. The type is there
// the one it has whatever the parameters are.
func (c *checker) operandType(s *Scope, e ast.Expr) Type {
	outside := c.in != nil && !c.in.undecided() && c.in.env.instanceOf() == nil
	met := c.in != nil && c.in.hierarchical
	if outside {
		c.in.hierarchical = false
	}
	x, _ := c.ask().Bind(s, e)
	if outside {
		if c.in.hierarchical {
			x, _ = c.m.undecided().Bind(s, e)
		}
		c.in.hierarchical = c.in.hierarchical || met
	}
	if x == nil {
		return nil
	}
	return x.Type()
}

// streamedType is the width of a value of type t in a stream.
func streamedType(t Type) streamWidth {
	var memo typeMemo[Type, streamWidth]
	return streamedIn(t, 0, &memo)
}

func streamedIn(t Type, depth int, memo *typeMemo[Type, streamWidth]) streamWidth {
	if t == nil || depth > maxDepth {
		return streamWidth{}
	}
	if IsIntegral(t) {
		if n, ok := Bits(t); ok {
			return streamWidth{n, true, true, true}
		}
		if openSize(t) {
			return streamWidth{1, true, false, true}
		}
		return streamWidth{}
	}
	var w streamWidth
	switch t := Resolve(t).(type) {
	case *UnpackedArray:
		w = streamedIn(t.Elem, depth+1, memo)
		if t.Range.open() {
			w.exact = false
		} else if n := t.Range.Size(); w.ok && n > maxBitCount/max(w.bits, 1) {
			return streamWidth{}
		} else {
			w.bits *= n
		}
	case *Struct:
		if r, ok := memo.get(t); ok {
			return r
		}
		w = streamWidth{ok: true, exact: true}
		for _, m := range t.Members {
			w = w.plus(streamedIn(m.Type, depth+1, memo))
		}
		w = memo.put(t, w)
	case *Union:
		if t.Tagged || len(t.Members) == 0 {
			return streamWidth{}
		}
		w = streamedIn(t.Members[0].Type, depth+1, memo)
	}
	w.integral = false
	return w
}

// streamOperands checks what a streaming operator is given: a positive
// constant slice size, and operands that are not real (LRM 11.4.14).
func (c *checker) streamOperands(s *Scope, st *ast.Streaming) {
	size := st.SliceSize
	if toe, ok := size.(*ast.TypeOrExpr); ok {
		if s.ClassifyName(toe) == NameType {
			size = nil
		} else {
			size = toe.X
		}
	}
	switch sz := size.(type) {
	case nil, *ast.TypeExpr:
	default:
		v, ds := c.ask().Eval(s, sz)
		if len(ds) == 0 && !v.Invalid() && v.Kind == ConstInt {
			if n, ok := v.Int64(); ok && n < 1 {
				c.errorf(diag.CodeInvalidExpression, "11.4.14.2", sz.Pos(), "the slice size of a streaming operator is positive")
			}
		} else {
			nonConst := false
			ast.Inspect(sz, func(x ast.Node) bool {
				if id, ok := x.(*ast.Ident); ok {
					if sym := s.Lookup(id.Name).Symbol; sym != nil && (sym.Kind == SymVariable || sym.Kind == SymNet) {
						nonConst = true
					}
				}
				return !nonConst
			})
			if nonConst {
				c.errorf(diag.CodeInvalidExpression, "11.4.14.2", sz.Pos(), "the slice size of a streaming operator is constant")
			}
		}
	}
	for _, el := range st.Elems {
		if _, with := el.(*ast.WithRange); with {
			continue
		}
		if be, _ := c.ask().Bind(s, el); be != nil && IsReal(be.Type()) {
			c.errorf(diag.CodeInvalidExpression, "11.4.14", el.Pos(), "a real value cannot be streamed")
		}
	}
}
