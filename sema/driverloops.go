package sema

import (
	"math"
	"slices"
	"strings"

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
	why    reason // for one that loopValues has kept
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

// reason says what is known of the values that a loop gives its variable, or that an
// index takes.
type reason uint8

const (
	// worked: they are worked out.
	worked reason = iota
	// varies: they are not constant. A bound is a variable, say, or the body of the
	// loop changes its variable.
	varies
	// nestedLoop: they are others in each iteration of a loop around this one.
	nestedLoop
	// undecided: the parameters decide them, and have no values here.
	undecided
	// limited: a limit of this tool ended the work. It says nothing of the design.
	limited
	// noValue: there is none, as the loop runs no iteration, or the index is an error
	// of its own.
	noValue
)

// maxLoopValues bounds the iterations of one loop. Those of several together are
// bounded by the work there is (see ownWork).
const maxLoopValues = 1 << 16

// stepWork is the units of work (see ownWork) that an iteration takes of a loop that is
// run by the evaluator, and enterWork that to start one.
const (
	stepWork  = 4
	enterWork = 8
)

// loopValues is the values a for or foreach loop gives its variable sym, if they
// can be worked out: those of a for loop in which it is declared and that sets,
// tests and steps it by constants, or of a foreach over an array of fixed size.
func (c *checker) loopValues(sym *Symbol) (loopRun, reason) {
	switch n := sym.Scope.Node.(type) {
	case *ast.For:
		if r, ok := c.runsOf[sym]; ok {
			return r, r.why
		}
		r, why := c.forValues(sym, n)
		if r.why = why; why == limited && c.evals != nil && c.evals.out {
			return r, why // another write may have more left
		}
		if c.runsOf == nil {
			c.runsOf = map[*Symbol]loopRun{}
		}
		c.runsOf[sym] = r
		return r, why
	case *ast.Foreach:
		vs, why := c.foreachValues(sym, n)
		return loopRun{values: vs, width: 32, signed: true}, why
	}
	return loopRun{}, varies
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

// control is what the text says of the control of a for loop.
type control struct {
	// static is set if constants and the variables of loops alone decide the values of
	// its variables, and outer holds those of the loops around it that do.
	static bool
	outer  []*Symbol
	// open is set if that is so as far as the text says (see maybeConst).
	open bool
}

// control is that of n, which declares variables in its scope s. One that declares none has
// no scope, and gives a value to a variable that others may write too, so nothing is static.
func (c *checker) control(n *ast.For, s *Scope) control {
	if k, ok := c.controls[n]; ok {
		return k
	}
	k := control{static: n.Cond != nil && len(n.Step) > 0 && len(n.InitDecls) > 0}
	var es []ast.Expr
	for _, d := range n.InitDecls {
		v, ok := d.(*ast.Variable)
		if !ok {
			continue
		}
		es = append(es, v.InitialExpr)
		if sym, ok := s.Own(v.Name); ok && c.changes(n, sym) {
			k.static = false
		}
	}
	es = append(es, n.Cond)
	own := func(e ast.Expr) bool {
		id, ok := unparen(e).(*ast.Ident)
		if !ok {
			return false
		}
		sym, ok := s.Own(id.Name)
		return ok && loopVariable(sym)
	}
	for _, st := range n.Step {
		var lhs, rhs ast.Expr
		switch st := st.(type) {
		case *ast.Assign:
			lhs, rhs = st.LHS, st.RHS
		case *ast.ExprStmt:
			switch x := unparen(st.X).(type) {
			case *ast.AssignExpr:
				lhs, rhs = x.LHS, x.RHS
			case *ast.IncDec:
				lhs = x.X
			}
		}
		k.static = k.static && lhs != nil && own(lhs)
		es = append(es, rhs)
	}
	es = slices.DeleteFunc(es, func(e ast.Expr) bool { return e == nil })
	for i := 0; i < len(es) && k.static; i++ {
		is := c.constancyOf(s, es[i], nil)
		k.static, k.open = is != isVarying, k.open || is == maybeConst
	}
	if k.static {
		k.outer = slices.DeleteFunc(loopVars(s, es), func(v *Symbol) bool { return v.Scope == s })
	}
	if c.controls == nil {
		c.controls = map[*ast.For]control{}
	}
	c.controls[n] = k
	return k
}

func (c *checker) forValues(sym *Symbol, n *ast.For) (loopRun, reason) {
	s := sym.Scope
	k := c.control(n, s)
	switch {
	case !k.static:
		return loopRun{}, varies
	case slices.ContainsFunc(k.outer, func(v *Symbol) bool { return !c.holds(v) }):
		return loopRun{}, nestedLoop
	case c.elsewhereIn(s, n):
		return loopRun{}, undecided
	case !c.evals.do(enterWork):
		return loopRun{}, limited
	}
	it, end, ok := c.enterFor(n, s)
	defer end()
	first := it.vars[sym]
	// failed is why there is no value: the evaluator has limits of its own.
	failed := func() reason {
		switch {
		case c.in != nil && c.in.undecided():
			return undecided
		case k.open && NeedsRun(it.b.diags()):
			return varies
		}
		return limited
	}
	if !ok {
		return loopRun{}, failed()
	}
	isReal := first.Kind == ConstReal
	if !isReal && (first.Kind != ConstInt || !first.Int.IsKnown()) {
		return loopRun{}, failed()
	}
	r := loopRun{width: first.Int.Width(), signed: first.Int.Signed()}
	start, ok := first.Int64()
	if !ok && !isReal {
		return loopRun{}, limited
	}
	if !isReal {
		if vs, why := c.counted(sym, n, r, start); why != noValue {
			if r.values = vs; why == limited {
				r.values = nil
			}
			return r, why
		}
	}
	// A value that comes again means that the loop goes round for ever, if it has
	// one variable, and has given it all the values it will.
	seen := map[int64]bool{}
	for {
		if !c.evals.do(stepWork) {
			return loopRun{}, limited
		}
		more, ok := it.truthy(s, n.Cond)
		if !ok {
			return loopRun{}, failed()
		}
		if !more {
			return r, worked
		}
		v, ok := it.vars[sym].Int64()
		if !ok && !isReal || len(r.values) == maxLoopValues {
			return loopRun{}, limited
		}
		if isReal {
			r.others, v = append(r.others, it.vars[sym]), int64(len(r.values))
		}
		if seen[v] && len(n.InitDecls) == 1 {
			return r, worked
		}
		seen[v] = true
		r.values = append(r.values, v)
		for _, st := range n.Step {
			if _, ok := it.exec(s, st); !ok {
				return loopRun{}, failed()
			}
		}
	}
}

// counted is the values of the only variable of n, where a counter gives them from start
// on. why is noValue where it does not.
func (c *checker) counted(sym *Symbol, n *ast.For, r loopRun, start int64) (vs []int64, why reason) {
	k, ok := c.counter(sym, n, r)
	if !ok || !c.bound(sym.Scope, k.limit) {
		return nil, noValue
	}
	limit, ok := c.evalIndex(sym.Scope, k.limit, nil)
	if !ok {
		return nil, noValue
	}
	return k.run(c, nil, start, limit)
}

// counter is a loop whose variable goes by steps of a constant until it is compared with
// limit. least and most bound the values for which that is a comparison of integers.
type counter struct {
	op                 string
	limit              ast.Expr
	delta, least, most int64
}

// counter is that of n, whose only variable is sym, of the width and sign that r has. It
// leaves to the evaluator all in which a width or a sign would have a say.
func (c *checker) counter(sym *Symbol, n *ast.For, r loopRun) (k counter, ok bool) {
	cond, isBinary := n.Cond.(*ast.Binary)
	if !isBinary || r.width > 32 || len(n.InitDecls) != 1 || len(n.Step) != 1 {
		return k, false
	}
	switch cond.Op {
	case "<", "<=", ">", ">=", "==", "!=":
	default:
		return k, false
	}
	if id, ok := cond.X.(*ast.Ident); !ok || !ident.Same(id.Name, sym.Name) || !c.keepsValue(sym.Scope, cond.Y) {
		return k, false
	}
	k = counter{op: cond.Op, limit: cond.Y, most: int64(1)<<r.width - 1}
	if k.delta, ok = stepDelta(sym.Name, n.Step[0]); !ok {
		return k, false
	}
	if r.signed {
		k.most >>= 1
		if be, _ := c.ask().Query(sym.Scope, cond.Y); be != nil && IsSigned(be.Type()) {
			k.least = -k.most - 1
		}
	}
	return k, true
}

// run adds to vs the values from start on, until the comparison with limit is false. why
// is noValue if it wraps, or is compared as another value.
func (k *counter) run(c *checker, vs []int64, start, limit int64) (_ []int64, why reason) {
	// A limit that is unsigned makes the comparison so (LRM 11.8.1). From 0 on that is
	// the same.
	if k.least == 0 && limit < 0 {
		return vs, noValue
	}
	for i := start; ; i += k.delta {
		if i < k.least || i > k.most {
			return vs, noValue
		}
		var more bool
		switch k.op {
		case "<":
			more = i < limit
		case "<=":
			more = i <= limit
		case ">":
			more = i > limit
		case ">=":
			more = i >= limit
		case "==":
			more = i == limit
		case "!=":
			more = i != limit
		}
		if !more {
			return vs, worked
		}
		if len(vs) == maxLoopValues || len(vs)%plainPerWork == plainPerWork-1 && !c.evals.do(1) {
			return vs, limited
		}
		vs = append(vs, i)
	}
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

// changes reports whether the body of n gives its variable sym a value: it then has
// others than the loop alone gives it.
func (c *checker) changes(n *ast.For, sym *Symbol) bool {
	key := loopBody{n, sym}
	if is, ok := c.changed[key]; ok {
		return is
	}
	found := false
	// named reports whether e, what is written, is sym or has it as a part.
	var named func(s *Scope, e ast.Expr) bool
	named = func(s *Scope, e ast.Expr) bool {
		if e == nil {
			return false
		}
		is := func(id *ast.Ident) bool {
			return id != nil && ident.Same(id.Name, sym.Name) && s.Lookup(id.Name).Symbol == sym
		}
		hit := false
		ast.Inspect(e, func(x ast.Node) bool {
			switch x := x.(type) {
			case *ast.Ident:
				hit = hit || is(x)
			case *ast.Index, *ast.RangeSelect:
				hit = hit || is(selectBase(x.(ast.Expr)))
				return false // "e[i]" does not change i
			}
			return !hit
		})
		return hit
	}
	if n.Body != nil {
		walkScoped(c, sym.Scope, n.Body, func(s *Scope, x ast.Node) {
			if found {
				return
			}
			switch x := x.(type) {
			case *ast.Assign:
				found = named(s, x.LHS)
			case *ast.AssignExpr:
				found = named(s, x.LHS)
			case *ast.IncDec:
				found = named(s, x.X)
			case *ast.Call:
				for i, a := range x.Args {
					name := ""
					if na, ok := a.(*ast.NamedArg); ok {
						a, name = na.Value, na.Name
					}
					if found = named(s, a) && c.writesArgument(s, x, i, name); found {
						break
					}
				}
			}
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

// writtenArguments is which arguments a system task or function writes: from the first
// to the last of these, from 0.
var writtenArguments = map[string][2]int{
	"$cast":   {0, 0},                                                  // LRM 6.24.2
	"$random": {0, 0}, "$dist_uniform": {0, 0}, "$dist_normal": {0, 0}, // LRM 20.14
	"$dist_exponential": {0, 0}, "$dist_poisson": {0, 0}, "$dist_chi_square": {0, 0}, // LRM 20.14.2
	"$dist_t": {0, 0}, "$dist_erlang": {0, 0},
	"$swrite": {0, 0}, "$swriteb": {0, 0}, "$swriteh": {0, 0}, "$swriteo": {0, 0}, "$sformat": {0, 0}, // LRM 21.3.3
	"$fgets": {0, 0}, "$fread": {0, 0}, // LRM 21.3.4
	"$fscanf": {2, math.MaxInt}, "$sscanf": {2, math.MaxInt},
	"$ferror":         {1, 1}, // LRM 21.3.7
	"$value$plusargs": {1, 1}, // LRM 21.6
}

// refMethods is the built-in methods that write their argument: those of an associative
// array that find an index (LRM 7.9.4 to 7.9.7), and those of a mailbox that take a
// message (LRM 15.4.5 to 15.4.8).
var refMethods = map[string]bool{
	"first": true, "last": true, "next": true, "prev": true,
	"get": true, "try_get": true, "peek": true, "try_peek": true,
}

// writesArgument reports whether call, written in s, writes its argument i, or the one
// given by name: an output, inout or ref argument that is not const (LRM 13.5, 13.5.2).
// One of a subroutine that is not found is taken not to be.
func (c *checker) writesArgument(s *Scope, call *ast.Call, i int, name string) bool {
	if id, ok := call.Func.(*ast.Ident); ok && strings.HasPrefix(id.Name, "$") {
		which, writes := writtenArguments[id.Name]
		return writes && i >= which[0] && i <= which[1]
	}
	sym, method, randomizes := c.callee(s, call)
	if randomizes {
		return true // "std::randomize(i)" (LRM 18.12)
	}
	if sym == nil {
		return refMethods[method]
	}
	args := formalArgs(sym)
	if name != "" {
		i = formalIndex(args, name)
	}
	if i < 0 || i >= len(args) {
		return false
	}
	switch args[i].Direction {
	case ast.DirOutput, ast.DirInout:
		return true
	case ast.DirRef:
		return !args[i].Const
	}
	return false
}

// callee is the subroutine that call, written in s, calls, or nil if it is not found.
// method is then the name of a built-in method of an associative array or a class, and
// randomizes is set for the randomize function of a scope.
func (c *checker) callee(s *Scope, call *ast.Call) (sym *Symbol, method string, randomizes bool) {
	subroutine := func(sym *Symbol) *Symbol {
		if sym != nil && (sym.Kind == SymFunction || sym.Kind == SymTask) {
			return sym
		}
		return nil
	}
	switch f := call.Func.(type) {
	case *ast.Ident:
		sym = subroutine(s.Lookup(f.Name).Symbol)
		return sym, "", sym == nil && f.Name == "randomize" && !s.inClass()
	case *ast.ScopedName:
		path, ok := scopedPath(f)
		if !ok {
			return nil, "", false
		}
		return subroutine(s.LookupQualifiedAt(path, f.Pos()).Symbol), "", len(path) == 2 && path[0] == "std" && path[1] == "randomize"
	case *ast.MemberSelect:
		if path, ok := dottedPath(f); ok {
			if sym, ok := c.calledThrough(s, path); ok {
				return subroutine(sym), "", false
			}
		}
		be, _ := c.ask().Query(s, call)
		if bc, ok := be.(*BCall); ok {
			if bc.Sym != nil {
				return subroutine(bc.Sym), "", false
			}
			if bc.Recv != nil {
				switch t := Resolve(bc.Recv.Type()).(type) {
				case *AssocArray, *Class:
					return nil, f.Member, false
				case *VirtualInterface:
					if t.Interface != "" {
						return subroutine(c.memberOfElement(t.Interface, f.Member)), "", false
					}
				}
			}
		}
	}
	return nil, "", false
}

// calledThrough is what the hierarchical name path, written in s, stands for, through
// instances and interface ports (LRM 23.6, 25.3), or nil if it is not found. ok is
// false if it goes through neither: it may be a method of a variable.
func (c *checker) calledThrough(s *Scope, path []string) (sym *Symbol, ok bool) {
	if path[0] == "$root" {
		path = path[1:]
	} else {
		sym = s.Lookup(path[0]).Symbol
	}
	if sym == nil && len(path) > 1 { // from the top
		sym, ok, path = c.memberOfElement(path[0], path[1]), true, path[1:]
	}
	for _, name := range path[1:] {
		switch {
		case sym == nil:
			return nil, ok
		case sym.Kind == SymInstance:
			sym, ok = c.memberOfElement(sym.Target, name), true
		case sym.Kind == SymPort && sym.Port != nil && c.m.interfacePort(sym.Port):
			sym, ok = c.memberOfElement(sym.Port.Type.Name, name), true
		case sym.Child != nil:
			sym, _ = sym.Child.Own(name)
		default:
			return nil, ok
		}
	}
	return sym, ok
}

// memberOfElement is what the design element called def declares as name, or nil.
func (c *checker) memberOfElement(def, name string) *Symbol {
	d, ok := c.m.comp.Lookup(def)
	if c.refs != nil {
		c.refs[def] = d
	}
	if !ok {
		return nil
	}
	in, ok := c.m.DefinitionScope(d)
	if !ok {
		return nil
	}
	sym, _ := in.Own(name)
	return sym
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
