package sema

import (
	"cmp"
	"fmt"
	"slices"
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

// maxIndexEvals bounds the values worked out for the indexes with loop variables
// in all the instances of one elaboration, which has the loops of each iteration
// of a generate loop to go through. Those beyond it are not known.
const maxIndexEvals = 1 << 20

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
	// sel is the select, for one that is unknown, and genvar the one that is its
	// index, if it is one alone.
	sel    ast.Expr
	genvar *Symbol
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
		st := c.selectStep(s, chain[i])
		path = append(path, st)
		if st.end {
			break
		}
	}
	return path
}

// selectStep is the step of the select e.
func (c *checker) selectStep(s *Scope, e ast.Expr) step {
	switch x := e.(type) {
	case *ast.MemberSelect:
		return step{member: x.Member}
	case *ast.Index:
		if !c.staticIndex(s, x.Index) {
			return step{end: true}
		}
		if sym := genvarAlone(s, x.Index); sym != nil {
			if v, ok := c.genvarValue(sym); ok {
				return step{spans: []span{{v, v}}, genvar: sym}
			}
			return step{unknown: true, sel: e, genvar: sym}
		}
		if sp, ok := c.indexSpans(s, x.Index); ok {
			return step{spans: sp}
		}
		if c.varies(s, x.Index) {
			return step{end: true}
		}
	case *ast.RangeSelect:
		if !c.staticIndex(s, x.Left) || !c.staticIndex(s, x.Right) {
			return step{end: true}
		}
		if sp, ok := c.rangeSpans(s, x); ok {
			return step{spans: sp}
		}
		if c.varies(s, x.Left) || c.varies(s, x.Right) {
			return step{end: true}
		}
	}
	return step{unknown: true, sel: e}
}

// varies reports whether e, an index that staticIndex left open, turns out in the
// checker's instance to be no constant expression: a variable of what a generic
// interface port is connected to, say (LRM 25.3.3).
func (c *checker) varies(s *Scope, e ast.Expr) bool {
	if e == nil || c.in == nil || c.in.undecided() || len(loopVars(s, []ast.Expr{e})) > 0 {
		return false
	}
	_, ds := c.m.eval(s, e, c.in.env, c.quiet)
	return NeedsRun(ds)
}

// staticIndex reports whether e, an index written in s, is a constant expression
// (LRM 11.2.1), so that a select by it is part of the longest static prefix (LRM
// 11.5.3). Besides what staticSelect knows it may be a parameter of what an
// interface port is connected to (LRM 25.3), or a function call with constant
// arguments (LRM 13.4.3): one that turns out not to be constant has no value, and
// nothing is said of the part it selects.
func (c *checker) staticIndex(s *Scope, e ast.Expr) bool {
	if e == nil || staticSelect(s, e) {
		return true
	}
	static := true
	ast.Inspect(e, func(n ast.Node) bool {
		if !static {
			return false
		}
		switch n := n.(type) {
		case *ast.Ident, *ast.ScopedName:
			static = staticSelect(s, n.(ast.Expr))
			return false
		case *ast.MemberSelect:
			path, ok := dottedPath(n)
			if !ok {
				return true
			}
			port := s.Lookup(path[0]).Symbol
			if port == nil || port.Kind != SymPort || port.Port == nil {
				return true
			}
			def, ok := c.m.comp.Lookup(port.Port.Type.Name)
			if c.refs != nil {
				c.refs[port.Port.Type.Name] = def
			}
			if !c.m.interfacePort(port.Port) {
				return true
			}
			if ok && len(path) > 1 {
				// Any other is a generic port, which has what it is connected to.
				if in, ok := c.m.DefinitionScope(def); ok {
					member, _ := in.LookupPath(path[1:])
					static = member != nil && (member.Kind == SymParameter || member.Kind == SymEnumMember)
				}
			}
			return false
		case *ast.Call:
			switch f := n.Func.(type) {
			case *ast.Ident:
				if strings.HasPrefix(f.Name, "$") {
					static = staticSelect(s, n) || !typeQueries[f.Name]
					return static && !typeQueries[f.Name]
				}
				sym := s.Lookup(f.Name).Symbol
				static = sym != nil && sym.Kind == SymFunction && !c.readsOutside(sym)
			case *ast.ScopedName:
			default:
				static = false // a method
			}
			for _, a := range n.Args {
				static = static && c.staticIndex(s, a)
			}
			return false
		}
		return true
	})
	return static
}

// readsOutside reports whether the function fn names a variable or net declared
// outside it, so that no call of it is constant (LRM 13.4.3).
func (c *checker) readsOutside(fn *Symbol) bool {
	decl, ok := fn.Decl.(*ast.Function)
	if !ok || fn.Child == nil {
		return false
	}
	reads := false
	for _, st := range decl.Stmts {
		walkScoped(c, fn.Child, st, func(s *Scope, n ast.Node) {
			if id, ok := n.(*ast.Ident); ok && !reads {
				sym := s.Lookup(id.Name).Symbol
				reads = sym != nil && (sym.Kind == SymVariable || sym.Kind == SymNet || sym.Kind == SymPort) && !inScope(sym.Scope, fn.Child)
			}
		})
	}
	return reads
}

// readsElsewhere reports whether n, written in s, names something of an interface
// port or another instance. It has the value it is given there (LRM 25.3), and so is
// not known without an instance, though it has a default.
func (c *checker) readsElsewhere(s *Scope, n ast.Node) bool {
	if _, ok := n.(*ast.Literal); ok {
		return false
	}
	w := dependWalk{m: c.m, from: s, seen: map[*Symbol]bool{}}
	w.walk(s, n)
	return w.away || slices.ContainsFunc(w.todo, func(sym *Symbol) bool { return c.m.dependsOn(sym, true).away })
}

// genvarAlone is the genvar that e, an index written in s, names and nothing else.
func genvarAlone(s *Scope, e ast.Expr) *Symbol {
	if id, ok := unparen(e).(*ast.Ident); ok {
		if sym := s.Lookup(id.Name).Symbol; sym != nil && sym.Kind == SymGenvar {
			return sym
		}
	}
	return nil
}

func (c *checker) genvarValue(sym *Symbol) (int64, bool) {
	if c.in == nil {
		return 0, false
	}
	v, ok := c.in.env.genvar(sym)
	if !ok || v.Kind != ConstInt || !v.Int.IsKnown() {
		return 0, false
	}
	return v.Int64()
}

// closePath is the path of w with the values of the checker's instance.
func (c *checker) closePath(w *write) []step {
	path := slices.Clone(w.path)
	for i := range path {
		if path[i].unknown {
			if path[i] = c.selectStep(w.in, path[i].sel); path[i].unknown {
				return path[:i+1] // what is below is of no use
			}
		}
	}
	return path
}

// isOpen reports whether something in path is not known.
func isOpen(path []step) bool {
	return slices.ContainsFunc(path, func(st step) bool { return st.unknown })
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
		if x.Kind != ast.RangeColon && (r <= 0 || r > maxIndex || l > maxIndex || l < -maxIndex) {
			return false // no part at all, an error of its own (LRM 11.5.1)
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
	return joinSpans(out), ok
}

// maxIndex is more than any index of a vector or array there can be.
const maxIndex = 1 << 40

// joinSpans is the indexes of spans with those that adjoin or overlap as one,
// which the loops that write a whole dimension come down to.
func joinSpans(spans []span) []span {
	if len(spans) < 2 {
		return spans
	}
	slices.SortFunc(spans, func(a, b span) int { return cmp.Compare(a.lo, b.lo) })
	out := spans[:1]
	for _, sp := range spans[1:] {
		last := &out[len(out)-1]
		if sp.lo <= last.hi || sp.lo == last.hi+1 {
			last.hi = max(last.hi, sp.hi)
		} else {
			out = append(out, sp)
		}
	}
	return slices.Clone(out) // most often one is left of many
}

// indexSpans is the values index e takes, for each value of the loop
// variables in it.
func (c *checker) indexSpans(s *Scope, e ast.Expr) ([]span, bool) {
	var out []span
	if id, ok := unparen(e).(*ast.Ident); ok {
		if vars := loopVars(s, []ast.Expr{id}); len(vars) == 1 {
			vs, ok := c.loopValues(vars[0]) // nothing to evaluate
			for _, v := range vs {
				if n := len(out); n > 0 && (v == out[n-1].hi+1 || v == out[n-1].hi) {
					out[n-1].hi = v
				} else {
					out = append(out, span{v, v})
				}
			}
			out = joinSpans(out)
			return out, ok && len(vs) > 0 && c.spend(len(out))
		}
	}
	ok := c.eachLoopValue(s, []ast.Expr{e}, func(env *Env) bool {
		v, ok := c.evalIndex(s, e, env)
		out = append(out, span{v, v})
		return ok
	})
	return joinSpans(out), ok
}

// evalIndex is the value of e in the checker's instance, or in env, one of it
// with the values of loop variables.
func (c *checker) evalIndex(s *Scope, e ast.Expr, env *Env) (int64, bool) {
	if e == nil || c.in != nil && c.in.undecided() && c.readsElsewhere(s, e) {
		return 0, false
	}
	if env == nil && c.in != nil {
		env = c.in.env
	}
	v, ds := c.m.eval(s, e, env, c.quiet)
	if len(ds) != 0 || v.Kind != ConstInt || !v.Int.IsKnown() {
		return 0, false
	}
	return v.Int64()
}

// spend takes n from what is left of maxIndexEvals, and reports whether there was
// as much.
func (c *checker) spend(n int) bool {
	if c.evals == nil {
		return true
	}
	*c.evals -= n
	return *c.evals >= 0
}

// loopVars is the loop variables named in es, written in s.
func loopVars(s *Scope, es []ast.Expr) []*Symbol {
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
	return vars
}

// eachLoopValue calls f with an environment for each combination of the values
// of the loop variables named in es, or once with none if there are none. It
// is false if a loop's values cannot be worked out, there are too many, or f
// is false.
func (c *checker) eachLoopValue(s *Scope, es []ast.Expr, f func(*Env) bool) bool {
	vars := loopVars(s, es)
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
	if !c.spend(total) {
		return false
	}
	idx := make([]int, len(vars))
	for {
		env := c.loopEnv(len(vars))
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

// loopEnv is the environment of the checker's instance with room for the values
// of n loop variables.
func (c *checker) loopEnv(n int) *Env {
	env := &Env{}
	if c.in != nil && c.in.env != nil {
		in := *c.in.env
		env = &in
		env.tc = newTypeCache()
		env.tc.base = c.in.env.types()
		env.memo = nil
	}
	env.Vars = make(map[*Symbol]Const, n)
	return env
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
	if c.in != nil && c.in.undecided() && c.readsElsewhere(sym.Scope.Parent, n.Array) {
		return nil, false
	}
	be, ds := c.ask().Query(sym.Scope.Parent, n.Array)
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

// mayOverlap reports whether two writes of parts, with paths p and q, may write
// the same bits (LRM 11.5.3) in some instance. One that stops first covers all
// below it, and an index that is not known may be any.
func mayOverlap(p, q []step) bool {
	for i := 0; i < len(p) && i < len(q); i++ {
		a, b := &p[i], &q[i]
		switch {
		case a.end || b.end:
			return true
		case a.unknown || b.unknown:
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

// spansMeet reports whether two lists of spans, each in order, overlap.
func spansMeet(a, b []span) bool {
	for len(a) > 0 && len(b) > 0 {
		switch {
		case a[0].hi < b[0].lo:
			a = a[1:]
		case b[0].hi < a[0].lo:
			b = b[1:]
		default:
			return true
		}
	}
	return false
}

// extentKey names what a write covers: the whole variable or its path.
func extentKey(w *placedWrite) string {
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
