package sema

import (
	"fmt"
	"strings"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/internal/ident"
	"github.com/jfetkotto/svparse/v2/svint"
)

// Which part of a variable a write covers, so that two writes of parts are
// compared (LRM 11.5.3): "a[0]" twice conflicts, "a[0]" and "a[1]" do not.
// slang unrolls loops to find the elements each iteration writes; here an index
// with a loop variable takes every value the loop gives it.

// maxIndexValues bounds the values an index is worked out for.
const maxIndexValues = 4096

// span is an inclusive range of indexes.
type span struct{ lo, hi int64 }

// step is one select of a write's static prefix, from the variable out: a
// member, a set of index ranges, the end of the prefix (an index that is not
// constant: everything below), or an index that could not be worked out.
type step struct {
	member  string
	spans   []span
	end     bool
	unknown bool
}

// writePath is the steps of e, a write of part of a variable.
func (c *checker) writePath(s *Scope, e ast.Expr) []step {
	var chain []ast.Expr
	for x := e; ; {
		switch y := x.(type) {
		case *ast.Paren:
			x = y.X
			continue
		case *ast.Index:
			chain = append(chain, y)
			x = y.X
			continue
		case *ast.RangeSelect:
			chain = append(chain, y)
			x = y.X
			continue
		case *ast.MemberSelect:
			chain = append(chain, y)
			x = y.X
			continue
		}
		break
	}
	var path []step
	for i := len(chain) - 1; i >= 0; i-- {
		var st step
		switch x := chain[i].(type) {
		case *ast.MemberSelect:
			st.member = x.Member
		case *ast.Index:
			if !staticSelect(s, x.Index) {
				st.end = true
			} else if vs, ok := c.indexValues(s, x.Index); ok {
				for _, v := range vs {
					st.spans = append(st.spans, span{v, v})
				}
			} else {
				st.unknown = true
			}
		case *ast.RangeSelect:
			if !staticSelect(s, x.Left) || !staticSelect(s, x.Right) {
				st.end = true
			} else if sp, ok := c.rangeSpans(s, x); ok {
				st.spans = sp
			} else {
				st.unknown = true
			}
		}
		path = append(path, st)
		if st.end || st.unknown {
			break
		}
	}
	return path
}

// rangeSpans is the indexes a part-select covers, for each value of the loop
// variables in it.
func (c *checker) rangeSpans(s *Scope, x *ast.RangeSelect) ([]span, bool) {
	var out []span
	ok := c.eachLoopValue(s, []ast.Expr{x.Left, x.Right}, func(env *Env) bool {
		l, lok := c.evalIndex(s, x.Left, env)
		r, rok := c.evalIndex(s, x.Right, env)
		if !lok || !rok {
			return false
		}
		switch x.Kind {
		case ast.RangePlus:
			r = l + r - 1
		case ast.RangeMinus:
			l, r = l-r+1, l
		}
		out = append(out, span{min(l, r), max(l, r)})
		return true
	})
	return out, ok
}

// indexValues is the values index e takes, for each value of the loop
// variables in it.
func (c *checker) indexValues(s *Scope, e ast.Expr) ([]int64, bool) {
	var out []int64
	ok := c.eachLoopValue(s, []ast.Expr{e}, func(env *Env) bool {
		v, ok := c.evalIndex(s, e, env)
		out = append(out, v)
		return ok
	})
	return out, ok
}

func (c *checker) evalIndex(s *Scope, e ast.Expr, env *Env) (int64, bool) {
	if e == nil {
		return 0, false
	}
	if c.in != nil && c.in.undecided() {
		if env == nil {
			env = c.in.env
		}
		env.open = true
	}
	v, ds := c.m.eval(s, e, env, c.quiet)
	if len(ds) != 0 || v.Kind != ConstInt || !v.Int.IsKnown() {
		return 0, false
	}
	return v.Int64()
}

// eachLoopValue calls f with an environment for each combination of the values
// of the loop variables named in es, or once with none if there are none. It
// is false if a loop's values cannot be worked out, there are too many, or f
// is false.
func (c *checker) eachLoopValue(s *Scope, es []ast.Expr, f func(*Env) bool) bool {
	var vars []*Symbol
	for _, e := range es {
		ast.Inspect(e, func(n ast.Node) bool {
			if id, ok := n.(*ast.Ident); ok {
				if sym := s.Lookup(id.Name).Symbol; sym != nil && (sym.Kind == SymLoopVar || loopVariable(sym)) {
					for _, v := range vars {
						if v == sym {
							return true
						}
					}
					vars = append(vars, sym)
				}
			}
			return true
		})
	}
	if len(vars) == 0 {
		return f(nil)
	}
	values := make([][]int64, len(vars))
	total := 1
	for i, v := range vars {
		vs, ok := c.loopValues(v)
		if !ok || len(vs) == 0 {
			return false
		}
		values[i] = vs
		total *= len(vs)
		if total > maxIndexValues {
			return false
		}
	}
	idx := make([]int, len(vars))
	for {
		env := &Env{Vars: make(map[*Symbol]Const, len(vars))}
		for i, v := range vars {
			env.Vars[v] = intConst(svint.FromInt64(32, values[i][idx[i]]).AsSigned())
		}
		if !f(env) {
			return false
		}
		k := 0
		for ; k < len(idx); k++ {
			idx[k]++
			if idx[k] < len(values[k]) {
				break
			}
			idx[k] = 0
		}
		if k == len(idx) {
			return true
		}
	}
}

// loopValues is the values a for or foreach loop gives its variable sym: a for
// loop that starts it at a constant, compares it with one and steps it by one,
// or a foreach over an array of fixed size.
func (c *checker) loopValues(sym *Symbol) ([]int64, bool) {
	switch n := sym.Scope.Node.(type) {
	case *ast.For:
		return c.forValues(sym, n)
	case *ast.Foreach:
		return c.foreachValues(sym, n)
	}
	return nil, false
}

func (c *checker) forValues(sym *Symbol, n *ast.For) ([]int64, bool) {
	v, ok := sym.Decl.(*ast.Variable)
	if !ok || v.InitialExpr == nil || sym.Scope.Parent == nil {
		return nil, false
	}
	outer := sym.Scope.Parent
	start, ok := c.evalIndex(outer, v.InitialExpr, nil)
	if !ok {
		return nil, false
	}
	cond, ok := n.Cond.(*ast.Binary)
	if !ok {
		return nil, false
	}
	if id, ok := cond.X.(*ast.Ident); !ok || !ident.Same(id.Name, sym.Name) {
		return nil, false
	}
	limit, ok := c.evalIndex(outer, cond.Y, nil)
	if !ok || len(n.Step) != 1 {
		return nil, false
	}
	delta, ok := stepDelta(sym.Name, n.Step[0])
	if !ok {
		return nil, false
	}
	holds := func(i int64) bool {
		switch cond.Op {
		case "<":
			return i < limit
		case "<=":
			return i <= limit
		case ">":
			return i > limit
		case ">=":
			return i >= limit
		case "!=":
			return i != limit
		}
		return false
	}
	var out []int64
	for i := start; holds(i); i += delta {
		if len(out) == maxIndexValues {
			return nil, false
		}
		out = append(out, i)
	}
	return out, true
}

// stepDelta is how much a for loop's step changes the variable name: "i++",
// "i--", "i += k", "i -= k" or "i = i + k" with a literal k.
func stepDelta(name string, st ast.Stmt) (int64, bool) {
	var x ast.Expr
	if es, ok := st.(*ast.ExprStmt); ok {
		x = es.X
	}
	isName := func(e ast.Expr) bool { id, ok := e.(*ast.Ident); return ok && ident.Same(id.Name, name) }
	literal := func(e ast.Expr) (int64, bool) {
		lit, ok := e.(*ast.Literal)
		if !ok || lit.Kind != ast.LitInt {
			return 0, false
		}
		var v int64
		for _, ch := range lit.Text {
			if ch < '0' || ch > '9' {
				return 0, false
			}
			v = v*10 + int64(ch-'0')
		}
		return v, v > 0
	}
	switch n := x.(type) {
	case *ast.IncDec:
		if isName(n.X) {
			if n.Op == "++" {
				return 1, true
			}
			return -1, true
		}
	case *ast.AssignExpr:
		return assignDelta(n.Op, n.LHS, n.RHS, isName, literal)
	}
	if a, ok := st.(*ast.Assign); ok {
		return assignDelta(a.Op, a.LHS, a.RHS, isName, literal)
	}
	return 0, false
}

func assignDelta(op string, lhs, rhs ast.Expr, isName func(ast.Expr) bool, literal func(ast.Expr) (int64, bool)) (int64, bool) {
	if !isName(lhs) {
		return 0, false
	}
	switch op {
	case "+=":
		return literal(rhs)
	case "-=":
		k, ok := literal(rhs)
		return -k, ok
	case "=":
		if b, ok := rhs.(*ast.Binary); ok && isName(b.X) {
			k, ok := literal(b.Y)
			switch b.Op {
			case "+":
				return k, ok
			case "-":
				return -k, ok
			}
		}
	}
	return 0, false
}

// foreachValues is the indexes of the dimension of a fixed-size array a foreach
// variable runs over (LRM 12.7.3).
func (c *checker) foreachValues(sym *Symbol, n *ast.Foreach) ([]int64, bool) {
	dim := -1
	for i, v := range n.Vars {
		if sameName(v, sym.Name) {
			dim = i
		}
	}
	if dim < 0 || sym.Scope.Parent == nil {
		return nil, false
	}
	be, ds := c.m.Query(sym.Scope.Parent, n.Array)
	if be == nil || len(ds) != 0 {
		return nil, false
	}
	t := be.Type()
	for i := 0; ; i++ {
		var r Range
		var elem Type
		switch u := Resolve(t).(type) {
		case *UnpackedArray:
			r, elem = u.Range, u.Elem
		case *PackedArray:
			r, elem = u.Range, u.Elem
		case *Integral:
			if !u.HasRange {
				return nil, false
			}
			r = u.Range
		default:
			return nil, false
		}
		if i == dim {
			lo, hi := int64(min(r.Left, r.Right)), int64(max(r.Left, r.Right))
			if hi-lo >= maxIndexValues {
				return nil, false
			}
			out := make([]int64, 0, hi-lo+1)
			for v := lo; v <= hi; v++ {
				out = append(out, v)
			}
			return out, true
		}
		if elem == nil {
			return nil, false
		}
		t = elem
	}
}

// overlap reports whether two writes of parts, with paths p and q, may write
// the same bits. One that stops first covers all below it; an index that could
// not be worked out is taken not to overlap, as all parts were before.
func overlap(p, q []step) bool {
	for i := 0; i < len(p) && i < len(q); i++ {
		a, b := p[i], q[i]
		switch {
		case a.end || b.end:
			return true
		case a.unknown || b.unknown:
			return false
		case a.member != "" || b.member != "":
			if a.member != b.member {
				return false
			}
		case !spansMeet(a.spans, b.spans):
			return false
		}
	}
	return true
}

func spansMeet(a, b []span) bool {
	for _, x := range a {
		for _, y := range b {
			if x.lo <= y.hi && y.lo <= x.hi {
				return true
			}
		}
	}
	return false
}

// extentKey names what a write covers: the whole variable or its path.
func extentKey(w write) string {
	if w.whole {
		return "*"
	}
	var b strings.Builder
	for _, st := range w.path {
		switch {
		case st.member != "":
			b.WriteString("." + st.member)
		case st.end:
			b.WriteString("[?]")
		case st.unknown:
			b.WriteString("[!]")
		default:
			b.WriteString("[")
			for _, sp := range st.spans {
				fmt.Fprintf(&b, "%d:%d,", sp.lo, sp.hi)
			}
			b.WriteString("]")
		}
	}
	return b.String()
}
