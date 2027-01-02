package sema

import (
	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
	"github.com/jfetkotto/svparse/v2/internal/ident"
	"github.com/jfetkotto/svparse/v2/svint"
)

// maxCallDepth bounds the nesting of constant function calls (a recursive
// function is legal, LRM 13.4.3), well inside what the Go stack allows.
const maxCallDepth = 200

// boundKey keys the cache of bound forms of expressions evaluated inside
// constant functions, so a loop binds its body once and not once per
// iteration.
type boundKey struct {
	e ast.Expr
	t Type
}

type flow uint8

const (
	flowNext flow = iota
	flowBreak
	flowContinue
	flowReturn
)

// interp runs one call of a constant function (LRM 13.4.3): a small statement
// interpreter over the function's body. It supports blocking assignments to
// the function's own variables, which may be integral, real, string, unpacked
// structs, unions (tagged or not), unpacked arrays of every kind (LRM 7.2 to
// 7.10), chandles and class handles: whole, a member, an element, or a bit or
// part of a packed value, to any depth, and the properties of the objects it
// makes (LRM 8). It runs if, case, pattern matching, loops, foreach, return,
// break, continue, the array methods, methods and calls of other constant
// functions. Anything that depends on the simulation state (delays, events,
// nonblocking assignments, non-local variables) or a type it cannot hold
// (events, virtual interfaces) makes the call not constant.
type interp struct {
	b       *binder
	fn      *ast.Function
	sym     *Symbol
	retType Type
	ret     Const
	vars    map[*Symbol]Const
	// owned holds the element slices (by their first element) that this
	// call made and that no other value refers to: a store writes them in
	// place instead of copying (see setPath and disown).
	owned map[*Const]bool
	// whole remembers holdsWhole of the types stored into.
	whole map[Type]bool
	// this is the object a method runs on, nil outside a method.
	this *object
	// restore undoes a scratch frame (see binder.scratch).
	restore func()
	// caller is the call this one is made in, and env the environment it runs
	// in (see binder.holdsText).
	caller *interp
	env    *Env
	// Parameter reads count at the original invocation, even inside
	// a nested helper or an out-of-block definition (LRM 13.4.3).
	invocation ast.Expr
	// checked belongs to this evaluation. Recursive calls reuse only
	// successful reference checks for the exact specialization.
	checked checkedReferences
}

// callFunction evaluates a call of a declared function in a constant
// expression.
func (b *binder) callFunction(n *BCall) (Const, bool) {
	env := b.environment()
	sym := n.Sym
	if _, bare := n.src.(*ast.Ident); bare && env.cur != nil && env.cur.sym == sym {
		// Inside a function its own name, without a call, is the variable
		// that holds its result (LRM 13.4.1): "f = f + 1".
		return env.cur.ret, true
	}
	if n.Spec != nil && !isStaticMethod(sym) && (n.Recv != nil || !b.noObject()) {
		return b.noValue() // its object is of another specialization
	}
	var this *object
	if isMethod(sym) && !isStaticMethod(sym) {
		virtual := true
		if n.Recv == nil {
			if env.cur != nil {
				this = env.cur.this
			}
			if this == nil {
				return b.notConst("8.6", n.src, "method %q needs an object", n.Name)
			}
		} else {
			if t, ok := n.Recv.(*BThis); ok && t.Super {
				virtual = false // super.m() calls the base class's own m (LRM 8.15)
			}
			v, ok := b.eval(n.Recv)
			if !ok {
				return Const{}, false
			}
			if v.Kind != ConstObject {
				return b.notConst("8.4", n.src, "method %q is called through a null handle", n.Name)
			}
			this = v.obj
		}
		if virtual {
			sym = b.dispatch(this, sym)
		}
	}
	return b.runFunction(n, sym, this)
}

// runFunction runs function sym for call n, on object this if it is a method.
func (b *binder) runFunction(n *BCall, sym *Symbol, this *object) (Const, bool) {
	env := b.environment()
	fn, ok := sym.Decl.(*ast.Function)
	scope := sym.Child
	if ok && fn.Prototype {
		fn, scope = b.m.staticBody(sym, fn)
	}
	if fn == nil || scope == nil {
		return b.notConst("13.4.3", n.src, "function %q has no body to evaluate", n.Name)
	}
	if env.open && !b.m.dependsOn(sym, true).fixed() {
		return b.noValue()
	}
	if env.depth >= maxCallDepth {
		b.errorf(diag.CodeConstantLimit, "", n.src.Pos(), "constant function calls nested more than %d deep", maxCallDepth)
		env.limit = true
		return Const{}, false
	}
	caller := env
	if n.Spec != nil {
		// It runs with the values of the specialization it is called through
		// (LRM 8.25.1); its arguments have those of the caller.
		if env = b.memberEnv(n.Spec, sym, 0); env == nil {
			return b.noValue()
		}
	}
	caller.depth++
	defer func() { caller.depth-- }()

	ctor := fn.Name == "new" && this != nil
	it := &interp{b: b, fn: fn, sym: sym, vars: map[*Symbol]Const{}, this: this, caller: caller.cur, env: env}
	it.invocation = n.src
	if it.caller != nil && it.caller.invocation != nil {
		it.invocation = it.caller.invocation
	}
	b.withScope(sym.Scope, func() {
		defer b.useEnv(env)()
		it.retType = b.returnType(sym)
	})
	if IsInvalid(it.retType) && fn.ReturnType.Name != "void" && !ctor {
		return b.notConst("13.4.3", n.src, "the return type of %q is unknown", n.Name)
	}

	// Actual arguments are evaluated in the caller's frame, before the callee's
	// variables replace it.
	if l := n.later; l != nil {
		now := *n
		b.withScope(l.in, func() { now.Args, now.Formals = b.bindActuals(l.args, sym, l.of) })
		n = &now
	}
	actual := make([]*Const, len(fn.Args))
	for i, a := range n.Args {
		fi := i
		if i < len(n.Formals) && n.Formals[i] >= 0 {
			fi = n.Formals[i]
		}
		if fi >= len(fn.Args) {
			return b.notConst("13.4.3", n.src, "too many arguments in the call of %q", n.Name)
		}
		c, ok := b.evalText(a)
		if !ok {
			b.alsoEval(n.Args[i+1:]...)
			return Const{}, false
		}
		if caller.cur != nil {
			caller.cur.disown(c) // the callee may keep it in an object
		}
		actual[fi] = &c
	}

	if env != caller {
		env.takeCount(caller)
		done := b.useEnv(env)
		defer func() {
			done()
			caller.takeCount(env)
			if caller.chain == nil && env.chain != nil && env.chain.idle() {
				b.answered(env.chain, sym, n.src.Pos())
			}
		}()
	}

	// A plain function of arguments that were already tried is not run again.
	var key callMemo
	classCall := this == nil && b.m.dependsOn(sym, true).classCall
	memo := this == nil && !isMethod(sym) && !ctor && fn.ReturnType.Name != "void" && !anyObject(actual)
	if memo {
		var res Const
		var hit bool
		var at ast.Expr
		if classCall {
			at = it.invocation
		}
		if res, key, hit = env.memoLookup(sym, actual, b.noStaticReads, at); hit {
			env.steps++ // a loop of cached calls still pays for them
			if env.steps > env.MaxSteps {
				env.limit = true
				b.errorf(diag.CodeConstantLimit, "", n.src.Pos(), "constant evaluation exceeded %d steps", env.MaxSteps)
				return Const{}, false
			}
			return res, true
		}
	}
	effects := env.effects

	saved, savedCur := env.Vars, env.cur
	env.Vars, env.cur = it.vars, it
	defer func() { env.Vars, env.cur = saved, savedCur }()

	// Check class-qualified helpers even on skipped paths. LRM 13.4.3
	// restricts the entire body regardless of how the class is named.
	checkRefs := scope != sym.Child || classCall
	if checkRefs {
		defer b.forbidStaticReads()()
	}
	defaultScope := sym.Child
	if scope != sym.Child {
		// Defaults belong to the scope containing the prototype, even
		// when the definition omits them (LRM 8.24, 13.5.3).
		defaultScope = sym.Scope
		// The definition's return type precedes the class qualifier, so
		// an unqualified name is looked up outside the class (LRM 8.24).
		var rt Type
		outer := sym.Scope.Parent
		if sameName(fn.ReturnType.PackageQualifier, fn.Scope) {
			outer = sym.Scope
		}
		b.withScope(outer, func() { rt = b.resolveType(&fn.ReturnType) })
		if !Matches(it.retType, rt) {
			return b.notConst("8.24", n.src, "return type of %q does not match its extern declaration", n.Name)
		}
	}
	if checkRefs && !it.checkReferences(scope) {
		return Const{}, false
	}
	formals := formalArgs(sym)
	for i := range formals {
		formal := &formals[i]
		if formal.Direction == ast.DirOutput || formal.Direction == ast.DirInout || formal.Direction == ast.DirRef {
			return b.notConst("13.4.3", n.src, "constant function %q has an %s argument", n.Name, formal.Direction)
		}
		fsym, ok := scope.Own(fn.Args[i].Name)
		if !ok {
			return Const{}, false
		}
		ft := b.typeOfSymbol(fsym)
		if scope != sym.Child {
			var declared Type
			b.withScope(sym.Scope, func() { declared = b.varType(&formal.Type, formal.UnpackedDims) })
			if !Matches(declared, ft) {
				return b.notConst("8.24", n.src, "type of argument %q of %q does not match its extern declaration", formal.Name, n.Name)
			}
		}
		if actual[i] != nil {
			it.vars[fsym] = b.convAssign(*actual[i], ft)
			continue
		}
		if formal.DefaultExpr == nil {
			return b.notConst("13.4.3", n.src, "argument %q of %q has no value", formal.Name, n.Name)
		}
		c, ok := it.evalIn(defaultScope, formal.DefaultExpr, ft)
		if !ok {
			return Const{}, false
		}
		it.vars[fsym] = c
	}
	if !it.initDecls(scope, fn.Decls) {
		return Const{}, false
	}
	if rv, ok := defaultValue(it.retType); ok {
		it.ret = rv
	}
	stmts := fn.Stmts
	if ctor {
		// The base class is built first, by "super.new(...)" if the body
		// starts with it, then this class's property initialisers run, then
		// the rest of the body (LRM 8.7, 8.15, 8.17).
		if len(stmts) > 0 && isSuperNew(stmts[0]) {
			if _, ok := it.exec(scope, stmts[0]); !ok {
				return Const{}, false
			}
			stmts = stmts[1:]
		} else if !b.implicitSuperNew(n.src, this, sym.Scope, 0) {
			return Const{}, false
		}
		if !b.initFields(this, sym.Scope) {
			return Const{}, false
		}
	}
	for _, st := range stmts {
		fl, ok := it.exec(scope, st)
		if !ok {
			return Const{}, false
		}
		if fl == flowReturn {
			break
		}
	}
	if fn.ReturnType.Name == "void" || ctor {
		return intConst(svint.FromBool(false)), true
	}
	res := b.conv(it.ret, it.retType)
	if memo && env.effects == effects && !hasObject(res) && !env.limit {
		env.memoStore(key, actual, res)
	}
	return res, true
}

func anyObject(args []*Const) bool {
	for _, a := range args {
		if a != nil && hasObject(*a) {
			return true
		}
	}
	return false
}

// defaultValue is what a variable holds before it is assigned: x for the
// four-state types, zero for the two-state ones (LRM 6.8), member by member
// for an unpacked struct and element by element for a fixed-size unpacked
// array (LRM 7.2, 7.4). It fails for a type a constant function cannot hold,
// and for an aggregate of more than maxConstElems values.
func defaultValue(t Type) (Const, bool) {
	c, _, ok := defaultLeaves(t, maxConstElems, 0)
	return c, ok
}

// constTooLarge reports whether a constant of type t would hold more than
// maxConstElems values, counting each element of a fixed-size unpacked array
// and each member of an unpacked struct or union. Such a type is legal (LRM
// 7.4.2 asks for 2^24 elements), but a constant of it is not evaluated: that is
// a limit of this tool.
func constTooLarge(t Type) bool {
	_, ok := constLeaves(t, maxConstElems, 0)
	return !ok
}

// constLeaves counts the values of a constant of type t, failing over budget.
// A type nested too deep, which is an error reported elsewhere, counts as one.
func constLeaves(t Type, budget, depth int) (int, bool) {
	if depth > maxDepth {
		return 1, true
	}
	switch t := Resolve(t).(type) {
	case *UnpackedArray:
		size := t.Range.Size()
		if size > budget {
			return 0, false
		}
		n, ok := constLeaves(t.Elem, budget/max(size, 1), depth+1)
		return n * size, ok
	case *Struct, *Union:
		var members []Member
		if st, ok := t.(*Struct); ok {
			if st.Packed {
				return 1, true
			}
			members = st.Members
		} else if un := t.(*Union); un.Packed {
			return 1, true
		} else {
			members = un.Members
		}
		used := 0
		for _, m := range members {
			n, ok := constLeaves(m.Type, budget-used, depth+1)
			if !ok {
				return 0, false
			}
			used += n
		}
		return max(used, 1), used <= budget
	}
	return 1, budget >= 1
}

// constLimitAt is constLimit at expression at, which may be nil.
func (b *binder) constLimitAt(at ast.Expr, t Type) (Const, bool) {
	var pos ast.Position
	if at != nil {
		pos = at.Pos()
	}
	return b.constLimit(pos, t)
}

// constLimit reports a constant of type t that constTooLarge refuses, and
// refuses the expression being evaluated (see eval).
func (b *binder) constLimit(pos ast.Position, t Type) (Const, bool) {
	return b.limitOf(pos, t, maxConstElems)
}

// denseLimitAt reports, at expression at (which may be nil), a constant of
// type t that would be built of more than maxConstDense values one by one,
// and refuses the expression being evaluated.
func (b *binder) denseLimitAt(at ast.Expr, t Type) (Const, bool) {
	var pos ast.Position
	if at != nil {
		pos = at.Pos()
	}
	return b.limitOf(pos, t, maxConstDense)
}

func (b *binder) limitOf(pos ast.Position, t Type, limit int) (Const, bool) {
	b.errorf(diag.CodeConstantLimit, "", pos, "a constant of %s holds more than the %d values svparse evaluates", t, limit)
	b.refuse()
	return Const{}, false
}

// defaultLeaves is defaultValue within a budget of scalar values, returning
// how many it used. A type nested more than maxDepth deep (a struct that
// contains itself, in erroneous code) cannot be held. The elements of an
// array share one default, held once in a compact value (see Const.Elems):
// no ConstArray is changed in place, so that is safe.
func defaultLeaves(t Type, budget, depth int) (Const, int, bool) {
	if budget < 1 || depth > maxDepth {
		return Const{}, 0, false
	}
	t = Resolve(t)
	switch {
	case IsReal(t):
		return realConst(0), 1, true
	case t == String:
		return strConst(""), 1, true
	case t == Chandle:
		return Const{Kind: ConstNull}, 1, true // null until DPI gives it a value (LRM 6.14)
	case isClassType(t):
		return Const{Kind: ConstNull}, 1, true // a handle is null until new (LRM 8.4)
	case IsIntegral(t):
		w, signed := widthOf(t), IsSigned(t)
		if IsFourState(t) {
			return intConst(svint.X(w, signed)), 1, true
		}
		return intConst(svint.New(w, signed)), 1, true
	}
	var members []Member
	switch t := t.(type) {
	case *Struct:
		members = t.Members
	case *Union:
		if t.Tagged && !t.Packed {
			return defaultTagged(t, budget, depth)
		}
		if t.Packed || t.Tagged {
			return Const{}, 0, false // a packed one is integral, above
		}
		members = t.Members
	}
	switch t := t.(type) {
	case *Struct, *Union:
		out := Const{Kind: ConstArray, Elems: make([]Const, len(members))}
		used := 0
		for i, m := range members {
			c, n, ok := defaultLeaves(m.Type, budget-used, depth+1)
			if !ok {
				return Const{}, 0, false
			}
			out.Elems[i], used = c, used+n
		}
		return out, used, true
	case *DynamicArray, *Queue:
		return Const{Kind: ConstArray}, 1, true // empty (LRM 7.5, 7.10)
	case *AssocArray:
		if _, isClass := Resolve(t.Index).(*Class); isClass {
			return Const{}, 0, false
		}
		return Const{Kind: ConstAssoc}, 1, true // empty (LRM 7.8)
	case *UnpackedArray:
		size := t.Range.Size()
		if size < 1 || size > budget {
			return Const{}, 0, false
		}
		e, n, ok := defaultLeaves(t.Elem, budget/size, depth+1)
		if !ok {
			return Const{}, 0, false
		}
		return fillConst(e, size), n * size, true
	}
	return Const{}, 0, false
}

// tick counts one executed statement against the step budget.
func (it *interp) tick(at ast.Node) bool { return it.spend(at, 1) }

// spend counts n steps of work against the step budget, before that work is
// done, reporting the limit if they do not fit.
func (it *interp) spend(at ast.Node, n int) bool { return it.b.spend(at, n) }

func (it *interp) fail(clause string, at ast.Node, format string, args ...any) bool {
	it.b.errorf(diag.CodeNotConstant, clause, at.Pos(), format, args...)
	return false
}

// bound binds an expression in scope sc, once, as a self-determined operand or
// as the right side of an assignment to target.
func (it *interp) bound(sc *Scope, e ast.Expr, target Type) BoundExpr {
	tc := it.b.cache() // per instance: see typeCache.boundExprs
	key := boundKey{e, target}
	if be, ok := cached(it.b, tc, boundExprs, key); ok {
		return be
	}
	defer it.b.claim(tc)()
	if be, ok := cached(it.b, tc, boundExprs, key); ok {
		return be
	}
	var be BoundExpr
	it.b.withScope(sc, func() {
		if target == nil {
			be = it.b.bindSelf(e)
		} else {
			be = it.b.bindAssign(target, e)
		}
	})
	keep(it.b, tc, boundExprs, key, be)
	return be
}

// evalIn evaluates e in scope sc, converted to target if target is non-nil.
// While it runs, a pop_front, pop_back, first, last, next or prev call met
// anywhere in e changes the function's variables as it is evaluated: operands
// are evaluated left to right, and the branches that &&, || and ?: skip are
// not evaluated, so their effects do not happen (LRM 11.3.5, 11.4.7; the order
// of other operands is this tool's choice, LRM 11.3.2 leaves it open).
func (it *interp) evalIn(sc *Scope, e ast.Expr, target Type) (Const, bool) {
	be := it.bound(sc, e, target)
	if be == nil || IsInvalid(be.Type()) && !tooManyBits(be) {
		return Const{}, false
	}
	defer it.effects(sc)()
	if target == nil {
		return it.b.eval(be)
	}
	c, ok := it.b.evalText(be)
	if ok {
		c = it.b.convAssign(c, target)
	}
	return c, ok
}

// effects lets the calls that change the function's variables run (see evalIn),
// until the function it returns is called.
func (it *interp) effects(sc *Scope) (restore func()) {
	saved := it.b.effect
	it.b.effect = func(call *ast.Call) (Const, bool) {
		m, _ := call.Func.(*ast.MemberSelect)
		if m != nil && keyWalks[m.Member] && it.assocReceiver(sc, m.X) {
			return it.keyWalk(sc, call)
		}
		if m != nil && stringSetters[m.Member] {
			return it.setString(sc, call)
		}
		return it.mutate(sc, call)
	}
	return func() { it.b.effect = saved }
}

func (it *interp) initDecls(sc *Scope, decls []ast.Decl) bool {
	for _, d := range decls {
		v, ok := d.(*ast.Variable)
		if !ok {
			continue
		}
		sym, ok := sc.Own(v.Name)
		if !ok {
			continue
		}
		t := it.b.typeOfSymbol(sym)
		if constTooLarge(t) {
			_, ok := it.b.constLimit(v.Pos(), t)
			return ok
		}
		if stopped(t) {
			_, ok := it.b.noValue()
			return ok
		}
		val, ok := defaultValue(t)
		if !ok {
			return it.fail("13.4.3", v, "variable %q has type %s, which a constant function cannot hold", v.Name, t)
		}
		if v.InitialExpr != nil {
			if val, ok = it.evalIn(sc, v.InitialExpr, t); !ok {
				return false
			}
		}
		it.disown(val)
		it.vars[sym] = val
	}
	return true
}

func (it *interp) truthy(sc *Scope, e ast.Expr) (bool, bool) {
	c, ok := it.rhsValue(sc, e, nil)
	if !ok {
		return false, false
	}
	return logical(c) == svint.Bit1, true
}

// exec runs one statement. The second result is false if evaluation had to
// stop (an error was reported).
func (it *interp) exec(sc *Scope, s ast.Stmt) (flow, bool) {
	if s == nil {
		return flowNext, true
	}
	if !it.tick(s) {
		return flowNext, false
	}
	switch s := s.(type) {
	case *ast.Null:
		return flowNext, true
	case *ast.Labeled:
		return it.exec(sc, s.Body)
	case *ast.Block:
		if s.Fork {
			return flowNext, it.fail("13.4.3", s, "fork is not allowed in a constant function")
		}
		inner := sc
		if bs, ok := it.b.m.ScopeOf(s); ok {
			inner = bs
		}
		if !it.initDecls(inner, s.Decls) {
			return flowNext, false
		}
		for _, st := range s.Stmts {
			fl, ok := it.exec(inner, st)
			if !ok || fl != flowNext {
				return fl, ok
			}
		}
		return flowNext, true
	case *ast.Assign:
		if s.Op == "<=" || s.Control != nil {
			return flowNext, it.fail("13.4.3", s, "a constant function cannot use nonblocking assignments or delays")
		}
		return flowNext, it.assign(sc, s, s.LHS, s.RHS, s.Op)
	case *ast.ExprStmt:
		return flowNext, it.exprStmt(sc, s)
	case *ast.If:
		if s.Pattern != nil {
			return it.execIfMatches(sc, s)
		}
		t, ok := it.truthy(sc, s.Cond)
		if !ok {
			return flowNext, false
		}
		if t {
			return it.exec(sc, s.Then)
		}
		return it.exec(sc, s.Else)
	case *ast.Case:
		return it.execCase(sc, s)
	case *ast.For:
		return it.execFor(sc, s)
	case *ast.While:
		return it.loop(sc, s.Cond, nil, s.Body, nil, false)
	case *ast.DoWhile:
		return it.loop(sc, s.Cond, nil, s.Body, nil, true)
	case *ast.Forever:
		return it.loop(sc, nil, nil, s.Body, nil, false)
	case *ast.Foreach:
		return it.execForeach(sc, s)
	case *ast.Repeat:
		c, ok := it.evalIn(sc, s.Count, nil)
		if !ok {
			return flowNext, false
		}
		n, ok := c.Int64()
		if !ok {
			return flowNext, it.fail("13.4.3", s, "the repeat count is not a known integer")
		}
		for i := int64(0); i < n; i++ {
			fl, ok := it.exec(sc, s.Body)
			if !ok || fl == flowReturn {
				return fl, ok
			}
			if fl == flowBreak {
				break
			}
		}
		return flowNext, true
	case *ast.Return:
		if s.Value != nil {
			c, ok := it.rhsValue(sc, s.Value, it.retType)
			if !ok {
				return flowNext, false
			}
			it.ret = c
		}
		return flowReturn, true
	case *ast.Break:
		return flowBreak, true
	case *ast.Continue:
		return flowContinue, true
	case *ast.ImmediateAssert:
		return flowNext, true
	}
	return flowNext, it.fail("13.4.3", s, "this statement cannot appear in a constant function")
}

// loop runs "while", "do ... while" and "forever" loops and the loop part of a
// "for". step runs after the body and after a continue.
func (it *interp) loop(sc *Scope, cond ast.Expr, _ []ast.Stmt, body ast.Stmt, step []ast.Stmt, bodyFirst bool) (flow, bool) {
	for first := true; ; first = false {
		if cond != nil && !(bodyFirst && first) {
			t, ok := it.truthy(sc, cond)
			if !ok {
				return flowNext, false
			}
			if !t {
				return flowNext, true
			}
		}
		if !it.tick(body) {
			return flowNext, false
		}
		fl, ok := it.exec(sc, body)
		if !ok || fl == flowReturn {
			return fl, ok
		}
		if fl == flowBreak {
			return flowNext, true
		}
		for _, st := range step {
			if _, ok := it.exec(sc, st); !ok {
				return flowNext, false
			}
		}
	}
}

func (it *interp) execFor(sc *Scope, s *ast.For) (flow, bool) {
	inner := sc
	if fs, ok := it.b.m.ScopeOf(s); ok {
		inner = fs
	}
	if !it.initDecls(inner, s.InitDecls) {
		return flowNext, false
	}
	for _, st := range s.Init {
		if _, ok := it.exec(inner, st); !ok {
			return flowNext, false
		}
	}
	return it.loop(inner, s.Cond, nil, s.Body, s.Step, false)
}

// exprStmt runs an expression used as a statement: ++, --, an assignment
// expression, or a call.
func (it *interp) exprStmt(sc *Scope, s *ast.ExprStmt) bool {
	switch x := s.X.(type) {
	case *ast.IncDec:
		op := "+="
		if x.Op == "--" {
			op = "-="
		}
		one := it.syntheticOne(x)
		return it.assign(sc, x, x.X, one, op)
	case *ast.AssignExpr:
		return it.assign(sc, x, x.LHS, x.RHS, x.Op)
	case *ast.Call:
		if id, ok := x.Func.(*ast.Ident); ok && len(id.Name) > 0 && id.Name[0] == '$' {
			return true // system tasks like $display do not affect the value
		}
		if m, ok := x.Func.(*ast.MemberSelect); ok && stringSetters[m.Member] {
			if be := it.bound(sc, m.X, nil); be != nil && Resolve(be.Type()) == String {
				_, ok := it.setString(sc, x)
				return ok
			}
		}
		if m, ok := x.Func.(*ast.MemberSelect); ok && (mutating[m.Member] || keyWalks[m.Member] && it.assocReceiver(sc, m.X)) {
			_, ok := it.rhsValue(sc, x, nil)
			return ok
		}
		_, ok := it.evalIn(sc, x, nil)
		return ok
	case *ast.Paren:
		return it.exprStmt(sc, &ast.ExprStmt{X: x.X})
	case *ast.Cast:
		// void'(f(x)) runs a call and drops its value (LRM 6.24.1).
		if te, ok := x.Type.(*ast.TypeExpr); ok && te.Type.Name == "void" {
			if call, isCall := unparen(x.X).(*ast.Call); isCall {
				return it.exprStmt(sc, &ast.ExprStmt{X: call})
			}
		}
	}
	return it.fail("13.4.3", s, "this expression statement cannot appear in a constant function")
}

// syntheticOne is the literal 1 standing in for the operand of ++ and --. It is
// created once per statement so that its bound form is cached.
func (it *interp) syntheticOne(at ast.Node) ast.Expr {
	m := it.b.m
	m.madeMu.Lock()
	defer m.madeMu.Unlock()
	if m.synthetic == nil {
		m.synthetic = map[ast.Node]ast.Expr{}
	}
	if e, ok := m.synthetic[at]; ok {
		return e
	}
	one := &ast.Literal{Kind: ast.LitInt, Text: "1"}
	one.SetPos(at.Pos())
	m.synthetic[at] = one
	return one
}

// syntheticOp builds "lhs op rhs" for a compound assignment, once per
// statement.
func (it *interp) syntheticOp(at ast.Node, op string, lhs, rhs ast.Expr) ast.Expr {
	m := it.b.m
	m.madeMu.Lock()
	defer m.madeMu.Unlock()
	if m.syntheticOps == nil {
		m.syntheticOps = map[ast.Node]ast.Expr{}
	}
	if e, ok := m.syntheticOps[at]; ok {
		return e
	}
	bin := &ast.Binary{Op: op, X: lhs, Y: rhs}
	bin.SetPos(at.Pos())
	m.syntheticOps[at] = bin
	return bin
}

// lval is a resolved assignment target: a local variable (or the function's
// own name, its return value), followed through members and elements to the
// part being assigned. Indices are evaluated when it is resolved, once per
// execution of the assignment.
type lval struct {
	sym      *Symbol
	isReturn bool // the function's own name
	// obj is set when sym is a property of that object, static when it is a
	// static property.
	obj    *object
	static bool
	// path holds the positions through nested ConstArrays: a member's index
	// or an element's position from the left bound.
	path []int
	// leafT is the type the path reaches.
	leafT Type
	// skip is set when an index is outside its array or vector: the store is
	// ignored (LRM 7.4.6, 11.5.1).
	skip bool
	// packed is set once a select goes into the packed value at the leaf:
	// the assignment writes bits lo to lo+w-1 of it (from the least
	// significant end). bitT is the type of those bits, nil after a bit or
	// part select, which ends the path.
	packed bool
	bitT   Type
	lo, w  int64
	// grow is set for "q[q.size()] = v" (or "q[$+1]"), which appends to a
	// queue (LRM 7.10.1): path then ends at the queue.
	grow bool
	// unions lists the unpacked unions the path goes through, by the length
	// of the path at each, so a store can bring the other members in line.
	unions []unionStep
}

type unionStep struct {
	at int
	u  *Union
}

func (it *interp) lvalue(sc *Scope, e ast.Expr) (*lval, bool) {
	switch e := e.(type) {
	case *ast.Paren:
		return it.lvalue(sc, e.X)
	case *ast.Ident:
		sym := sc.Lookup(e.Name).Symbol
		if sym == nil {
			return nil, it.fail("13.4.3", e, "%q is not declared", e.Name)
		}
		if sym == it.sym {
			return &lval{sym: sym, leafT: it.retType, isReturn: true}, true
		}
		if isProperty(sym) {
			return it.propertyLvalue(e, sym, it.this)
		}
		if _, local := it.vars[sym]; !local {
			return nil, it.fail("13.4.3", e, "%q is not a local variable of the constant function", e.Name)
		}
		return &lval{sym: sym, leafT: it.b.typeOfSymbol(sym)}, true
	case *ast.Index:
		l, ok := it.lvalue(sc, e.X)
		if !ok {
			return nil, false
		}
		if l.grow {
			return nil, it.fail("13.4.3", e, "cannot select into a queue element that does not exist yet")
		}
		if !l.packed {
			switch t := Resolve(l.leafT).(type) {
			case *DynamicArray:
				return it.dynIndex(sc, e, l, t.Elem, -2)
			case *Queue:
				return it.dynIndex(sc, e, l, t.Elem, t.Bound)
			case *AssocArray:
				return it.assocIndex(sc, e, l, t)
			}
		}
		idx, ok := it.index(sc, e.Index)
		if !ok {
			return nil, false
		}
		if !l.packed {
			if ua, isArr := Resolve(l.leafT).(*UnpackedArray); isArr {
				pos, in := elemPos(ua.Range, idx)
				if in {
					l.path = append(l.path, pos)
				} else {
					l.skip = true
				}
				l.leafT = ua.Elem
				return l, true
			}
			if !l.enterPacked() {
				return nil, it.fail("13.4.3", e, "cannot index %s in a constant function", l.leafT)
			}
		}
		if l.bitT == nil {
			return nil, it.fail("13.4.3", e, "only a single bit or part of a variable can be assigned in a constant function")
		}
		r, ew, ok := packedLayout(l.bitT)
		if !ok {
			return nil, it.fail("13.4.3", e, "cannot index %s in a constant function", l.bitT)
		}
		l.bits(bitPosition(r, ew, idx), int64(ew))
		if pa, isArr := Resolve(l.bitT).(*PackedArray); isArr {
			l.bitT = pa.Elem
		} else {
			l.bitT = nil // a single bit
		}
		return l, true
	case *ast.RangeSelect:
		l, ok := it.lvalue(sc, e.X)
		if !ok {
			return nil, false
		}
		if !l.packed && !l.enterPacked() {
			return nil, it.fail("13.4.3", e, "cannot select part of %s in a constant function", l.leafT)
		}
		if l.bitT == nil {
			return nil, it.fail("13.4.3", e, "only a single bit or part of a variable can be assigned in a constant function")
		}
		r, ew, ok := packedLayout(l.bitT)
		if !ok {
			return nil, it.fail("13.4.3", e, "cannot select part of %s in a constant function", l.bitT)
		}
		left, ok1 := it.index(sc, e.Left)
		right, ok2 := it.index(sc, e.Right)
		if !ok1 || !ok2 {
			return nil, false
		}
		hi, lo := partBits(r, ew, e.Kind, left, right)
		l.bits(lo, hi-lo+1)
		l.bitT = nil
		return l, true
	case *ast.MemberSelect:
		if be := it.bound(sc, e.X, nil); be != nil {
			if cl, isClass := Resolve(be.Type()).(*Class); isClass {
				return it.memberLvalue(sc, e, cl)
			}
		}
		l, ok := it.lvalue(sc, e.X)
		if !ok {
			return nil, false
		}
		if l.grow {
			return nil, it.fail("13.4.3", e, "cannot select into a queue element that does not exist yet")
		}
		if !l.packed {
			var members []Member
			switch t := Resolve(l.leafT).(type) {
			case *Struct:
				if !t.Packed {
					members = t.Members
				}
			case *Union:
				if !t.Packed && !t.Tagged {
					members = t.Members
					l.unions = append(l.unions, unionStep{len(l.path), t})
				}
				if t.Tagged && !t.Packed {
					return it.taggedLvalue(e, l, t)
				}
			}
			if members != nil {
				for i, m := range members {
					if ident.Same(m.Name, e.Member) {
						l.path = append(l.path, i)
						l.leafT = m.Type
						return l, true
					}
				}
				return nil, it.fail("7.2", e, "no member %q in %s", e.Member, l.leafT)
			}
			if !l.enterPacked() {
				return nil, it.fail("13.4.3", e, "%s has no members to assign in a constant function", l.leafT)
			}
		}
		if l.bitT == nil {
			return nil, it.fail("13.4.3", e, "only a single bit or part of a variable can be assigned in a constant function")
		}
		lo, w, mt, found, ok := packedMember(l.bitT, e.Member)
		switch {
		case !ok:
			return nil, it.fail("13.4.3", e, "%s has no members to assign in a constant function", l.bitT)
		case !found:
			return nil, it.fail("7.2", e, "no member %q in %s", e.Member, l.bitT)
		}
		l.bits(lo, w)
		l.bitT = mt
		return l, true
	}
	return nil, it.fail("13.4.3", e, "this target cannot be assigned in a constant function")
}

// dynIndex selects an element of a dynamic array (bound -2) or a queue (bound
// -1 when unbounded): positions count from 0, "$" is the last index of a
// queue, and the index one past the end of a queue appends to it unless the
// bound forbids (LRM 7.5, 7.10.1). Any other index outside is ignored.
func (it *interp) dynIndex(sc *Scope, e *ast.Index, l *lval, elem Type, bound int) (*lval, bool) {
	cur, _ := it.valueAt(l)
	n := int64(cur.Len())
	var idx int64
	var ok bool
	if bound == -2 {
		idx, ok = it.index(sc, e.Index)
	} else {
		last := n - 1
		saved := it.b.dollar
		it.b.dollar = &last
		idx, ok = it.index(sc, e.Index)
		it.b.dollar = saved
	}
	if !ok {
		return nil, false
	}
	switch {
	case idx >= 0 && idx < n:
		l.path = append(l.path, int(idx))
	case bound != -2 && idx == n && (bound < 0 || n <= int64(bound)):
		l.grow = true
	default:
		l.skip = true
	}
	l.leafT = elem
	return l, true
}

// valueAt is the current value at l's path, if the path is there.
func (it *interp) valueAt(l *lval) (Const, bool) {
	v := it.load(l)
	for _, p := range l.path {
		if (v.Kind != ConstArray && v.Kind != ConstAssoc) || p >= v.Len() {
			return Const{}, false
		}
		v = v.Elem(p)
	}
	return v, true
}

// enterPacked starts selecting bits of the packed value at the leaf.
func (l *lval) enterPacked() bool {
	if _, _, ok := packedLayout(l.leafT); !ok {
		return false
	}
	l.packed, l.bitT, l.lo, l.w = true, l.leafT, 0, int64(widthOf(l.leafT))
	return true
}

// bits narrows the packed part to w bits starting lo bits into it. A part
// outside it makes the store one that is ignored (LRM 11.5.1).
func (l *lval) bits(lo, w int64) {
	if lo < 0 || lo+w > l.w {
		l.skip = true
		return
	}
	l.lo += lo
	l.w = w
}

// index evaluates an index or bound of an assignment target.
func (it *interp) index(sc *Scope, e ast.Expr) (int64, bool) {
	c, ok := it.evalIn(sc, e, nil)
	if !ok {
		return 0, false
	}
	n, ok := c.Int64()
	if !ok {
		return 0, it.fail("13.4.3", e, "the index is not a known integer")
	}
	return n, true
}

// elemPos is the position of index idx in an unpacked dimension, counted from
// its left bound, and whether it is inside it.
func elemPos(r Range, idx int64) (int, bool) {
	pos := idx - int64(r.Left)
	if r.Left > r.Right {
		pos = int64(r.Left) - idx
	}
	return int(pos), pos >= 0 && pos < int64(r.Size())
}

// partBits gives the bit positions (from the least significant end) of a part
// select "[a:b]", "[a+:b]" or "[a-:b]" of a packed dimension (LRM 11.5.1).
func partBits(r Range, ew int, kind ast.RangeKind, a, b int64) (hi, lo int64) {
	var first, last int64
	switch kind {
	case ast.RangeColon:
		first, last = a, b
	case ast.RangePlus:
		first, last = a, a+b-1
		if r.Left >= r.Right {
			first, last = a+b-1, a
		}
	default:
		first, last = a, a-b+1
		if r.Left < r.Right {
			first, last = a-b+1, a
		}
	}
	p1, p2 := bitPosition(r, ew, first), bitPosition(r, ew, last)
	return max(p1, p2) + int64(ew) - 1, min(p1, p2)
}

// packedMember finds a member of a packed struct or union (ok false for any
// other type): its bits, from the least significant end, and its type. The
// first member of a packed struct is the most significant (LRM 7.2.1); every
// member of a packed union starts at bit 0 (LRM 7.3.1).
func packedMember(t Type, name string) (lo, w int64, mt Type, found, ok bool) {
	switch t := Resolve(t).(type) {
	case *Struct:
		if !t.Packed {
			return 0, 0, nil, false, false
		}
		var off int64
		for i := len(t.Members) - 1; i >= 0; i-- {
			mw := int64(widthOf(t.Members[i].Type))
			if ident.Same(t.Members[i].Name, name) {
				return off, mw, t.Members[i].Type, true, true
			}
			off += mw
		}
		return 0, 0, nil, false, true
	case *Union:
		if !t.Packed {
			return 0, 0, nil, false, false
		}
		for _, m := range t.Members {
			if ident.Same(m.Name, name) {
				return 0, int64(widthOf(m.Type)), m.Type, true, true
			}
		}
		return 0, 0, nil, false, true
	}
	return 0, 0, nil, false, false
}

func (it *interp) load(l *lval) Const {
	switch {
	case l.isReturn:
		return it.ret
	case l.obj != nil:
		return l.obj.fields[l.sym]
	case l.static:
		return it.b.environment().statics[l.sym]
	}
	return it.vars[l.sym]
}

func (it *interp) assign(sc *Scope, at ast.Node, lhs, rhs ast.Expr, op string) bool {
	l, ok := it.lvalue(sc, lhs)
	if !ok {
		return false
	}
	if op != "=" {
		bop := op[:len(op)-1] // "+=" is "+"
		rhs = it.syntheticOp(at, bop, lhs, rhs)
	}
	// The right side is sized by the target (LRM 11.6.1); a bit or part
	// select's width follows from its bounds, and the value is converted to
	// that many bits below.
	target := l.leafT
	if l.packed {
		target = l.bitT
	}
	val, ok := it.rhsValue(sc, rhs, target)
	if !ok {
		return false
	}
	if l.skip {
		return true
	}
	return it.storeAt(at, l, val)
}

// storeAt writes val at l. Every ConstArray on the way is copied, not
// changed: the values it shares with parameters, arguments and other
// variables stay as they were (copy-on-write, see Const.Elems).
func (it *interp) storeAt(at ast.Node, l *lval, val Const) bool {
	leaf := func(cur Const) (Const, bool) {
		if !l.packed {
			if ua, ok := Resolve(l.leafT).(*UnpackedArray); ok && val.Kind == ConstArray && val.Len() != ua.Range.Size() {
				return Const{}, it.fail("7.6", at, "cannot assign %d elements to %s, which has %d", val.Len(), l.leafT, ua.Range.Size())
			}
			return it.b.conv(val, l.leafT), true
		}
		if cur.Kind != ConstInt {
			return Const{}, it.fail("13.4.3", at, "only an integral value can be partly assigned")
		}
		w := int64(cur.Int.Width())
		hi, lo := l.lo+l.w-1, l.lo
		if hi >= w {
			return cur, true
		}
		piece := withSign(it.b.conv(val, intT(int(l.w), false, true)).Int, false)
		parts := []svint.Value{}
		if hi < w-1 {
			parts = append(parts, svint.Slice(cur.Int, int(w-1), int(hi+1)))
		}
		parts = append(parts, piece)
		if lo > 0 {
			parts = append(parts, svint.Slice(cur.Int, int(lo-1), 0))
		}
		return intConst(withSign(svint.Concat(parts...), cur.Int.Signed())), true
	}
	if l.grow {
		return it.update(at, l, func(q Const) (Const, bool) {
			v := it.b.conv(val, l.leafT)
			it.disown(v)
			if q.runs != nil && !it.denseOK(at, q.Len()) {
				return Const{}, false
			}
			elems := make([]Const, 0, q.Len()+1)
			for e := range q.Elements() {
				elems = append(elems, e)
			}
			return Const{Kind: ConstArray, Elems: append(elems, v)}, true
		})
	}
	if !it.update(at, l, func(cur Const) (Const, bool) {
		v, ok := leaf(cur)
		if ok {
			it.disown(v) // the stored value may be shared with its source
		}
		return v, ok
	}) {
		return false
	}
	// The members of an unpacked union share their storage: after a store
	// into one, the innermost union first, the others follow it.
	for i := len(l.unions) - 1; i >= 0; i-- {
		st := l.unions[i]
		ul := &lval{sym: l.sym, isReturn: l.isReturn, obj: l.obj, static: l.static, path: l.path[:st.at:st.at]}
		written := l.path[st.at]
		if !it.update(at, ul, func(u Const) (Const, bool) {
			return it.syncUnion(u, st.u, written), true
		}) {
			return false
		}
	}
	return true
}

// syncUnion brings the members of an unpacked union value in line with
// member w, just written. A member that is integral, like w, takes w's bits
// from the least significant end, as the members of a packed union share
// them (LRM 7.3.1); any other member reads as its default. Reading a member
// other than the one last written is only partly defined by the LRM (7.3),
// so this is one reasonable choice, not the only one.
func (it *interp) syncUnion(u Const, t *Union, w int) Const {
	if u.Kind != ConstArray || w >= len(u.Elems) || len(u.Elems) != len(t.Members) {
		return u
	}
	src := u.Elems[w]
	elems := make([]Const, len(u.Elems))
	for i, m := range t.Members {
		switch {
		case i == w:
			elems[i] = src
		case src.Kind == ConstInt && IsIntegral(m.Type) && IsIntegral(t.Members[w].Type):
			bits := withSign(src.Int, false)
			elems[i] = it.b.conv(intConst(bits), m.Type)
		default:
			elems[i], _ = defaultValue(m.Type)
		}
	}
	return Const{Kind: ConstArray, Elems: elems}
}

// update replaces the value at l's path with f of it.
func (it *interp) update(at ast.Node, l *lval, f func(Const) (Const, bool)) bool {
	copied := 0
	big := !it.holdsWhole(l)
	if big && len(l.path) > 0 {
		// An aggregate stored into part of a value too large to hold whole
		// adds what it holds one by one to that value (see setPath).
		inner := f
		f = func(cur Const) (Const, bool) {
			v, ok := inner(cur)
			if ok && (v.Kind == ConstArray || v.Kind == ConstAssoc) && !it.draw(at, v.cells(maxConstDense), true) {
				return Const{}, false
			}
			return v, ok
		}
	}
	nv, ok := it.setPath(at, it.load(l), l.path, f, big, &copied)
	if !ok {
		return false
	}
	// Copying a large aggregate is real work: it counts against the step
	// budget, so a loop of such stores cannot run free.
	it.b.environment().steps += copied / 64
	switch {
	case l.isReturn:
		it.ret = nv
	case l.obj != nil:
		// An object outlives this call: what it holds is never owned.
		it.disown(nv)
		l.obj.fields[l.sym] = nv
	case l.static:
		it.disown(nv)
		it.b.environment().statics[l.sym] = nv
		it.b.environment().effect()
	default:
		it.vars[l.sym] = nv
	}
	return it.tick(at) // and stop now if that work used up the budget
}

// holdsWhole reports whether the variable l stores into has a type of at
// most maxConstDense values, so that it may be held one by one, as before
// arrays could be compact. One with more, of fixed size, is "too large to
// hold whole": what is written out in it is counted (see draw). A dynamic
// array or queue counts as one value here, as on devel: its size is bounded
// per value where it is made ("new[n]" at maxConstDense, a queue grown one
// element at a time), so it needs no budget shared across the evaluation.
func (it *interp) holdsWhole(l *lval) bool {
	var t Type
	if l.isReturn {
		t = it.retType
	} else {
		t = it.b.typeOfSymbol(l.sym)
	}
	if v, ok := it.whole[t]; ok {
		return v
	}
	_, ok := constLeaves(t, maxConstDense, 0)
	if it.whole == nil {
		it.whole = map[Type]bool{}
	}
	it.whole[t] = ok
	return ok
}

// draw counts n more values held one by one in a value too large to hold
// whole, against maxConstDense for the whole evaluation, so that however
// many such values a constant function writes into, together they hold at
// most that many (see setPath). It reports whether they fit; when they do
// not and refuse is set, it reports a limit of this tool.
func (it *interp) draw(at ast.Node, n int, refuse bool) bool {
	env := it.b.environment()
	if int(env.written)+n <= maxConstDense {
		env.written += int32(n)
		return true
	}
	if refuse {
		it.b.errorf(diag.CodeConstantLimit, "", at.Pos(), "this would hold more than %d values one by one in arrays too large to hold whole, the most svparse evaluates", maxConstDense)
		env.limit = true
	}
	return false
}

// denseOK reports whether n values may be held one by one (maxConstDense),
// as writing out a compact array (see Const.Elems) holds them, reporting a
// limit of this tool if not.
func (it *interp) denseOK(at ast.Node, n int) bool {
	if n <= maxConstDense {
		return true
	}
	it.b.errorf(diag.CodeConstantLimit, "", at.Pos(), "this writes out %d values one by one, more than the %d svparse evaluates", n, maxConstDense)
	it.b.environment().limit = true
	return false
}

// setPath returns root with the value at path replaced by leaf of it. Each
// ConstArray along the path is copied, sharing the rest, unless this call
// owns it, when it is written in place: so filling an array element by
// element costs one copy, not one per element. copied counts the elements
// copied.
//
// A compact array (see Const.Elems) is written out as a plain one on its
// first store, which copies it as a shared plain one would be, unless it
// holds more than maxConstDense elements: then the run holding the element
// is split around it, each store copying the runs and items.
//
// In a value too large to hold whole (big, see holdsWhole), each array
// written out or copied counts its elements against the evaluation's share
// (see draw): a compact one that does not fit has its run split instead,
// and a plain one that does not fit is refused. So a "t[i][i] = i" over a
// table of 2^24 values holds at most maxConstDense of them one by one.
func (it *interp) setPath(at ast.Node, root Const, path []int, leaf func(Const) (Const, bool), big bool, copied *int) (Const, bool) {
	if len(path) == 0 {
		return leaf(root)
	}
	if (root.Kind != ConstArray && root.Kind != ConstAssoc) || path[0] >= root.Len() {
		return root, true // a shape the type did not promise: nothing to write
	}
	if root.runs != nil && (root.Len() > maxConstDense || big && !it.draw(at, root.Len(), false)) {
		child, ok := it.setPath(at, root.Elem(path[0]), path[1:], leaf, big, copied)
		if !ok {
			return Const{}, false
		}
		it.disown(child) // a compact value owns nothing (see disown)
		// Splitting the run copies the items and puts them in normal form
		// again, work in proportion to them: a step for each, paid before
		// the work is done, so that the budget stops a loop of such stores
		// on time however many items there are.
		if !it.spend(at, len(root.Elems)+len(root.runs.runs)) {
			return Const{}, false
		}
		nv := root.withElem(path[0], child)
		if !it.denseOK(at, len(nv.Elems)) {
			return Const{}, false
		}
		return nv, true
	}
	if root.runs != nil {
		root = Const{Kind: root.Kind, Elems: root.dense()}
		*copied += len(root.Elems)
		if it.owned == nil {
			it.owned = map[*Const]bool{}
		}
		it.owned[&root.Elems[0]] = true
	}
	child, ok := it.setPath(at, root.Elem(path[0]), path[1:], leaf, big, copied)
	if !ok {
		return Const{}, false
	}
	if it.owned[&root.Elems[0]] {
		root.Elems[path[0]] = child
		return root, true
	}
	if big && !it.draw(at, len(root.Elems), true) {
		return Const{}, false
	}
	elems := make([]Const, len(root.Elems))
	copy(elems, root.Elems)
	elems[path[0]] = child
	*copied += len(elems)
	if it.owned == nil {
		it.owned = map[*Const]bool{}
	}
	it.owned[&elems[0]] = true
	return Const{Kind: root.Kind, Keys: root.Keys, Elems: elems}, true
}

// disown gives up ownership of the slices in v, which is about to be stored
// somewhere as a whole and so may now be shared: the next store into either
// copy copies again. Only owned slices are visited (an owned slice is only
// ever reached through owned ones), so this is cheap.
func (it *interp) disown(v Const) {
	if (v.Kind != ConstArray && v.Kind != ConstAssoc) || len(v.Elems) == 0 || !it.owned[&v.Elems[0]] {
		return
	}
	delete(it.owned, &v.Elems[0])
	for _, e := range v.Elems {
		it.disown(e)
	}
}

// mutating names the array methods that change their receiver (LRM 7.5.3,
// 7.10.2): they run as statements on a variable of the function.
var mutating = map[string]bool{
	"delete": true, "push_back": true, "push_front": true, "insert": true,
	"pop_front": true, "pop_back": true,
	"sort": true, "rsort": true, "reverse": true, "shuffle": true,
}

// mutate runs a method that changes a dynamic array or queue held by the
// function, returning what pop_front and pop_back remove.
func (it *interp) mutate(sc *Scope, call *ast.Call) (Const, bool) {
	m := call.Func.(*ast.MemberSelect)
	l, ok := it.lvalue(sc, m.X)
	if !ok {
		return Const{}, false
	}
	switch m.Member {
	case "sort", "rsort", "reverse", "shuffle":
		return Const{}, it.order(sc, call, l)
	}
	if call.With != nil {
		return Const{}, it.fail("13.4.3", call, "%s takes no with clause", m.Member)
	}
	if l.packed || l.grow {
		return Const{}, it.fail("13.4.3", call, "%s needs a dynamic array or queue", m.Member)
	}
	var elem Type
	bound, isQueue := -1, false
	switch t := Resolve(l.leafT).(type) {
	case *DynamicArray:
		elem = t.Elem
		if m.Member != "delete" {
			return Const{}, it.fail("7.5", call, "a dynamic array has no method %s", m.Member)
		}
	case *Queue:
		elem, bound, isQueue = t.Elem, t.Bound, true
	case *AssocArray:
		return it.assocDelete(sc, call, l, t)
	default:
		return Const{}, it.fail("13.4.3", call, "cannot call %s on %s in a constant function", m.Member, l.leafT)
	}
	args := make([]Const, len(call.Args))
	for i, a := range call.Args {
		target := elem
		if m.Member == "delete" || (m.Member == "insert" && i == 0) {
			target = nil // an index
		}
		v, ok := it.evalIn(sc, a, target)
		if !ok {
			return Const{}, false
		}
		args[i] = v
	}
	argInt := func(i int) (int64, bool) {
		n, ok := args[i].Int64()
		if !ok {
			return 0, it.fail("13.4.3", call.Args[i], "the index is not a known integer")
		}
		return n, true
	}
	want := map[string]int{"delete": -1, "push_back": 1, "push_front": 1, "insert": 2, "pop_front": 0, "pop_back": 0}[m.Member]
	if (want >= 0 && len(args) != want) || (want < 0 && len(args) > 1) {
		return Const{}, it.fail("13.4.3", call, "wrong number of arguments to %s", m.Member)
	}
	if l.skip {
		return Const{}, true
	}
	var popped Const
	ok = it.update(call, l, func(cur Const) (Const, bool) {
		if cur.runs != nil && !it.denseOK(call, cur.Len()) {
			return Const{}, false
		}
		old := cur.dense()
		var out []Const
		switch m.Member {
		case "delete":
			if len(args) == 0 {
				return Const{Kind: ConstArray}, true
			}
			if !isQueue {
				return Const{}, it.fail("7.5.3", call, "a dynamic array's delete takes no index")
			}
			i, ok := argInt(0)
			if !ok {
				return Const{}, false
			}
			if i < 0 || i >= int64(len(old)) {
				return cur, true
			}
			out = append(append(make([]Const, 0, len(old)-1), old[:i]...), old[i+1:]...)
		case "push_back":
			it.disown(args[0])
			out = append(append(make([]Const, 0, len(old)+1), old...), args[0])
		case "push_front":
			it.disown(args[0])
			out = append(append(make([]Const, 0, len(old)+1), args[0]), old...)
		case "insert":
			i, ok := argInt(0)
			if !ok {
				return Const{}, false
			}
			if i < 0 || i > int64(len(old)) {
				return cur, true // LRM 7.10.2.2: an invalid index does nothing
			}
			it.disown(args[1])
			out = make([]Const, 0, len(old)+1)
			out = append(append(append(out, old[:i]...), args[1]), old[i:]...)
		case "pop_front", "pop_back":
			if len(old) == 0 {
				popped, _ = defaultValue(elem) // LRM 7.10.2.4: the default, with a warning
				return cur, true
			}
			if m.Member == "pop_front" {
				popped, out = old[0], append([]Const(nil), old[1:]...)
			} else {
				popped, out = old[len(old)-1], append([]Const(nil), old[:len(old)-1]...)
			}
		}
		if bound >= 0 && len(out) > bound+1 {
			out = out[:bound+1] // a bounded queue keeps its first elements
		}
		// Each method builds a new slice: charge for it as for a copy.
		it.b.environment().steps += len(out) / 64
		return Const{Kind: ConstArray, Elems: out}, true
	})
	return popped, ok
}

// newArray evaluates "new[n]" or "new[n](src)" for a dynamic array: n
// elements, taken from src as far as it goes and defaulted after (LRM 7.5.1).
func (it *interp) newArray(sc *Scope, e *ast.NewArray, target Type) (Const, bool) {
	da, ok := Resolve(target).(*DynamicArray)
	if !ok {
		return Const{}, it.fail("7.5.1", e, "new[] makes a dynamic array, not %s", target)
	}
	sz, ok := it.index(sc, e.Size)
	if !ok {
		return Const{}, false
	}
	if sz < 0 {
		return Const{}, it.fail("7.5.1", e, "new[%d] is not a size a constant function can hold", sz)
	}
	if sz > maxConstDense {
		it.b.errorf(diag.CodeConstantLimit, "", e.Pos(), "new[%d] is more than the %d values svparse evaluates", sz, maxConstDense)
		it.b.environment().limit = true
		return Const{}, false
	}
	var src Const
	if e.Init != nil {
		if src, ok = it.evalIn(sc, e.Init, target); !ok {
			return Const{}, false
		}
	}
	d, ok := defaultValue(da.Elem)
	if !ok {
		return Const{}, it.fail("7.5.1", e, "%s cannot be held in a constant function", da.Elem)
	}
	out := make([]Const, sz)
	for i := range out {
		if i < src.Len() {
			out[i] = src.Elem(i)
		} else {
			out[i] = d
		}
	}
	it.b.environment().steps += int(sz) / 64
	return Const{Kind: ConstArray, Elems: out}, true
}

// execForeach runs "foreach (arr[i, j]) body" (LRM 12.7.3): each named loop
// variable walks its dimension, a fixed-size one from its left bound to its
// right, a dynamic array or queue from 0 to its size at the start of the walk.
// An empty name skips its dimension.
func (it *interp) execForeach(sc *Scope, s *ast.Foreach) (flow, bool) {
	inner := sc
	if fs, ok := it.b.m.ScopeOf(s); ok {
		inner = fs
	}
	arr, ok := it.evalIn(sc, s.Array, nil)
	if !ok {
		return flowNext, false
	}
	be := it.bound(sc, s.Array, nil)
	if be == nil {
		return flowNext, false
	}
	var walk func(dim int, t Type, v Const) (flow, bool)
	walk = func(dim int, t Type, v Const) (flow, bool) {
		if dim == len(s.Vars) {
			if !it.tick(s.Body) {
				return flowNext, false
			}
			return it.exec(inner, s.Body)
		}
		// The indices are worked out as the walk goes, not listed: a
		// dimension may have 2^24 elements (LRM 7.4.2).
		var rng Range
		count, fromRange := 0, true
		var elem Type
		switch t := Resolve(t).(type) {
		case *UnpackedArray:
			elem = t.Elem
			rng, count = t.Range, t.Range.Size()
		case *AssocArray:
			// Keys in index order; the loop variable takes each key.
			var sym *Symbol
			if s.Vars[dim] != "" {
				sym, _ = inner.Own(s.Vars[dim])
			}
			for pos, k := range v.Keys {
				if sym != nil {
					it.vars[sym] = it.b.conv(k, it.b.typeOfSymbol(sym))
				}
				fl, ok := walk(dim+1, t.Elem, v.Elem(pos))
				if !ok || fl == flowReturn {
					return fl, ok
				}
				if fl == flowBreak {
					return flowBreak, true
				}
			}
			return flowNext, true
		case *DynamicArray, *Queue:
			if _, isQ := t.(*Queue); isQ {
				elem = t.(*Queue).Elem
			} else {
				elem = t.(*DynamicArray).Elem
			}
			count, fromRange = v.Len(), false
		default:
			// The bits of a packed value, as the last dimension.
			r, _, ok := packedLayout(t)
			if !ok || dim != len(s.Vars)-1 {
				return flowNext, it.fail("12.7.3", s, "foreach cannot walk %s in a constant function", t)
			}
			rng, count = r, r.Size()
		}
		if s.Vars[dim] == "" {
			// A skipped dimension is not iterated: go on into its first
			// element's dimensions.
			var ev Const
			if v.Kind == ConstArray && v.Len() > 0 {
				ev = v.Elem(0)
			}
			return walk(dim+1, elem, ev)
		}
		sym, _ := inner.Own(s.Vars[dim])
		for pos := range count {
			i := int64(pos)
			if fromRange {
				i = rangeIndex(rng, pos)
			}
			if sym != nil {
				it.vars[sym] = intConst(svint.FromInt64(32, i).AsSigned())
			}
			var ev Const
			if v.Kind == ConstArray && pos < v.Len() {
				ev = v.Elem(pos)
			}
			fl, ok := walk(dim+1, elem, ev)
			if !ok || fl == flowReturn {
				return fl, ok
			}
			if fl == flowBreak {
				return flowBreak, true
			}
		}
		return flowNext, true
	}
	fl, ok := walk(0, be.Type(), arr)
	if fl == flowBreak {
		fl = flowNext
	}
	return fl, ok
}

// rangeIndex is the index at position pos of range r, counted from its left
// bound.
func rangeIndex(r Range, pos int) int64 {
	if r.Left > r.Right {
		return int64(r.Left) - int64(pos)
	}
	return int64(r.Left) + int64(pos)
}

// rangeIndices lists a dimension's indices from its left bound to its right.
func rangeIndices(r Range) []int64 {
	out := make([]int64, 0, r.Size())
	step := int64(1)
	if r.Left > r.Right {
		step = -1
	}
	for i := int64(r.Left); ; i += step {
		out = append(out, i)
		if i == int64(r.Right) {
			return out
		}
	}
}

// keyWalks names the associative array methods that step a key variable
// through the keys (LRM 7.9.4 to 7.9.7).
var keyWalks = map[string]bool{"first": true, "last": true, "next": true, "prev": true}

// rhsValue evaluates an expression whose value a statement uses: the right
// side of an assignment, a condition or a call made as a statement. Besides
// ordinary expressions it runs the ones with an effect on the function's
// variables, which only make sense whole: new[], pop_front and pop_back,
// and first, last, next and prev.
func (it *interp) rhsValue(sc *Scope, e ast.Expr, target Type) (Const, bool) {
	var val Const
	var ok bool
	switch r := unparen(e).(type) {
	case *ast.NewArray:
		return it.newArray(sc, r, target)
	case *ast.Call:
		m, isMethod := r.Func.(*ast.MemberSelect)
		switch {
		case isMethod && mutating[m.Member]:
			val, ok = it.mutate(sc, r)
		case isMethod && keyWalks[m.Member] && it.assocReceiver(sc, m.X):
			val, ok = it.keyWalk(sc, r)
		default:
			return it.evalIn(sc, e, target)
		}
		if ok && target != nil {
			val = it.b.convAssign(val, target)
		}
		return val, ok
	}
	return it.evalIn(sc, e, target)
}

// assocReceiver reports whether x is an associative array, whose first,
// last, next and prev set a key variable; an enum's methods of those names
// only return a value (LRM 6.19.5).
func (it *interp) assocReceiver(sc *Scope, x ast.Expr) bool {
	be := it.bound(sc, x, nil)
	if be == nil {
		return true // keyWalk reports it
	}
	_, isEnum := Resolve(be.Type()).(*Enum)
	return !isEnum
}

// assocIndex selects m[k] of an associative array as an assignment target.
// A key that is not there yet is added with the element's default, so that
// a member or element of it can be assigned too (LRM 7.8.6, 7.9). A key with
// an x or z bit makes the store one that is ignored.
func (it *interp) assocIndex(sc *Scope, e *ast.Index, l *lval, aa *AssocArray) (*lval, bool) {
	kc, ok := it.evalIn(sc, e.Index, aa.Index)
	if !ok {
		return nil, false
	}
	key, valid := it.b.assocKey(kc, aa)
	l.leafT = aa.Elem
	if !valid || l.skip {
		l.skip = true
		return l, true
	}
	cur, _ := it.valueAt(l)
	pos, found := assocFind(cur, key)
	if !found {
		d, ok := defaultValue(aa.Elem)
		if !ok {
			return nil, it.fail("7.8", e, "%s cannot be held in a constant function", aa.Elem)
		}
		mapL := *l
		if !it.update(e, &mapL, func(m Const) (Const, bool) {
			if m.Kind != ConstAssoc {
				m = Const{Kind: ConstAssoc}
			}
			return assocInsert(m, key, d), true
		}) {
			return nil, false
		}
	}
	l.path = append(l.path, pos)
	return l, true
}

// assocDelete runs m.delete() and m.delete(k) (LRM 7.9.2).
func (it *interp) assocDelete(sc *Scope, call *ast.Call, l *lval, aa *AssocArray) (Const, bool) {
	m := call.Func.(*ast.MemberSelect)
	if m.Member != "delete" {
		return Const{}, it.fail("7.9", call, "an associative array has no method %s that changes it", m.Member)
	}
	if len(call.Args) > 1 {
		return Const{}, it.fail("7.9.2", call, "delete takes at most one key")
	}
	var key Const
	valid := true
	if len(call.Args) == 1 {
		kc, ok := it.evalIn(sc, call.Args[0], aa.Index)
		if !ok {
			return Const{}, false
		}
		key, valid = it.b.assocKey(kc, aa)
	}
	if l.skip || !valid {
		return Const{}, true
	}
	return Const{}, it.update(call, l, func(cur Const) (Const, bool) {
		if len(call.Args) == 0 || cur.Kind != ConstAssoc {
			return Const{Kind: ConstAssoc}, true
		}
		return assocDelete(cur, key), true
	})
}

// keyWalk runs first(k), last(k), next(k) or prev(k) on an associative
// array: it sets the variable k to the key found and returns 1, or returns 0
// and leaves k as it was (LRM 7.9.4 to 7.9.7).
func (it *interp) keyWalk(sc *Scope, call *ast.Call) (Const, bool) {
	m := call.Func.(*ast.MemberSelect)
	ret := func(r int64) Const { return intConst(svint.FromInt64(32, r).AsSigned()) }
	be := it.bound(sc, m.X, nil)
	if be == nil {
		return Const{}, false
	}
	aa, isAssoc := Resolve(be.Type()).(*AssocArray)
	if !isAssoc {
		return Const{}, it.fail("7.9", call, "%s needs an associative array", m.Member)
	}
	if len(call.Args) != 1 {
		return Const{}, it.fail("7.9", call, "%s takes one key variable", m.Member)
	}
	arr, ok := it.evalIn(sc, m.X, nil)
	if !ok {
		return Const{}, false
	}
	kl, ok := it.lvalue(sc, call.Args[0])
	if !ok {
		return Const{}, false
	}
	if len(arr.Keys) == 0 {
		return ret(0), true
	}
	pos := -1
	switch m.Member {
	case "first":
		pos = 0
	case "last":
		pos = len(arr.Keys) - 1
	default:
		cur, ok := it.evalIn(sc, call.Args[0], nil)
		if !ok {
			return Const{}, false
		}
		key, valid := it.b.assocKey(cur, aa)
		if !valid {
			return ret(0), true
		}
		i, found := assocFind(arr, key)
		if m.Member == "next" {
			if found {
				i++
			}
			if i < len(arr.Keys) {
				pos = i
			}
		} else if i > 0 {
			pos = i - 1
		}
	}
	if pos < 0 {
		return ret(0), true
	}
	if kl.skip {
		return ret(1), true
	}
	if !it.storeAt(call, kl, arr.Keys[pos]) {
		return Const{}, false
	}
	return ret(1), true
}

// order runs sort, rsort or reverse on an array of the function (LRM 7.12.2).
func (it *interp) order(sc *Scope, call *ast.Call, l *lval) bool {
	be, ok := it.bound(sc, call, nil).(*BCall)
	if !ok || l.packed || l.grow {
		return it.fail("7.12.2", call, "cannot order this value in a constant function")
	}
	if l.skip {
		return true
	}
	cur, ok := it.valueAt(l)
	if !ok {
		return true
	}
	next, ok := it.b.orderArray(be, l.leafT, cur)
	if !ok {
		return false
	}
	return it.update(call, l, func(Const) (Const, bool) { return next, true })
}

// taggedLvalue selects a member of a tagged union as an assignment target:
// only the member the union holds can be written; changing the member takes
// a tagged expression (LRM 7.3.2).
func (it *interp) taggedLvalue(e *ast.MemberSelect, l *lval, u *Union) (*lval, bool) {
	cur, _ := it.valueAt(l)
	tag, _ := taggedTag(cur)
	for i, m := range u.Members {
		if !ident.Same(m.Name, e.Member) {
			continue
		}
		if i != tag || m.Type == Void {
			return nil, it.fail("7.3.2", e, "member %s of %s can only be set by a tagged expression while the union holds another member", m.Name, l.leafT)
		}
		l.path = append(l.path, 1)
		l.leafT = m.Type
		return l, true
	}
	return nil, it.fail("7.3.2", e, "no member %q in %s", e.Member, l.leafT)
}

// match reports whether value v of type t matches pattern p (LRM 12.6),
// setting each pattern variable it binds in binds.
func (it *interp) match(outer, inner *Scope, p ast.Expr, v Const, t Type, binds map[*Symbol]Const) (bool, bool) {
	if !it.tick(p) {
		return false, false
	}
	switch p := p.(type) {
	case *ast.Paren:
		return it.match(outer, inner, p.X, v, t, binds)
	case *ast.PatternWild:
		return true, true
	case *ast.PatternBind:
		if sym, ok := inner.Own(p.Name); ok {
			binds[sym] = it.b.conv(v, it.b.typeOfSymbol(sym))
		}
		return true, true
	case *ast.PatternTagged:
		u, ok := Resolve(t).(*Union)
		if !ok || !u.Tagged {
			return false, it.fail("12.6", p, "a tagged pattern needs a tagged union, not %s", t)
		}
		tag, known := taggedTag(v)
		for i, m := range u.Members {
			if !ident.Same(m.Name, p.Member) {
				continue
			}
			if !known || tag != i {
				return false, true
			}
			if p.Sub == nil {
				return true, true
			}
			return it.match(outer, inner, p.Sub, v.Elems[1], m.Type, binds)
		}
		return false, it.fail("12.6", p, "%s has no member %s", t, p.Member)
	case *ast.PatternStruct:
		st, ok := Resolve(t).(*Struct)
		if !ok || st.Packed || v.Kind != ConstArray || len(v.Elems) != len(st.Members) {
			return false, it.fail("12.6", p, "a struct pattern needs an unpacked struct, not %s", t)
		}
		for k, item := range p.Items {
			idx := k
			if name := p.Names[k]; name != "" {
				idx = -1
				for i, m := range st.Members {
					if ident.Same(m.Name, name) {
						idx = i
					}
				}
			}
			if idx < 0 || idx >= len(st.Members) {
				return false, it.fail("12.6", p, "no member %q in %s", p.Names[k], t)
			}
			ok, good := it.match(outer, inner, item, v.Elems[idx], st.Members[idx].Type, binds)
			if !good || !ok {
				return false, good
			}
		}
		return true, true
	}
	// A constant expression: the value must equal it (LRM 12.6).
	c, ok := it.evalIn(outer, p, t)
	if !ok {
		return false, false
	}
	return constSame(c, it.b.conv(v, t)), true
}

// matchAndGuard matches subject against pattern p and, if it matches, sets
// the pattern's variables and checks the guard (LRM 12.6).
func (it *interp) matchAndGuard(outer, inner *Scope, subject ast.Expr, p, guard ast.Expr) (bool, bool) {
	be := it.bound(outer, subject, nil)
	if be == nil {
		return false, false
	}
	v, ok := it.evalIn(outer, subject, nil)
	if !ok {
		return false, false
	}
	binds := map[*Symbol]Const{}
	matched, ok := it.match(outer, inner, p, v, be.Type(), binds)
	if !ok || !matched {
		return false, ok
	}
	for sym, c := range binds {
		it.vars[sym] = c
	}
	if guard == nil {
		return true, true
	}
	return it.truthy(inner, guard)
}

// execIfMatches runs "if (x matches p [&&& g]) a else b" (LRM 12.6.2).
func (it *interp) execIfMatches(sc *Scope, s *ast.If) (flow, bool) {
	inner := sc
	if ps, ok := it.b.m.ScopeOf(s); ok {
		inner = ps
	}
	ok, good := it.matchAndGuard(sc, inner, s.Cond, s.Pattern, s.Guard)
	if !good {
		return flowNext, false
	}
	if ok {
		return it.exec(inner, s.Then)
	}
	return it.exec(sc, s.Else)
}

// execCaseMatches runs "case (x) matches": the first item whose pattern
// matches and whose guard holds runs (LRM 12.6.1).
func (it *interp) execCaseMatches(sc *Scope, s *ast.Case) (flow, bool) {
	var deflt ast.Stmt
	haveDefault := false
	for i := range s.Items {
		item := &s.Items[i]
		if item.Default {
			deflt, haveDefault = item.Body, true
			continue
		}
		inner := sc
		if ps, ok := it.b.m.ScopeOf(item); ok {
			inner = ps
		}
		for _, p := range item.Exprs {
			ok, good := it.matchAndGuard(sc, inner, s.Subject, p, item.Guard)
			if !good {
				return flowNext, false
			}
			if ok {
				return it.exec(inner, item.Body)
			}
		}
	}
	if haveDefault {
		return it.exec(sc, deflt)
	}
	return flowNext, true
}
