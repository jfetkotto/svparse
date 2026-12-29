package sema

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
)

// Which part of a variable a write covers, so that two writes of parts are
// compared (LRM 11.5.3): "a[0]" twice conflicts, "a[0]" and "a[1]" do not.
// slang unrolls loops to find the elements each iteration writes; here an index
// with a loop variable takes every value the loop gives it.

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
	// loose is set, with end, for an index that has other values in each iteration of
	// a loop around the one whose variable it names (see walkLoops).
	loose bool
	// sel is the select, for one that is unknown, and genvar the one that is its
	// index, if it is one alone.
	sel    ast.Expr
	genvar *Symbol
}

// selects is the selects in e, a write of part of a variable, from the variable out.
func selects(e ast.Expr) []ast.Expr {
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
	slices.Reverse(chain)
	return chain
}

// writePath is the steps of e, a write of part of a variable.
func (c *checker) writePath(s *Scope, e ast.Expr) []step {
	var path []step
	for _, x := range selects(e) {
		st := c.selectStep(s, x)
		path = append(path, st)
		if st.end {
			break
		}
	}
	return path
}

// selectStep is the step of the select e.
func (c *checker) selectStep(s *Scope, e ast.Expr) step {
	var es []ast.Expr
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
		es = []ast.Expr{x.Index}
	case *ast.RangeSelect:
		if !c.staticIndex(s, x.Left) || !c.staticIndex(s, x.Right) {
			return step{end: true}
		}
		es = []ast.Expr{x.Left, x.Right}
	}
	var out []span
	why := c.eachLoopValue(s, es, func(v []int64) bool {
		sp, ok := selected(e, v)
		if ok {
			out = addSpan(out, sp)
		}
		return ok
	})
	switch why {
	case worked:
		if out = joinSpans(out); c.evals.do(len(out)/spansPerWork) && spend(c.spans, len(out)) {
			return step{spans: out, sel: e}
		}
	case varies:
		return step{end: true}
	case nestedLoop:
		return step{end: true, loose: true, sel: e}
	}
	return step{unknown: true, sel: e}
}

// selected is the indexes that the select e covers with the values v of its index, or
// of the two of a part-select. ok is false if those are none, an error of its own (LRM
// 11.5.1).
func selected(e ast.Expr, v []int64) (sp span, ok bool) {
	x, isRange := e.(*ast.RangeSelect)
	if !isRange {
		return span{v[0], v[0]}, true
	}
	l, r := v[0], v[1]
	if x.Kind != ast.RangeColon && (r <= 0 || r > maxIndex || l > maxIndex || l < -maxIndex) {
		return span{}, false
	}
	switch x.Kind {
	case ast.RangePlus:
		r = l + r - 1
	case ast.RangeMinus:
		l, r = l-r+1, l
	}
	return span{min(l, r), max(l, r)}, true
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

// evalIndex is the value of e in the checker's instance, or in env, one of it
// with the values of loop variables.
func (c *checker) evalIndex(s *Scope, e ast.Expr, env *Env) (int64, bool) {
	v, why := c.indexValue(s, e, env)
	return v, why == worked
}

// indexValue is evalIndex with why there is no value. It varies if e, which staticIndex
// left open, turns out in the instance to be no constant expression: a variable of what
// a generic interface port is connected to, say (LRM 25.3.3).
func (c *checker) indexValue(s *Scope, e ast.Expr, env *Env) (int64, reason) {
	open := c.in != nil && c.in.undecided()
	if e == nil || open && c.readsElsewhere(s, e) {
		return 0, undecided
	}
	if env == nil && c.in != nil {
		env = c.in.env
	}
	v, ds := c.m.eval(s, e, env, c.quiet)
	return indexOf(v, ds, open)
}

func indexOf(v Const, ds []diag.Diagnostic, open bool) (int64, reason) {
	if len(ds) == 0 && v.Kind == ConstInt && v.Int.IsKnown() {
		if i, ok := v.Int64(); ok {
			return i, worked
		}
	}
	switch {
	case open:
		return 0, undecided
	case NeedsRun(ds):
		return 0, varies
	}
	return 0, noValue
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
	spansPerWork = 4 // separate parts to be compared with those of other writes
	callWork     = 4
	plainPerWork = 32
)

// eachLoopValue calls f with the values of es for each combination of the values of
// the loop variables named in them, or once if there are none. It returns why not, if
// a value or a loop's values cannot be worked out or f is false.
func (c *checker) eachLoopValue(s *Scope, es []ast.Expr, f func([]int64) bool) reason {
	vars := loopVars(s, es)
	got := make([]int64, len(es))
	if len(vars) == 0 {
		for i, e := range es {
			v, why := c.indexValue(s, e, nil)
			if why != worked {
				return why
			}
			got[i] = v
		}
		if !f(got) {
			return noValue
		}
		return worked
	}
	in, why := c.iterations(vars)
	if why != worked {
		return why
	}
	plain := c.plainIndexes(s, es, vars)
	n, cost := 0, valueWork
	if slices.ContainsFunc(es, holdsCall) {
		cost = callWork
	}
	if least := in.total / plainPerWork; !c.evals.has(least) || plain == nil && !c.evals.has(in.total*cost) {
		return limited
	}
	for ok := true; ok; ok = in.next() {
		is := plain != nil
		for i := 0; is && i < len(plain); i++ {
			got[i], is = plain[i].value(in.vals)
		}
		if n++; is {
			if n%plainPerWork == 0 && !c.evals.do(1) {
				return limited
			}
		} else {
			if !c.evals.do(cost) {
				return limited
			}
			for i, e := range es {
				if got[i], why = in.index(s, e); why != worked {
					return why
				}
			}
		}
		if !f(got) {
			return noValue
		}
	}
	return worked
}

// iteration is one combination of the values of loop variables. The environment and
// what is bound in it are made once for all of them, as binding takes longer than
// evaluating, and changed from one to the next.
type iteration struct {
	c      *checker // of an instance with the values, nil until it is needed
	of     *checker
	vars   []*Symbol
	values []loopRun
	at     []int
	vals   []int64
	total  int
}

// iterations is the first iteration of the loops of vars. The variables of one for loop
// go together, "for (int i = 0, j = 0; ...)".
func (c *checker) iterations(vars []*Symbol) (*iteration, reason) {
	in := newIteration(c, vars)
	in.total = 1
	for i, v := range vars {
		r, why := c.loopValues(v)
		if why != worked {
			return nil, why
		}
		if len(r.values) == 0 {
			return nil, noValue
		}
		in.values[i] = r
		if in.leads(i) == i {
			total := int64(in.total) * int64(len(r.values))
			if total > maxCombinations {
				return nil, limited
			}
			in.total = int(total)
		}
		in.set(i, 0)
	}
	return in, worked
}

// maxCombinations bounds in.total, only so that it does not overflow: the work for
// as many is more than there is.
const maxCombinations = 1 << 28

func newIteration(c *checker, vars []*Symbol) *iteration {
	return &iteration{of: c, vars: vars, values: make([]loopRun, len(vars)), at: make([]int, len(vars)), vals: make([]int64, len(vars))}
}

func (it *iteration) set(i, k int) { it.at[i], it.vals[i] = k, it.values[i].values[k] }

// leads is the first of the variables of the for loop of i, or i.
func (it *iteration) leads(i int) int {
	if _, isFor := it.vars[i].Scope.Node.(*ast.For); isFor {
		for k := range i {
			if it.vars[k].Scope == it.vars[i].Scope {
				return k
			}
		}
	}
	return i
}

// next goes on to the next combination, and reports whether there is one.
func (it *iteration) next() bool {
	more := false
	for i := range it.vars {
		if k := it.leads(i); k != i {
			it.set(i, it.at[k])
		} else if !more {
			if k := it.at[i] + 1; k < len(it.values[i].values) {
				more = true
				it.set(i, k)
			} else {
				it.set(i, 0)
			}
		}
	}
	return more
}

// checker is one of an instance with the values of the first n variables.
func (it *iteration) checker(n int) *checker {
	if it.c == nil {
		of := it.of
		if of.verdicts == nil {
			of.verdicts = map[guardAt]verdict{}
		}
		if of.cases == nil {
			of.cases = map[caseAt]caseRun{}
		}
		it.c = &checker{m: of.m, cases: of.cases, verdicts: of.verdicts, controls: of.controls, in: of.m.NewInstance(of.loopEnv(len(it.vars))), quiet: of.quiet, evals: of.evals}
	}
	it.c.at = loopsAt{}
	kept := len(it.vars) <= len(it.c.at) // what is found, as the iterations are told apart
	for i, v := range it.vars {
		if i >= n {
			delete(it.c.in.env.Vars, v)
			continue
		}
		it.c.in.env.Vars[v] = it.values[i].constant(it.at[i])
		if i < len(it.c.at) {
			it.c.at[i].v, it.c.at[i].k = v, it.vals[i]
		}
		kept = kept && it.values[i].others == nil
	}
	clear(it.c.in.evals)
	if !kept {
		it.c.cases, it.c.verdicts = nil, nil
	}
	return it.c
}

// index is the value of e there.
func (it *iteration) index(s *Scope, e ast.Expr) (int64, reason) {
	c := it.of
	open := c.in != nil && c.in.undecided()
	if open && c.readsElsewhere(s, e) {
		return 0, undecided
	}
	in := it.checker(len(it.vars)).in
	be, ds := in.Query(s, e)
	if len(ds) != 0 {
		return indexOf(Const{}, ds, open)
	}
	v, ds := in.EvalBound(be)
	return indexOf(v, ds, open)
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
func (c *checker) foreachValues(sym *Symbol, n *ast.Foreach) ([]int64, reason) {
	dim := -1
	for i, v := range n.Vars {
		if sameName(v, sym.Name) {
			dim = i
		}
	}
	if dim < 0 || sym.Scope.Parent == nil {
		return nil, noValue
	}
	if c.in != nil && c.in.undecided() && c.readsElsewhere(sym.Scope.Parent, n.Array) {
		return nil, undecided
	}
	be, ds := c.ask().Query(sym.Scope.Parent, n.Array)
	if be == nil || len(ds) != 0 {
		return nil, noValue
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
				return nil, noValue
			}
			r = u.Range
		case *DynamicArray, *Queue, *AssocArray:
			return nil, varies // as many as there are then
		default:
			if t == String {
				return nil, varies
			}
			return nil, noValue
		}
		if r.open() {
			return nil, undecided
		}
		if i == dim {
			lo, hi := int64(min(r.Left, r.Right)), int64(max(r.Left, r.Right))
			if hi-lo >= maxLoopValues || !c.evals.do(int(hi-lo)/plainPerWork) {
				return nil, limited
			}
			out := make([]int64, 0, hi-lo+1)
			for v := lo; v <= hi; v++ {
				out = append(out, v)
			}
			return out, worked
		}
		if elem == nil {
			return nil, noValue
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
	path := w.path
	if w.parts != nil {
		path = slices.Concat(w.parts...)
	}
	for _, st := range path {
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
