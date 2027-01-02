package sema

import (
	"slices"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
	"github.com/jfetkotto/svparse/v2/svint"
)

// What the operands of a case and of "inside" are worked out in. Both extend
// their operands before the operators in them apply, so that "4'hf + 4'h1" is
// 16 beside a 5-bit value, but not alike: a case has one type for all of its
// expressions (see caseType), "inside" one for each comparison (see setTypes).

// ---- inside (LRM 11.4.13, 12.5.4) ----

// memberTypes are the types a member of a set is compared in: lo for a value,
// lo and hi for the bounds of a range. One is Invalid if the operands have no
// type in common.
type memberTypes struct{ lo, hi Type }

// setTypes gives the types that x is compared in with each member of a set, and
// works the members out in them. x keeps its own type, as it may be compared in
// several (see leftSide).
//
// "inside" is the OR of its comparisons with "==?", or with ">=" and "<=" for a
// range (LRM 11.4.13), and each of those extends its own two operands (LRM
// 11.6.1, 11.8.1). So no member has a say in how another is compared. slang
// takes x and the whole set to one type instead. This function alone decides
// which it is, for the operator and for "case ... inside".
func setTypes(x BoundExpr, set []BoundExpr) []memberTypes {
	types := make([]memberTypes, len(set))
	one := func(m BoundExpr) Type {
		if m == nil {
			return Invalid
		}
		t := unify(x.Type(), m.Type())
		propagate(m, t)
		return t
	}
	for i, m := range set {
		if r, ok := m.(*BRange); ok {
			types[i] = memberTypes{one(r.Lo), one(r.Hi)}
		} else {
			types[i] = memberTypes{one(m), Invalid}
		}
	}
	return types
}

// leftSide is the value of the left side of "inside", evaluated once (LRM
// 12.5) and known in the type of each comparison.
type leftSide struct {
	val Const
	// spine is set instead of val if the value differs from one type to
	// another: the operators that take their width from around them, over
	// operands that have been evaluated.
	spine BoundExpr
	forms []leftForm
}

type leftForm struct {
	typ Type
	val Const
}

// heldValue is an operand that has been evaluated.
type heldValue struct {
	exprInfo
	c Const
}

// leftIn is x in the type of the comparisons, if they all have one and x is of
// another, and nil if x itself will do or none does for all. It is found when x
// is bound, as that is all that most sets need.
func leftIn(x BoundExpr, types []memberTypes) (in BoundExpr, several bool) {
	if !IsIntegral(x.Type()) || !takesWidth(x) && !takesSign(x) {
		return nil, false
	}
	var t Type
	for _, m := range types {
		for _, mt := range []Type{m.lo, m.hi} {
			switch {
			case IsInvalid(mt) || !IsIntegral(mt):
			case t == nil:
				t = mt
			case !sameShape(t, mt):
				return nil, true
			}
		}
	}
	if t == nil || sameShape(x.Type(), t) {
		return nil, false
	}
	in = copySpine(x)
	propagate(in, t)
	return in, false
}

// evalLeft evaluates x, for which in and several are what leftIn gave.
func (b *binder) evalLeft(x, in BoundExpr, several bool) (leftSide, bool) {
	if several {
		spine, ok := b.hold(x)
		return leftSide{spine: spine}, ok
	}
	if in == nil {
		in = x
	}
	c, ok := b.evalWide(in)
	return leftSide{val: c}, ok
}

func sameShape(a, b Type) bool {
	return widthOf(a) == widthOf(b) && IsSigned(a) == IsSigned(b) && IsFourState(a) == IsFourState(b)
}

// in is the value of l in the type t of a comparison.
func (l *leftSide) in(b *binder, t Type) (*Const, bool) {
	if l.spine == nil {
		return &l.val, true
	}
	if IsInvalid(t) || !IsIntegral(t) {
		t = l.spine.Type()
	}
	for i := range l.forms {
		if sameShape(l.forms[i].typ, t) {
			return &l.forms[i].val, true
		}
	}
	x := copySpine(l.spine)
	propagate(x, t)
	c, ok := b.evalWide(x)
	if ok {
		l.forms = append(l.forms, leftForm{t, c})
	}
	return &c, ok
}

// hold is be with the operands evaluated that are the same in whatever type it
// is worked out, in the order and with the branches left out that evaluating it
// has. What they do, such as a pop_front, is then done once.
func (b *binder) hold(be BoundExpr) (BoundExpr, bool) {
	leaf := func(be BoundExpr) (BoundExpr, bool) {
		c, ok := b.evalText(be)
		return &heldValue{exprInfo{be.Type(), be.Source()}, c}, ok
	}
	switch n := be.(type) {
	case *BLiteral:
		return n, true
	case *BUnary:
		if n.Op != "+" && n.Op != "-" && n.Op != "~" {
			break
		}
		x, ok := b.hold(n.X)
		h := *n
		h.X = x
		return &h, ok
	case *BBinary:
		if !arithOps[n.Op] && !shiftOps[n.Op] {
			break
		}
		x, ok := b.hold(n.X)
		if !ok {
			b.alsoEval(n.Y)
			return nil, false
		}
		right := b.hold
		if shiftOps[n.Op] {
			right = leaf // self-determined (LRM 11.6.1)
		}
		y, ok := right(n.Y)
		h := *n
		h.X, h.Y = x, y
		return &h, ok
	case *BCond:
		c, ok := leaf(n.Cond)
		if !ok {
			return nil, false
		}
		h := *n
		h.Cond = c
		v := c.(*heldValue).c
		if v.Kind == ConstUnbounded || v.Kind == ConstArray || v.Kind == ConstAssoc {
			return &h, true // no condition, which evaluating h reports
		}
		t := svint.Truth(truth(v))
		if t != svint.Bit0 {
			if h.Then, ok = b.hold(n.Then); !ok {
				return nil, false
			}
		}
		if t != svint.Bit1 {
			if h.Else, ok = b.hold(n.Else); !ok {
				return nil, false
			}
		}
		return &h, true
	}
	return leaf(be)
}

// copySpine copies the nodes of be that propagate changes.
func copySpine(be BoundExpr) BoundExpr {
	switch n := be.(type) {
	case *BLiteral:
		if n.Kind == ast.LitUnbasedUnsized {
			c := *n
			return &c
		}
	case *BUnary:
		c := *n
		c.X = copySpine(n.X)
		return &c
	case *BBinary:
		c := *n
		c.X, c.Y = copySpine(n.X), copySpine(n.Y)
		return &c
	case *BCond:
		c := *n
		c.Then, c.Else = copySpine(n.Then), copySpine(n.Else)
		return &c
	}
	return be
}

// evalMembership compares x with the member m of a set in the types t: 1, 0 or x
// (LRM 11.4.13). It is not valid, with ok set, if there is no comparison of
// integral values to make.
func (b *binder) evalMembership(at ast.Expr, x *leftSide, m BoundExpr, t memberTypes) (v svint.Value, ok bool) {
	r, isRange := m.(*BRange)
	if !isRange {
		c, ok := b.evalWide(m)
		if !ok || c.Kind != ConstInt {
			return svint.Value{}, ok
		}
		return b.compareIn(at, svint.WildEq, x, &c, t.lo)
	}
	lo, ok1 := b.evalWide(r.Lo)
	hi, ok2 := b.evalWide(r.Hi)
	if !ok1 || !ok2 {
		return svint.Value{}, false
	}
	// "$" is the lowest or highest value of the type of x (LRM 11.4.13), so
	// only the other bound says anything.
	switch {
	case lo.Kind == ConstUnbounded && hi.Kind == ConstInt:
		return b.compareIn(at, svint.Le, x, &hi, t.hi)
	case hi.Kind == ConstUnbounded && lo.Kind == ConstInt:
		return b.compareIn(at, svint.Ge, x, &lo, t.lo)
	case lo.Kind != ConstInt || hi.Kind != ConstInt:
		return svint.Value{}, true
	}
	ge, ok := b.compareIn(at, svint.Ge, x, &lo, t.lo)
	if !ok || !ge.Valid() {
		return ge, ok
	}
	le, ok := b.compareIn(at, svint.Le, x, &hi, t.hi)
	if !ok || !le.Valid() {
		return le, ok
	}
	return svint.LogicalAnd(ge, le), true
}

// compareIn applies f, which extends its operands itself, to x and y in the type
// t. Both have been worked out in it.
func (b *binder) compareIn(at ast.Expr, f func(x, y svint.Value) svint.Value, x *leftSide, y *Const, t Type) (svint.Value, bool) {
	c, ok := x.in(b, t)
	switch {
	case !ok || c.Kind != ConstInt:
		return svint.Value{}, ok
	case c.wide == 0 && y.wide == 0:
		return f(c.Int, y.Int), true
	case !overWide(t):
		return svint.Value{}, true
	}
	v, w, ok := b.alike(at, *c, *y, t)
	if !ok {
		return svint.Value{}, false
	}
	return f(v, w), true
}

// ---- case (LRM 12.5, 27.5) ----

// boundCase is a case statement or generate with all of its expressions bound,
// as the type they are compared in rests on every one of them. It is not
// changed once made.
type boundCase struct {
	byType  bool // ordinary case with type references (LRM 6.23)
	subj    caseExpr
	items   []caseExpr
	varying []varyingLabel // forbidden references in a constant function
	// typ is the type all are worked out in, of those whose type is known
	// and numeric; all says that is every one (see caseType).
	typ   Type
	all   bool
	width int // of typ, if it fits an integral value
	// types are those of each item of a "case ... inside", and left and
	// several what leftIn gives for them.
	types   []memberTypes
	left    BoundExpr
	several bool
}

type varyingLabel struct {
	index int
	at    ast.Expr
}

// caseExpr is an expression of a case.
type caseExpr struct {
	src  ast.Expr
	item int // the index of the case item it is written in
	be   BoundExpr
	own  int // the width of its self-determined type, if integral
	// width and sign say that its value rests on the width it is worked out
	// in, and on whether that is unsigned (see takesWidth and takesSign).
	width, sign bool
	// ds is what binding it found, reported once the search gets to it, as
	// an item after the matching one is not evaluated (LRM 12.5). limit and
	// gaveUp are what it left in the environment.
	ds            []diag.Diagnostic
	limit, gaveUp bool
}

// A type reference can only be compared with another type reference
// (LRM 6.23), even in an item after the first match (LRM 12.5).
func caseTypeRef(e ast.Expr) bool {
	_, ok := unparen(e).(*ast.TypeRef)
	return ok
}

const mixedTypeCase = "a case cannot compare a type reference with a value"

// bindCase binds subject and the expressions of items, which have src and item
// set, for a case or, if inside is set, a "case ... inside". In a constant
// function local gives the scope for checking names inside type() (LRM 13.4.3).
func (b *binder) bindCase(subject ast.Expr, items []caseExpr, kind string, inside bool, local *Scope) *boundCase {
	c := &boundCase{subj: caseExpr{src: subject}, items: items}
	saved := b.set
	b.set = diag.Set{}
	env := b.environment()
	if kind == "case" && !inside {
		byType := caseTypeRef(subject)
		c.byType = byType
		for i := range items {
			e := items[i].src
			if e != nil && caseTypeRef(e) != byType {
				c.byType = true
				b.errorf(diag.CodeInvalidExpression, "6.23", e.Pos(), mixedTypeCase)
			}
		}
	}
	if c.byType {
		// Every type expression must bind, even after a match. Collect
		// those diagnostics together since there is no value to evaluate.
		savedLocal := b.caseLocal
		b.caseLocal = local
		c.subj.be = b.bindSelf(subject)
		for i := range items {
			if env.limit {
				break
			}
			items[i].be = b.bindSelf(items[i].src)
		}
		b.caseLocal = savedLocal
	} else {
		c.subj.be = b.bindSelf(subject)
	}
	c.subj.ds = b.diags()
	b.set = saved
	c.subj.limit = env.limit
	if c.byType || env.limit || !c.subj.typed() {
		return c
	}
	gaveUp := env.gaveUp
	for i := range items {
		it := &items[i]
		// Quiet, as it may be one that is not evaluated. The name check
		// notes the upward references of all.
		q := &binder{m: b.m, scope: b.scope, env: b.env, tc: b.tc, quiet: true, building: b.building, hierarchical: b.hierarchical, outer: b.around()}
		steps := env.steps
		if inside {
			it.be = q.bindSetMember(it.src)
		} else {
			it.be = q.bindSelf(it.src)
		}
		it.ds = q.diags()
		it.limit, it.gaveUp = env.limit, env.gaveUp
		env.limit, env.gaveUp = false, gaveUp
		if it.limit {
			env.steps = steps
			break // the search stops here if it gets here, and another could cost as much
		}
	}
	if inside {
		set := make([]BoundExpr, len(items))
		for i := range items {
			set[i] = items[i].be
		}
		c.types = setTypes(c.subj.be, set)
		c.left, c.several = leftIn(c.subj.be, c.types)
		return c
	}
	c.typ, c.all = caseType(&c.subj, items, kind)
	if !IsReal(c.typ) && !overWide(c.typ) {
		c.width = widthOf(c.typ)
	}
	return c
}

// bindSetMember binds a member of the set of a "case ... inside", nil if it is one
// that is not evaluated.
func (b *binder) bindSetMember(e ast.Expr) BoundExpr {
	vr, ok := e.(*ast.ValueRange)
	if !ok {
		return b.bindSelf(e)
	}
	if vr.Tolerance != "" {
		return nil
	}
	lo, hi := b.bindSelf(vr.Lo), b.bindSelf(vr.Hi)
	if lo == nil || hi == nil {
		return nil
	}
	return &BRange{exprInfo{Invalid, e}, lo, hi}
}

// caseType is the type that the subject and the items of a case are compared
// in, and works them out in it: as wide as the widest, those after the one that
// matches too, and signed only if all are (LRM 12.5). With a real operand
// ordinary case compares in real precision, or shortreal if that is the only
// floating type. Integral expressions then keep their own width and sign
// until conversion (LRM 6.12, 11.3.1, 11.8.2).
func caseType(subj *caseExpr, items []caseExpr, kind string) (t Type, all bool) {
	w, signed, four, all := 0, true, false, true
	var floating Type
	each := func(f func(e *caseExpr)) {
		f(subj)
		for i := range items {
			f(&items[i])
		}
	}
	each(func(e *caseExpr) {
		if e.be != nil && IsReal(e.be.Type()) {
			if !Matches(e.be.Type(), typeShortr) {
				floating = typeReal
			} else if floating == nil {
				floating = typeShortr
			}
			return
		}
		if e.be == nil || !IsIntegral(e.be.Type()) {
			all = false
			return
		}
		et := e.be.Type()
		own, known := Bits(et)
		if !known {
			all = false
			return
		}
		e.own, e.width, e.sign = own, takesWidth(e.be), takesSign(e.be)
		w, signed, four = max(w, own), signed && IsSigned(et), four || IsFourState(et)
	})
	if floating != nil && kind == "case" {
		return floating, all
	}
	if w == 0 {
		return Invalid, false
	}
	if floating != nil {
		return intT(w+1, true, four), all
	}
	t = intT(w, signed, four)
	each(func(e *caseExpr) {
		if e.be != nil {
			propagate(e.be, t)
		}
	})
	return t, all
}

// typed reports whether e can be evaluated.
func (e *caseExpr) typed() bool {
	if r, ok := e.be.(*BRange); ok {
		lo, hi := caseExpr{be: r.Lo}, caseExpr{be: r.Hi}
		return lo.typed() && hi.typed()
	}
	return e.be != nil && (!IsInvalid(e.be.Type()) || tooManyBits(e.be))
}

// reach notes that the search got to e: what binding it found counts now.
func (b *binder) reach(e *caseExpr) {
	b.set.AddAll(e.ds)
	if e.limit || e.gaveUp {
		env := b.environment()
		env.limit, env.gaveUp = env.limit || e.limit, env.gaveUp || e.gaveUp
	}
}

// comparable reports whether comparing the subject with the item e gives the
// same whatever the types are that caseType did not know. They could make the
// type wider, or unsigned if it is signed. The first is nothing to operands that
// have a value of their own, and the second nothing to those of them that have
// the same width and extend no operand with its sign.
func (c *boundCase) comparable(e *caseExpr) bool {
	switch {
	case c.all || c.typ == typeReal:
		return true
	case c.typ == typeShortr:
		// A later real could preserve bits lost in a shortreal conversion.
		return c.subj.own <= 24 && e.own <= 24
	case c.subj.width || e.width:
		return false
	}
	return !IsSigned(c.typ) || c.subj.own == e.own && !c.subj.sign && !e.sign
}

// caseValue converts v to the comparison type (LRM 11.8.2, 12.5). Integral
// comparisons can skip conversion at equal widths, or for a wide value set
// up to its top, which conv would take for the top of a wider unsigned type.
func (b *binder) caseValue(c *boundCase, v *Const) {
	switch {
	case IsReal(c.typ):
		// Conversion clears individual x and z bits (LRM 6.12.1).
		if v.Kind == ConstInt && !v.Int.IsKnown() {
			v.Int = twoState(v.Int)
		}
		if v.Kind == ConstInt || v.wide != 0 {
			*v = b.conv(*v, c.typ)
		}
	case v.Kind != ConstInt || IsInvalid(c.typ):
	case v.wide == 0 && v.Int.Width() == c.width:
	case v.wide != 0 && !IsSigned(c.typ) && topBit(v.Int) != svint.Bit0:
	default:
		*v = b.conv(*v, c.typ)
	}
}

// caseMatch reports whether x matches the item y, values in the type of the
// case, by the rule of kind: "case", or "casez" or "casex", where bits that are
// z, or x or z, are not compared (LRM 12.5.1). known is false for two that cannot
// be told apart here.
func caseMatch(kind string, x, y *Const) (match, known bool) {
	if kind != "casez" && kind != "casex" {
		if x.Kind == ConstReal && y.Kind == ConstReal {
			return x.Real == y.Real, true
		}
		if x.Kind == ConstInt && y.Kind == ConstInt && x.wide == 0 && y.wide == 0 {
			return svint.CaseEq(x.Int, y.Int).Bit(0) == svint.Bit1, true
		}
		return CaseEqual(*x, *y)
	}
	p, q := x.Int, y.Int
	if x.wide != 0 || y.wide != 0 {
		if x.Kind != ConstInt || y.Kind != ConstInt || x.wide != y.wide {
			return false, false
		}
		// The bits above those kept repeat the top one of each.
		w := max(p.Width(), q.Width())
		p, q = repeatTop(p, w), repeatTop(q, w)
	}
	wild := func(bit svint.Bit) bool {
		return bit == svint.BitZ || kind == "casex" && bit == svint.BitX
	}
	for i := range p.Width() {
		if a, b := p.Bit(i), q.Bit(i); a != b && !wild(a) && !wild(b) {
			return false, true
		}
	}
	return true, true
}

// varyingSize reports the clause that prevents a skipped size query from
// being constant. A fixed dimension cannot make a dynamic argument legal
// (LRM 20.7), even though no value is needed to answer that dimension.
func (b *binder) varyingSize(n *BCall) string {
	if !sizeQueries[n.Name] || n.Args[0] == nil {
		return ""
	}
	t := b.argType(n)
	if n.Name == "$bits" {
		if variesInSize(t, 0, &typeMemo[Type, bool]{}) {
			return "20.6.2"
		}
	} else if dynamicArrayQueryType(t) || referencesDynamicElement(n.Args[0]) {
		return "20.7"
	}
	return ""
}

// varyingCaseSystem recognizes system functions outside the constant sets
// of LRM 11.2.1. In particular a file operation depends on external state.
func varyingCaseSystem(name string) bool {
	return len(name) > 1 && name[0] == '$' && !constantFunctions[name] &&
		!typeQueries[name] && name != "$timeunit" && name != "$timeprecision"
}

// varyingCaseFunction follows simple return expressions without invoking
// a skipped function (LRM 12.5, 13.4.3). Follow each wrapper at most once,
// including when the call graph is recursive. Leave methods whose bindings
// depend on a class specialization to the interpreter.
func varyingCaseFunction(fn *Symbol) bool {
	if fn == nil || fn.Kind != SymFunction {
		return false
	}
	seen := make(map[*Symbol]bool)
	work := []*Symbol{fn}
	for len(work) != 0 {
		f := work[len(work)-1]
		work = work[:len(work)-1]
		if seen[f] || f.Child == nil || isMethod(f) {
			continue
		}
		seen[f] = true
		decl, ok := f.Decl.(*ast.Function)
		if !ok || len(decl.Stmts) != 1 {
			continue
		}
		ret, ok := decl.Stmts[0].(*ast.Return)
		if !ok || ret.Value == nil {
			continue
		}
		varying := false
		ast.Inspect(ret.Value, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.Ident:
				s := f.Child.valueAt(x.Name, x.Pos(), x)
				varying = varying || varyingCaseSystem(x.Name) || s != nil && neverConstant(s) && !inScope(s.Scope, f.Child)
			case *ast.Call:
				if x.With != nil {
					return false // its iterator has a scope of its own
				}
				if callee := calledByName(f.Child, x); callee != nil {
					work = append(work, callee)
				}
			case *ast.ScopedName:
				s := scopedSymbol(f.Child, x)
				if s != nil && s.Scope != nil && s.Scope.Kind == ScopePackage {
					varying = varying || neverConstant(s)
				}
				return false
			case *ast.TypeRef, *ast.TypeExpr, *ast.PatternItem:
				return false
			}
			return !varying
		})
		if varying {
			return true
		}
	}
	return false
}

// varyingItem checks references without evaluating an item that might never
// be reached (LRM 12.5). Every generate item must be constant (LRM A.4.2,
// 11.2.1). In a constant function, variables must be local (LRM 13.4.3).
func (b *binder) varyingItem(item BoundExpr, local *Scope) (bad ast.Expr, clause string) {
	clause = "11.2.1"
	var visit func(BoundExpr) bool
	visit = func(e BoundExpr) bool {
		if bad != nil {
			return false
		}
		switch n := e.(type) {
		case *BName:
			s := n.Sym
			if s == nil || n.mayInherit || !neverConstant(s) || inScope(s.Scope, local) {
				return false
			}
			if _, iter := s.Decl.(*ast.Call); iter && s.Kind == SymLoopVar {
				return false // an array method's iterator or its index
			}
			bad = n.src
		case *BCall:
			if varyingCaseSystem(n.Name) || varyingCaseFunction(n.Sym) {
				bad = n.src
				return false
			}
			if local == nil {
				// A type query can use a variable without reading its value.
				if typeQueries[n.Name] && len(n.Args) > 0 {
					if rule := b.varyingSize(n); rule != "" {
						bad, clause = n.src, rule
						return false
					}
					for _, arg := range n.Args[1:] {
						WalkBound(arg, visit)
					}
					return false
				}
				if n.Recv != nil && n.Sym == nil {
					if _, ok := Resolve(n.Recv.Type()).(*Enum); ok && (n.Method == "num" || n.Method == "first" || n.Method == "last") {
						return false
					}
				}
			}
			WalkBound(n.With, visit)
		}
		return bad == nil
	}
	WalkBound(item, visit)
	return bad, clause
}

// selectTypeCase compares self-determined types without evaluating the
// expressions inside type() (LRM 6.23, 6.22.1). Only a known miss permits
// trying the next label or taking the default (LRM 12.5, 27.5).
func (b *binder) selectTypeCase(c *boundCase) (int, bool) {
	b.reach(&c.subj)
	if len(c.subj.ds) != 0 || c.subj.limit {
		return -1, false
	}
	operand := func(e *caseExpr) (Type, bool) {
		t, ok := b.comparisonType(e.be)
		if !ok {
			b.notConst("6.23", e.src, "the type compared here is not known at compile time")
		}
		return t, ok
	}
	x, ok := operand(&c.subj)
	if !ok {
		return -1, false
	}
	for i := range c.items {
		e := &c.items[i]
		y, ok := operand(e)
		if !ok {
			return -1, false
		}
		if Matches(x, y) {
			return e.item, true
		}
	}
	return -1, true
}

// EvalCase finds the item that a case generate selects (LRM 27.5): the index in
// items, the case item expressions in the order written, of the first that
// matches subject, or -1 if none does. All contribute to the comparison type
// (LRM 12.5), but only those up to the match are evaluated. Later items
// must still be constant expressions (LRM A.4.2, 11.2.1).
func (m *Model) EvalCase(s *Scope, subject ast.Expr, items []ast.Expr, env *Env) (match int, ok bool, ds []diag.Diagnostic) {
	b := m.newBinder(s)
	b.env, b.tc = env, env.types()
	match, ok = b.evalCase(subject, items, true)
	return match, ok, b.diags()
}

// QueryCase is Model.EvalCase for the instance and a caller that only asks (see
// Query).
func (in *Instance) QueryCase(s *Scope, subject ast.Expr, items []ast.Expr) (match int, ok bool) {
	b := in.binder(s)
	b.quiet = true
	return b.evalCase(subject, items, false)
}

func (b *binder) evalCase(subject ast.Expr, items []ast.Expr, generate bool) (match int, ok bool) {
	exprs := make([]caseExpr, len(items))
	for i, x := range items {
		exprs[i] = caseExpr{src: x, item: i}
	}
	end := b.evaluation()
	c := b.bindCase(subject, exprs, "case", false, nil)
	end()
	if c.byType {
		return b.selectTypeCase(c)
	}
	// Preserve diagnostics from evaluation. Check the remaining items even
	// if a bad subject or an earlier item stopped the search.
	next := 0
	if generate {
		defer func() {
			for i := next; i < len(c.items); i++ {
				if bad, clause := b.varyingItem(c.items[i].be, nil); bad != nil {
					b.notConst(clause, bad, "a generate case item must be constant")
					match, ok = -1, false
				}
			}
		}()
	}
	// Each is an evaluation of its own, with its own budget.
	value := func(e *caseExpr) (Const, bool) {
		defer b.evaluation()()
		b.reach(e)
		if !e.typed() {
			return Const{}, false
		}
		v, _ := b.evalConst(e.src, e.be)
		b.caseValue(c, &v)
		return v, b.set.Len() == 0 && !v.Invalid()
	}
	x, ok := value(&c.subj)
	if !ok {
		return -1, false
	}
	for i := range c.items {
		next = i + 1
		y, ok := value(&c.items[i])
		if !ok || !c.comparable(&c.items[i]) {
			return -1, false
		}
		equal, known := caseMatch("case", &x, &y)
		if !known {
			return -1, false
		}
		if equal {
			return i, true
		}
	}
	return -1, true
}

// boundCase binds the case statement s, in scope sc, once.
func (it *interp) boundCase(sc *Scope, s *ast.Case) *boundCase {
	tc := it.b.cache() // per instance: see typeCache.boundExprs
	if c, ok := cached(it.b, tc, boundCases, s); ok {
		return c
	}
	defer it.b.claim(tc)()
	if c, ok := cached(it.b, tc, boundCases, s); ok {
		return c
	}
	var c *boundCase
	var local *Scope
	if it.fn != nil {
		local, _ = it.b.m.ScopeOf(it.fn)
	}
	it.b.withScope(sc, func() { c = it.b.bindCase(s.Subject, caseExprs(s), s.Kind, s.Inside, local) })
	if local != nil && s.Kind == "case" && !s.Inside && !c.byType {
		for i := range c.items {
			if bad, _ := it.b.varyingItem(c.items[i].be, local); bad != nil {
				c.varying = append(c.varying, varyingLabel{i, bad})
			}
		}
	}
	keep(it.b, tc, boundCases, s, c)
	return c
}

// caseExprs is the expressions of the items of s, in the order they are compared
// in: the default item is none of them, wherever it is written (LRM 12.5).
func caseExprs(s *ast.Case) []caseExpr {
	var items []caseExpr
	for i := range s.Items {
		if s.Items[i].Default {
			continue
		}
		for _, e := range s.Items[i].Exprs {
			items = append(items, caseExpr{src: e, item: i})
		}
	}
	return items
}

// defaultItem is the index of the default item of s, or -1.
func defaultItem(s *ast.Case) int {
	return slices.IndexFunc(s.Items, func(it ast.CaseItem) bool { return it.Default })
}

// QueryCaseValues gives the width of the selector before extension, whether
// comparisons are signed, and the constant item values in comparison order.
// The selector need not be constant: its operators take their context from
// all items, but a narrow variable can still name only its own values (LRM
// 12.5, 11.8.2). The width is zero if the operands are not all integral, an
// item is not constant, or the values together exceed svint.MaxWidth bits.
func (in *Instance) QueryCaseValues(sc *Scope, s *ast.Case) (width int, signed bool, values []svint.Value) {
	if s == nil || s.Subject == nil || s.Inside || s.Matches {
		return 0, false, nil
	}
	b := in.binder(sc)
	b.quiet = true
	defer b.evaluation()()
	c := b.bindCase(s.Subject, caseExprs(s), s.Kind, false, nil)
	if !c.all || c.width <= 0 || c.width > svint.MaxWidth/max(1, len(c.items)) || len(c.subj.ds) != 0 {
		return 0, false, nil
	}
	values = make([]svint.Value, len(c.items))
	for i := range c.items {
		e := &c.items[i]
		b.reach(e)
		v, ok := b.eval(e.be)
		if !ok || v.Kind != ConstInt || b.set.Len() != 0 {
			return 0, false, nil
		}
		b.caseValue(c, &v)
		values[i] = v.Int
	}
	return c.selectorWidth(), IsSigned(c.typ), values
}

// selectorWidth counts the bits to cover before sign or zero extension
// (LRM 12.5, 11.8.2). A literal identity can widen a variable but cannot
// give it a carry. In (a + b) + 0 the inner sum still takes the full width.
func (c *boundCase) selectorWidth() int {
	e, own := c.subj.be, c.subj.own
	for {
		n, ok := e.(*BBinary)
		if ok && caseIdentity(n.Op, n.Y, IsSigned(c.typ)) {
			e, own = n.X, widthOf(n.XSelf)
		} else if ok && (n.Op == "+" || n.Op == "*") && caseIdentity(n.Op, n.X, IsSigned(c.typ)) {
			e, own = n.Y, widthOf(n.YSelf)
		} else {
			break
		}
	}
	if takesWidth(e) {
		return c.width
	}
	return own
}

// caseIdentity reports whether the literal on the right leaves the value
// on the left unchanged. An unbased '1 fills the width, and a signed
// one-bit 1 means -1 in a signed comparison (LRM 5.7.1, 11.8.2).
func caseIdentity(op string, e BoundExpr, signed bool) bool {
	l, ok := e.(*BLiteral)
	if !ok {
		return false
	}
	v, known := l.Value.Uint64()
	if !known {
		return false
	}
	switch op {
	case "+", "-", "<<", ">>", "<<<", ">>>":
		return v == 0
	case "*", "/":
		return v == 1 && l.Kind != ast.LitUnbasedUnsized && !(signed && l.Value.Width() == 1)
	}
	return false
}

// QueryCaseItem finds the item of the case statement s, written in scope sc, that
// the instance runs, for a caller that only asks (see Query): its index, that of
// the default if no other matches, or -1 if none is run (LRM 12.5). known is set
// if the values of the parameters decide that, and runs if it takes a value that
// there is only once the design runs. Neither is, if it is not known why there is
// no answer.
func (in *Instance) QueryCaseItem(sc *Scope, s *ast.Case) (item int, known, runs bool) {
	if s.Matches {
		return -1, false, true // as for an if with a pattern
	}
	for i := range s.Items {
		for _, e := range s.Items[i].Exprs {
			if vr, ok := e.(*ast.ValueRange); ok && vr.Tolerance != "" {
				return -1, false, false // not evaluated yet
			}
		}
	}
	b := in.binder(sc)
	b.quiet = true
	exprs := caseExprs(s)
	if s.Kind == "case" && !s.Inside {
		srcs := make([]ast.Expr, len(exprs))
		for i := range exprs {
			srcs[i] = exprs[i].src
		}
		var i int
		if i, known = b.evalCase(s.Subject, srcs, false); !known && caseTypeRef(s.Subject) {
			// A missing type parameter cannot be supplied by running
			// the design. Type comparisons are constant (LRM 6.23).
			return -1, false, false
		} else if i >= 0 {
			item = exprs[i].item
		} else {
			item = -1
		}
	} else {
		defer b.evaluation()()
		it := &interp{b: b, vars: map[*Symbol]Const{}, env: b.environment()}
		item, known = it.selectItem(sc, s, b.bindCase(s.Subject, exprs, s.Kind, s.Inside, nil))
	}
	if !known {
		return -1, false, NeedsRun(b.diags())
	}
	if item < 0 {
		item = defaultItem(s)
	}
	return item, true, false
}

// NeedsRun reports whether ds, what evaluating an expression found, is that it
// takes a value that there is only once the design runs, and nothing else.
func NeedsRun(ds []diag.Diagnostic) bool {
	return len(ds) > 0 && !slices.ContainsFunc(ds, func(d diag.Diagnostic) bool { return d.Code != diag.CodeNotConstant })
}

// execCase runs a case statement: the subject is evaluated once, then each item
// until one matches (LRM 12.5).
func (it *interp) execCase(sc *Scope, s *ast.Case) (flow, bool) {
	if s.Matches {
		return it.execCaseMatches(sc, s)
	}
	i, ok := it.selectItem(sc, s, it.boundCase(sc, s))
	if !ok {
		return flowNext, false
	}
	if i < 0 {
		i = defaultItem(s)
	}
	if i < 0 {
		return flowNext, true
	}
	return it.exec(sc, s.Items[i].Body)
}

// selectItem is the index of the item of s, bound as c, that matches, or -1.
func (it *interp) selectItem(sc *Scope, s *ast.Case, c *boundCase) (item int, ok bool) {
	if c.byType {
		return it.b.selectTypeCase(c)
	}
	failed := -1
	if len(c.varying) != 0 {
		// Preserve errors in the subject and reached items. A label that
		// failed evaluation already has its own diagnostic.
		defer func() {
			for _, v := range c.varying {
				if v.index != failed {
					item, ok = -1, it.fail("13.4.3", v.at, "a case item in a constant function cannot depend on simulation state")
				}
			}
		}()
	}
	b := it.b
	defer it.effects(sc)()
	b.reach(&c.subj)
	if !c.subj.typed() {
		return -1, false
	}
	notIntegral := func(at ast.Node, what string) (int, bool) {
		return -1, it.fail("12.5", at, "%s is not an integral value", what)
	}
	if s.Inside {
		x, ok := b.evalLeft(c.subj.be, c.left, c.several)
		if !ok {
			return -1, false
		}
		if x.spine == nil && x.val.Kind != ConstInt {
			return notIntegral(s, "the case subject")
		}
		for i := range c.items {
			e := &c.items[i]
			b.reach(e)
			vr, isRange := e.src.(*ast.ValueRange)
			if isRange && vr.Tolerance != "" {
				return -1, it.fail("12.5", e.src, "tolerance ranges are not evaluated yet")
			}
			if !e.typed() {
				return -1, false
			}
			v, ok := b.evalMembership(e.src, &x, e.be, c.types[i])
			switch {
			case !ok || !v.Valid() && isRange:
				return -1, false
			case !v.Valid():
				return notIntegral(e.src, "a case item")
			case v.Bit(0) == svint.Bit1:
				return e.item, true
			}
		}
		return -1, true
	}
	x, ok := b.evalWide(c.subj.be)
	if !ok {
		return -1, false
	}
	numeric := func(v Const) bool {
		return v.Kind == ConstInt || v.Kind == ConstReal && IsReal(c.typ)
	}
	if !numeric(x) {
		return notIntegral(s, "the case subject")
	}
	b.caseValue(c, &x)
	for i := range c.items {
		e := &c.items[i]
		b.reach(e)
		if !e.typed() {
			return -1, false
		}
		y, ok := b.evalWide(e.be)
		if !ok {
			if b.set.Len() != 0 {
				failed = i
			}
			return -1, false
		}
		if !numeric(y) {
			return notIntegral(e.src, "a case item")
		}
		if !c.comparable(e) {
			return c.unknown(it)
		}
		b.caseValue(c, &y)
		match, known := caseMatch(s.Kind, &x, &y)
		if !known {
			_, ok := b.noIntegral(e.src)
			return -1, ok
		}
		if match {
			return e.item, true
		}
	}
	return -1, true
}

// unknown ends a search that rests on the type of an item that is not
// integral, which is reported, or is not known.
func (c *boundCase) unknown(it *interp) (int, bool) {
	for i := range c.items {
		e := &c.items[i]
		if e.typed() && !IsIntegral(e.be.Type()) && !IsReal(e.be.Type()) && !isTypeParam(Resolve(e.be.Type())) && !unknownType(e.be.Type()) {
			return -1, it.fail("12.5", e.src, "a case item is not an integral value")
		}
	}
	it.b.noValue()
	return -1, false
}
