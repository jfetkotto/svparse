package sema

import (
	"math"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/internal/ident"
	"github.com/jfetkotto/svparse/v2/svint"
)

// What values a loop gives its variable. There is one meaning of a for loop here,
// that of constant evaluation (interp), so that every operator, type and unknown
// value is what LRM 12.7.1 and 11.8 make of it. A loop that counts by a constant to
// a constant, as nearly all do, is then followed with plain arithmetic.

// loopRun is the values of a loop variable, in order, all of one width and sign.
type loopRun struct {
	values []int64
	width  int
	signed bool
	// others is the values of a variable that is no integer, a real; values is
	// then as long, and of no meaning.
	others []Const
}

// constant is the value of the variable in iteration k, as its type has it.
func (r loopRun) constant(k int) Const {
	if r.others != nil {
		return r.others[k]
	}
	v := r.values[k]
	x := svint.FromInt64(r.width, v)
	if r.signed {
		return intConst(x.AsSigned())
	}
	return intConst(x.AsUnsigned())
}

// maxSteppedValues bounds the iterations of a loop that is run by the evaluator,
// which takes some hundred times as long as one that is counted.
const maxSteppedValues = 1024

// stepWork is the units of work (see ownWork) that one of them takes.
const stepWork = 4

// loopValues is the values a for or foreach loop gives its variable sym, if they
// can be worked out: those of a for loop in which it is declared and that sets,
// tests and steps it by constants, or of a foreach over an array of fixed size.
func (c *checker) loopValues(sym *Symbol) (loopRun, bool) {
	switch n := sym.Scope.Node.(type) {
	case *ast.For:
		if r, ok := c.runsOf[sym]; ok {
			return r, r.values != nil
		}
		r, ok := c.forValues(sym, n)
		if !ok {
			r.values = nil
		} else if r.values == nil {
			r.values = []int64{}
		}
		if !ok && c.evals != nil && c.evals.out {
			return r, false // another write may have more left
		}
		if c.runsOf == nil {
			c.runsOf = map[*Symbol]loopRun{}
		}
		c.runsOf[sym] = r
		return r, ok
	case *ast.Foreach:
		vs, ok := c.foreachValues(sym, n)
		return loopRun{values: vs, width: 32, signed: true}, ok
	}
	return loopRun{}, false
}

// enterFor evaluates the initial values of the variables that n declares, each
// converted to its type (LRM 10.7), and returns the frame that has them and what
// ends its use. ok is false if one has no value.
func (c *checker) enterFor(n *ast.For, s *Scope) (it *interp, end func(), ok bool) {
	b := c.m.NewInstance(c.loopEnv(len(n.InitDecls))).binder(s)
	b.quiet = true
	end = b.evaluation()
	env := b.environment()
	it = &interp{b: b, vars: env.Vars, env: env}
	env.cur = it
	return it, end, it.initDecls(s, n.InitDecls)
}

func (c *checker) forValues(sym *Symbol, n *ast.For) (loopRun, bool) {
	s := sym.Scope
	if n.Cond == nil || len(n.Step) == 0 || s.Parent == nil || c.elsewhereIn(s, n) || c.changes(n, sym) {
		return loopRun{}, false
	}
	it, end, ok := c.enterFor(n, s)
	defer end()
	first := it.vars[sym]
	if !ok || first.Kind != ConstReal && (first.Kind != ConstInt || !first.Int.IsKnown()) {
		return loopRun{}, false
	}
	isReal := first.Kind == ConstReal
	r := loopRun{width: first.Int.Width(), signed: first.Int.Signed()}
	start, ok := first.Int64()
	if !ok && !isReal {
		return loopRun{}, false
	}
	if !isReal && len(n.InitDecls) == 1 && len(n.Step) == 1 {
		vs, ok := c.counted(sym, n, r, start)
		if ok || len(vs) > 0 {
			r.values = vs
			return r, ok
		}
	}
	// A value that comes again means that the loop goes round for ever, if it has
	// one variable, and has given it all the values it will.
	seen := map[int64]bool{}
	for {
		if !c.evals.do(stepWork) {
			return loopRun{}, false
		}
		more, ok := it.truthy(s, n.Cond)
		if !ok {
			return loopRun{}, false
		}
		if !more {
			return r, true
		}
		v, ok := it.vars[sym].Int64()
		if !ok && !isReal || len(r.values) == maxSteppedValues {
			return loopRun{}, false
		}
		if isReal {
			r.others, v = append(r.others, it.vars[sym]), int64(len(r.values))
		}
		if seen[v] && len(n.InitDecls) == 1 {
			return r, !leaves(n.Body)
		}
		seen[v] = true
		r.values = append(r.values, v)
		for _, st := range n.Step {
			if _, ok := it.exec(s, st); !ok {
				return loopRun{}, false
			}
		}
	}
}

// counted is the values of the only variable of n where they follow from start by
// steps of a constant until it is compared with one. It leaves to the evaluator,
// with neither values nor ok, all in which a width or a sign would have a say.
func (c *checker) counted(sym *Symbol, n *ast.For, r loopRun, start int64) (vs []int64, ok bool) {
	cond, ok := n.Cond.(*ast.Binary)
	if !ok || r.width > 32 {
		return nil, false
	}
	if id, ok := cond.X.(*ast.Ident); !ok || !ident.Same(id.Name, sym.Name) || len(loopVars(sym.Scope, []ast.Expr{cond.Y})) > 0 {
		return nil, false
	}
	limit, ok := c.evalIndex(sym.Scope, cond.Y, nil)
	if !ok || !c.keepsValue(sym.Scope, cond.Y) {
		return nil, false
	}
	delta, ok := stepDelta(sym.Name, n.Step[0])
	if !ok {
		return nil, false
	}
	var holds func(i int64) bool
	switch cond.Op {
	case "<":
		holds = func(i int64) bool { return i < limit }
	case "<=":
		holds = func(i int64) bool { return i <= limit }
	case ">":
		holds = func(i int64) bool { return i > limit }
	case ">=":
		holds = func(i int64) bool { return i >= limit }
	case "==":
		holds = func(i int64) bool { return i == limit }
	case "!=":
		holds = func(i int64) bool { return i != limit }
	default:
		return nil, false
	}
	least, most := int64(0), int64(1)<<r.width-1
	if r.signed {
		most >>= 1
		if be, _ := c.ask().Query(sym.Scope, cond.Y); be != nil && IsSigned(be.Type()) {
			least = -most - 1
		}
	}
	// One that is unsigned makes the comparison so (LRM 11.8.1). From 0 on that is
	// the same.
	if least == 0 && limit < 0 {
		return nil, false
	}
	for i := start; ; i += delta {
		if i < least || i > most {
			return nil, false // it wraps, or is compared as another value
		}
		if !holds(i) {
			return vs, true
		}
		if len(vs) == maxIndexValues {
			return vs, false // too many
		}
		vs = append(vs, i)
	}
}

// leaves reports whether body, that of a loop, may end the loop (LRM 12.8, 9.6.2).
func leaves(body ast.Stmt) bool {
	found := false
	if body != nil {
		ast.Inspect(body, func(n ast.Node) bool {
			switch n.(type) {
			case *ast.Break, *ast.Return, *ast.Disable:
				found = true
			}
			return !found
		})
	}
	return found
}

// keepsValue reports whether e, an operand of a comparison, has the value there
// that it has alone. An operator works in the width of the other operand if that is
// more (LRM 11.6.1): "N - 1" with a 4-bit N of 0 is 15 alone, and not beside an int.
func (c *checker) keepsValue(s *Scope, e ast.Expr) bool {
	switch x := unparen(e).(type) {
	case *ast.Ident, *ast.ScopedName:
		return true
	case *ast.Literal:
		return x.Kind == ast.LitInt
	}
	be, _ := c.ask().Query(s, e)
	if be == nil {
		return false
	}
	w, ok := Bits(be.Type())
	return ok && w >= 32
}

// elsewhereIn reports whether what controls n is not known because it names
// something of another instance and the checker is in none.
func (c *checker) elsewhereIn(s *Scope, n *ast.For) bool {
	if c.in == nil || !c.in.undecided() {
		return false
	}
	for _, d := range n.InitDecls {
		if v, ok := d.(*ast.Variable); ok && c.readsElsewhere(s, v) {
			return true
		}
	}
	for _, st := range n.Step {
		if c.readsElsewhere(s, st) {
			return true
		}
	}
	return n.Cond != nil && c.readsElsewhere(s, n.Cond)
}

// changes reports whether the body of n may give its variable sym a value: it then
// has others than the loop alone gives it. A name is enough, so one that hides sym
// counts too.
func (c *checker) changes(n *ast.For, sym *Symbol) bool {
	key := loopBody{n, sym}
	if is, ok := c.changed[key]; ok {
		return is
	}
	found := false
	named := func(e ast.Expr) bool {
		if e == nil {
			return false
		}
		hit := false
		ast.Inspect(e, func(x ast.Node) bool {
			switch x := x.(type) {
			case *ast.Ident:
				hit = hit || ident.Same(x.Name, sym.Name)
			case *ast.Index:
				hit = hit || selectsFrom(x, sym.Name)
				return false // "e[i]" does not change i
			case *ast.RangeSelect:
				hit = hit || selectsFrom(x, sym.Name)
				return false
			}
			return !hit
		})
		return hit
	}
	if n.Body != nil {
		ast.Inspect(n.Body, func(x ast.Node) bool {
			switch x := x.(type) {
			case *ast.Assign:
				found = found || named(x.LHS)
			case *ast.AssignExpr:
				found = found || named(x.LHS)
			case *ast.IncDec:
				found = found || named(x.X)
			case *ast.Call:
				if c.writesArguments(sym.Scope, x) {
					for _, a := range x.Args {
						if na, ok := a.(*ast.NamedArg); ok {
							a = na.Value
						}
						found = found || named(a)
					}
				}
			}
			return !found
		})
	}
	if c.changed == nil {
		c.changed = map[loopBody]bool{}
	}
	c.changed[key] = found
	return found
}

// loopBody is the body of a loop with one of the variables of the loop.
type loopBody struct {
	n   *ast.For
	sym *Symbol
}

func selectsFrom(e ast.Expr, name string) bool {
	id := selectBase(e)
	return id != nil && ident.Same(id.Name, name)
}

// writesArguments reports whether call, in a loop of scope s, may write one of its
// arguments: a subroutine with an argument that is not an input, one that is not
// found, or a system task that does (LRM 13.5, 21.3, 20.15).
func (c *checker) writesArguments(s *Scope, call *ast.Call) bool {
	var sym *Symbol
	switch f := call.Func.(type) {
	case *ast.Ident:
		switch f.Name {
		case "$sscanf", "$fscanf", "$fgets", "$fread", "$ferror", "$value$plusargs", "$cast", "$random",
			"$dist_uniform", "$dist_normal", "$dist_exponential", "$dist_poisson", "$dist_chi_square", "$dist_t", "$dist_erlang":
			return true
		}
		if len(f.Name) > 0 && f.Name[0] == '$' {
			return false
		}
		sym = s.Lookup(f.Name).Symbol
	case *ast.ScopedName:
		if path, ok := scopedPath(f); ok {
			sym = s.LookupQualifiedAt(path, f.Pos()).Symbol
		}
	}
	if sym == nil {
		return true
	}
	args := formalArgs(sym)
	for i := range args {
		if d := args[i].Direction; d == ast.DirOutput || d == ast.DirInout || d == ast.DirRef {
			return true
		}
	}
	return false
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
			if v = v*10 + int64(ch-'0'); v > math.MaxInt32 {
				return 0, false
			}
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
