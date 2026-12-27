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
	// Unreached is for a branch of a condition that names no variable but whose
	// value is not known, and for any item of such a case.
	Unreached
)

// maybeConstant reports whether the condition e names no variable, so that
// elaboration may know its value.
func (m *Model) maybeConstant(s *Scope, e ast.Expr) bool {
	return e != nil && s != nil && !(&nameChecker{m: m}).nonConstant(s, e, nil)
}

// Decides reports whether n, written in s, is an if or a case whose condition
// may be constant, so that what is in it is not Reached.
func (m *Model) Decides(s *Scope, n ast.Node) bool {
	switch n := n.(type) {
	case *ast.If:
		return n.Pattern == nil && m.maybeConstant(s, n.Cond)
	case *ast.Case:
		if !m.maybeConstant(s, n.Subject) {
			return false
		}
		for i := range n.Items {
			for _, e := range n.Items[i].Exprs {
				if !m.maybeConstant(s, e) {
					return false
				}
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

// silent reports whether what is found of a stream is not for c to say: with no
// instance, whether its block is selected or its branch taken is not known.
func (c *checker) silent(s *Scope, reach Reach) bool {
	return reach == Unreached || (c.in == nil || c.in.undecided()) && (reach == ReachedHere || decided(s))
}

// streamAssign checks a streaming concatenation that is the source or target of
// the assignment of rhs to lhs.
func (c *checker) streamAssign(s *Scope, lhs, rhs ast.Expr, reach Reach) {
	if s == nil {
		return
	}
	to, unpack := lhs.(*ast.Streaming)
	from, pack := rhs.(*ast.Streaming)
	switch {
	case unpack:
		if !c.silent(s, reach) {
			c.unpackStream(s, to, rhs)
		}
	case pack:
		if x, _ := c.ask().Bind(s, lhs); x != nil {
			c.checkStream(s, x.Type(), from, reach)
		}
	}
}

// streams reports whether a side of an assignment is a streaming concatenation.
func streams(lhs, rhs ast.Expr) bool {
	_, to := lhs.(*ast.Streaming)
	_, from := rhs.(*ast.Streaming)
	return to || from
}

// streamStatement is streamAssign for the procedural assignment a. Only what is
// blocking was judged where it is written, evaluated or not.
func (c *checker) streamStatement(s *Scope, a *ast.Assign, reach Reach) {
	switch a.Op {
	case "=":
		c.streamAssign(s, a.LHS, a.RHS, reach)
	case "<=":
		if !c.silent(s, reach) {
			c.streamAssign(s, a.LHS, a.RHS, reach)
		}
	}
}

// continuousStream is streamAssign for the continuous assignment a.
func (c *checker) continuousStream(s *Scope, a *ast.Assign, reach Reach) {
	if !c.silent(s, reach) {
		c.streamAssign(s, a.LHS, a.RHS, reach)
	}
}

// streamValue is streamAssign for the initializer of v.
func (c *checker) streamValue(s *Scope, v *ast.Variable, reach Reach) {
	if st, ok := v.InitialExpr.(*ast.Streaming); ok {
		if t := c.ask().declType(s, v); t != nil {
			c.checkStream(s, t, st, reach)
		}
	}
}

// checkStream reports a streaming concatenation wider than the fixed-size
// variable it is packed into (LRM 11.4.14). A width that is not known skips the
// check. A stream of integral values in an integral variable is judged where it
// is written, evaluated or not; other streams only where they are evaluated.
func (c *checker) checkStream(s *Scope, target Type, st *ast.Streaming, reach Reach) {
	if s != nil {
		c.streamOperands(s, st)
	}
	if s == nil {
		return
	}
	to, from := streamedType(target), c.streamed(s, st)
	if !to.exact || !from.ok || from.bits <= to.bits || !(from.integral && to.integral) && c.silent(s, reach) {
		return
	}
	c.errorf(diag.CodeInvalidExpression, "11.4.14.3", st.Pos(), "the stream is %d bits wide and does not fit the %d-bit target", from.bits, to.bits)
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
	st, ok := e.(*ast.Streaming)
	if !ok {
		if _, with := e.(*ast.WithRange); with {
			return streamWidth{}
		}
		x, _ := c.ask().Bind(s, e)
		if x == nil {
			return streamWidth{}
		}
		return streamedType(x.Type())
	}
	w := streamWidth{ok: true, exact: true, integral: true}
	for _, el := range st.Elems {
		of := c.streamed(s, el)
		if _, nested := el.(*ast.Streaming); nested {
			of.integral = false
		}
		w = w.plus(of)
	}
	return w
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
