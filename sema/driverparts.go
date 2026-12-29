package sema

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/jfetkotto/svparse/v2/ast"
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
			return step{spans: sp, sel: e}
		}
		if c.varies(s, x.Index) {
			return step{end: true}
		}
	case *ast.RangeSelect:
		if !c.staticIndex(s, x.Left) || !c.staticIndex(s, x.Right) {
			return step{end: true}
		}
		if sp, ok := c.rangeSpans(s, x); ok {
			return step{spans: sp, sel: e}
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
	ok := c.eachLoopValue(s, []ast.Expr{x.Left, x.Right}, func(v []int64) bool {
		l, r := v[0], v[1]
		if x.Kind != ast.RangeColon && (r <= 0 || r > maxIndex || l > maxIndex || l < -maxIndex) {
			return false // no part at all, an error of its own (LRM 11.5.1)
		}
		switch x.Kind {
		case ast.RangePlus:
			r = l + r - 1
		case ast.RangeMinus:
			l, r = l-r+1, l
		}
		out = addSpan(out, span{min(l, r), max(l, r)})
		return true
	})
	out = joinSpans(out)
	return out, ok && spend(c.spans, len(out))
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
	ok := c.eachLoopValue(s, []ast.Expr{e}, func(v []int64) bool {
		out = addSpan(out, span{v[0], v[0]})
		return true
	})
	out = joinSpans(out)
	return out, ok && spend(c.spans, len(out))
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

// valueWork is the units of work (see ownWork) that the evaluator takes for one value
// of an index, and callWork if that calls a constant function. Plain arithmetic works
// out plainPerWork values for one unit.
const (
	valueWork    = 2
	callWork     = 4
	plainPerWork = 32
)

// eachLoopValue calls f with the values of es for each combination of the values of
// the loop variables named in them, or once if there are none. It is false if a
// value or a loop's values cannot be worked out, there are too many, or f is false.
func (c *checker) eachLoopValue(s *Scope, es []ast.Expr, f func([]int64) bool) bool {
	vars := loopVars(s, es)
	got := make([]int64, len(es))
	eval := func(it *iteration) bool {
		for i, e := range es {
			v, ok := int64(0), false
			if it == nil {
				v, ok = c.evalIndex(s, e, nil)
			} else {
				v, ok = it.index(c, s, e)
			}
			if !ok {
				return false
			}
			got[i] = v
		}
		return f(got)
	}
	if len(vars) == 0 {
		return eval(nil)
	}
	plain := c.plainIndexes(s, es, vars)
	n, cost := 0, valueWork
	if slices.ContainsFunc(es, holdsCall) {
		cost = callWork
	}
	if len(c.within) > 0 {
		// The conditions may be on other loops too, "if (i > j) e[j] = 1;".
		all := slices.Clone(vars)
		for _, g := range c.within {
			for _, v := range loopVars(g.s, g.conditions()) {
				if !slices.Contains(all, v) {
					all = append(all, v)
				}
			}
		}
		switch {
		case len(all) == len(vars):
		case c.iterates(all):
			vars = all
		case !slices.ContainsFunc(all, func(v *Symbol) bool { return !c.iterates([]*Symbol{v}) }):
			// Each loop is known, but not what they come to together: some of these
			// elements may be written in no iteration.
			return false
		}
	}
	return c.eachIteration(vars, func(at []int64, in *iteration) bool {
		if len(c.within) > 0 {
			if runs, sure := in.runs(c); !sure {
				return false
			} else if !runs {
				return true
			}
		}
		ok := plain != nil
		for i := 0; ok && i < len(plain); i++ {
			got[i], ok = plain[i].value(at)
		}
		if ok {
			if n++; n%plainPerWork == 0 && !c.evals.do(1) {
				return false
			}
			return f(got)
		}
		return c.evals.do(cost) && eval(in)
	})
}

// iterations is the values of vars, the variables of loops, and false if those of one
// cannot be worked out or there are too many together.
func (c *checker) iterations(vars []*Symbol) ([]loopRun, bool) {
	values := make([]loopRun, len(vars))
	total := 1
	for i, v := range vars {
		for _, u := range vars[:i] {
			if _, isFor := v.Scope.Node.(*ast.For); isFor && u.Scope == v.Scope {
				return nil, false // the two go together, "for (int i = 0, j = 0; ...)"
			}
		}
		vs, ok := c.loopValues(v)
		if !ok || len(vs.values) == 0 {
			return nil, false
		}
		values[i] = vs
		total *= len(vs.values)
		if total > maxIndexValues {
			return nil, false
		}
	}
	return values, true
}

func (c *checker) iterates(vars []*Symbol) bool { _, ok := c.iterations(vars); return ok }

// iteration is one combination of the values of loop variables. The environment and
// what is bound in it are made once for all of them, as binding takes longer than
// evaluating, and changed from one to the next.
type iteration struct {
	c      *checker // of an instance with the values, nil until it is needed
	of     *checker
	vars   []*Symbol
	values []loopRun
	at     []int
}

func (it *iteration) checker() *checker {
	if it.c == nil {
		if it.of.cases == nil {
			it.of.cases = map[caseAt]caseRun{}
		}
		if it.of.passingAt == nil {
			it.of.passingAt = map[guardAt]passed{}
		}
		it.c = &checker{m: it.of.m, cases: it.of.cases, passingAt: it.of.passingAt, in: it.of.m.NewInstance(it.of.loopEnv(len(it.vars))), quiet: it.of.quiet, evals: it.of.evals}
	}
	for i, v := range it.vars {
		it.c.in.env.Vars[v] = it.values[i].constant(it.at[i])
		if i < len(it.c.at) {
			it.c.at[i].v, it.c.at[i].k = v, it.at[i]
		}
	}
	clear(it.c.in.evals)
	if len(it.vars) > len(it.c.at) {
		it.c.cases, it.c.passingAt = nil, nil // not told apart
	}
	return it.c
}

// index is the value of e there.
func (it *iteration) index(c *checker, s *Scope, e ast.Expr) (int64, bool) {
	if c.in != nil && c.in.undecided() && c.readsElsewhere(s, e) {
		return 0, false
	}
	in := it.checker().in
	be, ds := in.Query(s, e)
	if len(ds) != 0 {
		return 0, false
	}
	v, ds := in.EvalBound(be)
	if len(ds) != 0 || v.Kind != ConstInt || !v.Int.IsKnown() {
		return 0, false
	}
	return v.Int64()
}

// runs is checker.runs there, of what c.within holds.
func (it *iteration) runs(c *checker) (runs, sure bool) {
	if c.withinAll != nil {
		return it.passed(c, c.withinAll, len(c.within))
	}
	if !c.evals.do(guardWork * len(c.within)) {
		return false, false
	}
	runs, sure = it.checker().runs(c.within)
	return runs, sure && (c.evals == nil || !c.evals.out)
}

// passed is checker.passed there, for the n guards from g out.
func (it *iteration) passed(c *checker, g *guarded, n int) (runs, sure bool) {
	if !c.evals.do(guardWork * n) {
		return false, false
	}
	p := it.checker().passed(g)
	return p.runs, p.sure && (c.evals == nil || !c.evals.out)
}

// eachIteration calls f for each combination of the values of vars, the variables of
// loops. It is false if a loop's values cannot be worked out, there are too many, or
// f is false.
func (c *checker) eachIteration(vars []*Symbol, f func(at []int64, in *iteration) bool) bool {
	values, ok := c.iterations(vars)
	if !ok {
		return false
	}
	in := &iteration{of: c, vars: vars, values: values, at: make([]int, len(vars))}
	at := make([]int64, len(vars))
	for {
		for i := range vars {
			at[i] = values[i].values[in.at[i]]
		}
		if !f(at, in) {
			return false
		}
		k := 0
		for ; k < len(vars); k++ {
			in.at[k]++
			if in.at[k] < len(values[k].values) {
				break
			}
			in.at[k] = 0
		}
		if k == len(vars) {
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
	vars := make(map[*Symbol]Const, n+len(env.Vars))
	maps.Copy(vars, env.Vars)
	env.Vars = vars
	return env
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
