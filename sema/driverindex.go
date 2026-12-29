package sema

import (
	"github.com/jfetkotto/svparse/v2/ast"
)

// An index with loop variables has a value in each iteration of the loops, in each
// instance and in each iteration of a generate loop around them. Nearly all are
// sums and products of the variables and constants, "i + N" or "i*W + j", so those,
// and "i ^ N", are worked out with plain arithmetic, the constants evaluated once. Others go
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
	for _, v := range vars {
		if d, ok := v.Decl.(*ast.Variable); ok && loopVariable(v) && (d.Type.Name != "int" && d.Type.Name != "integer" || len(d.Type.PackedDims) > 0) {
			return nil // of another width
		}
	}
	out := make([]*indexExpr, len(es))
	for i, e := range es {
		if len(loopVars(s, []ast.Expr{e})) == 0 {
			// Its width is its own, so it is evaluated as a whole.
			v, ok := c.evalIndex(s, e, nil)
			if !ok {
				return nil
			}
			out[i] = &indexExpr{v: v, loop: -1}
		} else if out[i] = c.plainIndex(s, e, vars); out[i] == nil {
			return nil
		}
	}
	return out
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
		return nil
	case *ast.Ident:
		sym := s.Lookup(x.Name).Symbol
		for i, v := range vars {
			if v == sym {
				return &indexExpr{loop: i}
			}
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

// What the indexes with loop variables may cost. An index that a limit leaves
// without a value is not known, and nothing is reported for its sake. What one
// module costs has little say in what is reported in another: each write has values
// of its own, besides those that all writes of the design draw on.
const (
	// ownWork is the work there is for each write, in all the instances of a
	// design together, and sharedWork what all writes may do beyond that, of which
	// one may take sharedWorkOfWrite. A unit is about half a microsecond.
	ownWork           = 1 << 13
	sharedWork        = 1 << 20
	sharedWorkOfWrite = 1 << 18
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

// do takes n units, and reports whether there were as many. There is no limit for a
// nil w, which is for the check of the source: that looks at each write once.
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
	if n := len(out); n > 0 && sp.lo >= out[n-1].lo && sp.lo <= out[n-1].hi+1 {
		out[n-1].hi = max(out[n-1].hi, sp.hi)
		return out
	}
	return append(out, sp)
}
