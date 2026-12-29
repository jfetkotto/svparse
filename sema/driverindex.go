package sema

import (
	"slices"

	"github.com/jfetkotto/svparse/v2/ast"
)

// An index with loop variables has a value in each iteration of the loops, in each
// instance and in each iteration of a generate loop around them. Nearly all are
// sums and products of the variables and constants, "i + N" or "i*W + j", so those,
// and "i ^ N" or "i << 1", are worked out with plain arithmetic, the constants evaluated once. Others go
// through the evaluator, which takes a few hundred times as long.

// indexExpr is an index in that form: a constant, a loop variable (by its place in
// the list of them), or an operator with two operands.
type indexExpr struct {
	op   string // "" for an operand
	v    int64
	loop int // -1 for a constant
	x, y *indexExpr
}

// maxPlainIndex bounds each value on the way to that of an indexExpr. All are of 0
// to it, so that neither the width of an operand, 32 bits with the loop variable
// (LRM 11.6.1), nor its sign (LRM 11.8.1) has a say.
const maxPlainIndex = 1<<31 - 1

// plainIndexes are es, written in s, as indexExprs, or nil if one is something else.
func (c *checker) plainIndexes(s *Scope, es []ast.Expr, vars []*Symbol) []*indexExpr {
	out := make([]*indexExpr, len(es))
	for i, e := range es {
		if out[i] = c.plainWhole(s, e, vars); out[i] == nil {
			return nil
		}
	}
	return out
}

// plainWhole is e, an expression with a width of its own, as an indexExpr, or nil.
func (c *checker) plainWhole(s *Scope, e ast.Expr, vars []*Symbol) *indexExpr {
	if len(loopVars(s, []ast.Expr{e})) == 0 {
		// It is evaluated as a whole.
		v, ok := c.evalIndex(s, e, nil)
		if !ok {
			return nil
		}
		return &indexExpr{v: v, loop: -1}
	}
	return c.plainIndex(s, e, vars)
}

// plainCondition is e, a condition, as an indexExpr that is not 0 where it is true, or
// nil. The operands of a comparison are as wide as the wider one, which with a loop
// variable is 32 bits or more, and those of "&&", "||" and "!" have widths of their own
// (LRM 11.6.1). A comparison is not taken as an operand of anything else, where it would
// be one bit.
func (c *checker) plainCondition(s *Scope, e ast.Expr, vars []*Symbol) *indexExpr {
	if len(loopVars(s, []ast.Expr{e})) == 0 {
		return c.plainWhole(s, e, vars)
	}
	switch x := unparen(e).(type) {
	case *ast.Unary:
		if x.Op == "!" {
			if y := c.plainCondition(s, x.X, vars); y != nil {
				return &indexExpr{op: "!", x: y, y: y}
			}
			return nil
		}
	case *ast.Binary:
		operand := c.plainCondition
		switch x.Op {
		case "&&", "||":
		case "==", "!=", "<", "<=", ">", ">=":
			operand = c.plainIndex
		default:
			return c.plainIndex(s, x, vars)
		}
		if l := operand(s, x.X, vars); l != nil {
			if r := operand(s, x.Y, vars); r != nil {
				return &indexExpr{op: x.Op, x: l, y: r}
			}
		}
		return nil
	}
	return c.plainIndex(s, e, vars)
}

func (c *checker) plainIndex(s *Scope, e ast.Expr, vars []*Symbol) *indexExpr {
	e = unparen(e)
	switch x := e.(type) {
	case *ast.Binary:
		switch x.Op {
		case "+", "-", "*", "/", "%", "&", "|", "^":
			if l := c.plainIndex(s, x.X, vars); l != nil {
				if r := c.plainIndex(s, x.Y, vars); r != nil {
					return &indexExpr{op: x.Op, x: l, y: r}
				}
			}
		}
		if x.Op == "<<" || x.Op == ">>" || x.Op == "<<<" || x.Op == ">>>" {
			// The amount has a width of its own (LRM 11.6.1), and what is shifted only
			// that of what is around it, unless it has a loop variable.
			if len(loopVars(s, []ast.Expr{x.X})) == 0 {
				return nil
			}
			if l := c.plainIndex(s, x.X, vars); l != nil {
				if r := c.plainWhole(s, x.Y, vars); r != nil {
					return &indexExpr{op: x.Op[:2], x: l, y: r}
				}
			}
		}
		return nil
	case *ast.Ident:
		sym := s.Lookup(x.Name).Symbol
		if i := slices.Index(vars, sym); i >= 0 && sym != nil {
			if !plainVariable(sym) {
				return nil // of another width
			}
			return &indexExpr{loop: i}
		}
	case *ast.Literal:
		if x.Kind != ast.LitInt {
			return nil // '1 is as wide as what is around it (LRM 5.7.1)
		}
	case *ast.ScopedName, *ast.MemberSelect:
	default:
		return nil
	}
	if v, ok := c.evalIndex(s, e, nil); ok && v >= 0 && v <= maxPlainIndex {
		return &indexExpr{v: v, loop: -1}
	}
	return nil
}

// plainVariable reports whether the loop variable v is of type int or integer.
func plainVariable(v *Symbol) bool {
	d, ok := v.Decl.(*ast.Variable)
	return !ok || !loopVariable(v) || (d.Type.Name == "int" || d.Type.Name == "integer") && len(d.Type.PackedDims) == 0
}

// value is that of e with the values at of the loop variables. ok is false if it, or
// one on the way to it, is not of 0 to maxPlainIndex.
func (e *indexExpr) value(at []int64) (v int64, ok bool) {
	switch {
	case e.op != "":
		x, xok := e.x.value(at)
		y, yok := e.y.value(at)
		if !xok || !yok {
			return 0, false
		}
		switch e.op {
		case "+":
			v = x + y
		case "-":
			v = x - y
		case "*":
			v = x * y // of two of 31 bits
		case "&":
			v = x & y
		case "|":
			v = x | y
		case "^":
			v = x ^ y
		case "<<", ">>":
			if y < 0 || y > 31 {
				return 0, false
			}
			if v = x << y; e.op == ">>" {
				v = x >> y
			}
		case "==":
			v = truthOf(x == y)
		case "!=":
			v = truthOf(x != y)
		case "<":
			v = truthOf(x < y)
		case "<=":
			v = truthOf(x <= y)
		case ">":
			v = truthOf(x > y)
		case ">=":
			v = truthOf(x >= y)
		case "&&":
			v = truthOf(x != 0 && y != 0)
		case "||":
			v = truthOf(x != 0 || y != 0)
		case "!":
			v = truthOf(x == 0)
		default:
			if y == 0 {
				return 0, false
			}
			if v = x / y; e.op == "%" {
				v = x % y
			}
		}
	case e.loop < 0:
		return e.v, true // one evaluated as a whole may be less than 0
	default:
		v = at[e.loop]
	}
	return v, v >= 0 && v <= maxPlainIndex
}

func truthOf(b bool) int64 {
	if b {
		return 1
	}
	return 0
}

// What the indexes with loop variables may cost. An index that a limit leaves
// without a value is not known, and nothing is reported for its sake. What one
// module costs has little say in what is reported in another: each write has values
// of its own, besides those that all writes of the design draw on.
const (
	// ownWork is the work there is for each write, in all the instances of a
	// design together, and sharedWork what all writes may do beyond that, of which
	// one may take sharedWorkOfWrite. A unit is about half a microsecond.
	ownWork           = 1 << 12
	sharedWork        = 1 << 20
	sharedWorkOfWrite = 1 << 18
	// textWork is as sharedWork for the check of the text of one design element, which
	// leaves to elaboration what it does not get to.
	textWork = 1 << 18
	// maxVariableSpans bounds the separate parts that the writes of one variable
	// come to in one instance.
	maxVariableSpans = 1 << 20
)

// work is what is left to do for one write.
type work struct {
	own, most int
	shared    *int
	out       bool // there was not as much as was asked for
}

// newWork is the work for one write, with shared for what all of them may take.
func newWork(shared *int) *work {
	return &work{own: ownWork, most: sharedWorkOfWrite, shared: shared}
}

// has reports whether there are n units left, and does not take them.
func (w *work) has(n int) bool {
	if w == nil || w.own >= n || w.most >= n && *w.shared >= n {
		return true
	}
	w.out = true
	return false
}

// do takes n units, and reports whether there were as many. There is no limit for a
// nil w.
func (w *work) do(n int) bool {
	switch {
	case w == nil:
		return true
	case w.own >= n:
		w.own -= n
	case w.most >= n && *w.shared >= n:
		w.most -= n
		*w.shared -= n
	default:
		w.out = true
	}
	return !w.out
}

// spend takes n from what is left of a limit, and reports whether there was as
// much. There is none if left is nil.
func spend(left *int, n int) bool {
	if left == nil {
		return true
	}
	*left -= n
	return *left >= 0
}

// addSpan is out with sp, as part of the last if it follows on from it: most loops
// come to one span.
func addSpan(out []span, sp span) []span {
	if n := len(out); n > 0 && out[n-1].add(sp) {
		return out
	}
	return append(out, sp)
}

// add makes a cover b too, and reports whether that is one span: they overlap or adjoin.
func (a *span) add(b span) bool {
	if b.lo > a.hi+1 || b.hi < a.lo-1 {
		return false
	}
	a.lo, a.hi = min(a.lo, b.lo), max(a.hi, b.hi)
	return true
}
