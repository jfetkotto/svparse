package lint

import (
	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
	"github.com/jfetkotto/svparse/v2/elab"
	"github.com/jfetkotto/svparse/v2/internal/ident"
	"github.com/jfetkotto/svparse/v2/sema"
)

func init() {
	Register(Rule{
		Name:     "packed-array-conv",
		Clause:   "7.4.1, 10.7",
		Doc:      "an assignment or port connection between packed arrays of different shape, which reinterprets the bits even where the widths agree",
		Severity: diag.Hint,
		Check:    func(c *Context) { checkConversions(c, convPacked) },
	})
	Register(Rule{
		Name:     "implicit-conv",
		Clause:   "6.22.3, 10.7",
		Doc:      "an assignment or port connection between unrelated enums, packed structs or packed unions, which reinterprets the bits as another type",
		Severity: diag.Info,
		Check:    func(c *Context) { checkConversions(c, convUnrelated) },
	})
}

type convKind uint8

const (
	convNone convKind = iota
	convPacked
	convUnrelated
)

// convFact is one implicit conversion worth reporting.
type convFact struct {
	at       ast.Position
	kind     convKind
	from, to sema.Type
}

// conversions returns the implicit conversions of the design worth
// reporting, worked out on first use for both rules.
func (c *Context) conversions() []convFact {
	if c.sh.conversions == nil {
		c.sh.conversions = computeConversions(c)
	}
	return *c.sh.conversions
}

// checkConversions reports the implicit conversions of kind made by an
// assignment, a variable's or typed parameter's initial value or a port
// connection (LRM 10.7, 23.3.3), as slang's packed-array-conv and
// implicit-conv do. Any packed type converts to any other, but between two
// unrelated enums, structs or unions, or two packed arrays of different shape
// ("logic [3:0][1:0]" and "logic [1:0][3:0]"), the bits end up meaning
// something else. Function arguments, return values, the members of an
// assignment pattern and the operands of operators are not checked.
func checkConversions(c *Context, kind convKind) {
	for _, f := range c.conversions() {
		if f.kind != kind {
			continue
		}
		if kind == convPacked {
			c.Report(f.at, "implicit conversion from %s to %s, whose packed dimensions differ", f.from, f.to)
		} else {
			c.Report(f.at, "implicit conversion from %s to the unrelated type %s", f.from, f.to)
		}
	}
}

func computeConversions(c *Context) *[]convFact {
	var facts []convFact
	eachNode(c, func(w *operandWalker, n ast.Node) {
		switch n := n.(type) {
		case *ast.Assign:
			if n.Op == "=" || n.Op == "<=" {
				w.conversion(n.LHS, n.RHS, &facts)
			}
		case *ast.ContinuousAssign:
			for i := range n.Assigns {
				w.conversion(n.Assigns[i].LHS, n.Assigns[i].RHS, &facts)
			}
		case *ast.Variable:
			if n.InitialExpr != nil {
				id := &ast.Ident{Name: n.Name}
				id.SetPos(n.Pos())
				w.conversion(id, n.InitialExpr, &facts)
			}
		case *ast.Parameter:
			// An untyped parameter takes the type of its value (LRM 6.20.2).
			if _, isType := n.DefaultExpr.(*ast.TypeExpr); n.DefaultExpr != nil && !isType && (n.Type.Name != "" || len(n.Type.PackedDims) > 0) {
				id := &ast.Ident{Name: n.Name}
				id.SetPos(n.Pos())
				w.conversion(id, n.DefaultExpr, &facts)
			}
		}
	})
	if c.Design == nil {
		return &facts
	}
	seen := map[ast.Position]bool{}
	c.Design.Walk(func(n *elab.Node) bool {
		if c.Cancelled() {
			return false
		}
		if n.Def == nil || n.Parent == nil || n.Parent.Scope == nil || !c.siteWanted(n) {
			return true
		}
		for _, b := range n.Ports {
			if b.Expr == nil || seen[b.Expr.Pos()] || sema.IsInvalid(b.PortType) || sema.IsInvalid(b.ExprType) {
				continue
			}
			target, source := b.PortType, b.ExprType
			if b.Direction == ast.DirOutput {
				target, source = source, target
			}
			// What the connection is, only where the answer depends on it.
			expr := func() sema.BoundExpr {
				if b.Direction == ast.DirOutput {
					return nil
				}
				be, _ := c.instanceFor(n.Parent).Query(n.Parent.Scope, b.Expr)
				return be
			}
			kind := convNone
			// A conditional is looked at branch by branch; anything else needs
			// binding only to see whether an exemption applies.
			if _, cond := unparen(b.Expr).(*ast.Conditional); cond && b.Direction != ast.DirOutput {
				if e := expr(); e != nil {
					kind = convOf(target, e)
				}
			} else {
				kind = classifyConv(target, source, expr)
			}
			if kind != convNone {
				seen[b.Expr.Pos()] = true
				facts = append(facts, convFact{b.Expr.Pos(), kind, source, target})
			}
		}
		return true
	})
	return &facts
}

func (w *operandWalker) conversion(lhs, rhs ast.Expr, facts *[]convFact) {
	if lhs == nil || rhs == nil || !w.first(rhs) {
		return
	}
	l, ds := w.query(lhs)
	if len(ds) != 0 {
		return
	}
	r, ds := w.query(rhs)
	if len(ds) != 0 {
		return
	}
	if kind := convOf(l.Type(), r); kind != convNone {
		w.seen[rhs.Pos()] = true
		*facts = append(*facts, convFact{rhs.Pos(), kind, r.Type(), l.Type()})
	}
}

// convOf is the conversion giving e to a target of type t makes. A conditional
// whose branches have one type has that type, as slang gives it, though the
// binder types the whole as a plain vector (LRM 11.4.11): "c ? a : b" of two
// arrays of t's shape is fine. Branches of different types, '0 against an
// array included, make a plain vector.
func convOf(t sema.Type, e sema.BoundExpr) convKind {
	if c, ok := e.(*sema.BCond); ok && c.Then != nil && c.Else != nil && sema.Matches(c.Then.Type(), c.Else.Type()) {
		if k := convOf(t, c.Then); k != convNone {
			return k
		}
		return convOf(t, c.Else)
	}
	return classifyConv(t, e.Type(), func() sema.BoundExpr { return e })
}

// classifyConv says what slang's checkImplicitConversions would warn of in
// converting a value of type source to target. expr gives the value, bound in
// its own context, or nil where it is not known.
func classifyConv(target, source sema.Type, expr func() sema.BoundExpr) convKind {
	lt, rt := unwrapPacked(target), unwrapPacked(source)
	if sema.IsInvalid(lt) || sema.IsInvalid(rt) || !sema.IsIntegral(lt) || !sema.IsIntegral(rt) {
		return convNone
	}
	if namedPacked(lt) && namedPacked(rt) {
		if _, enum := lt.(*sema.Enum); enum {
			return convNone // assigning to an enum needs a cast: an error, not this
		}
		if sema.Matches(lt, rt) || identicalAggregate(lt, rt) || unionMember(lt, rt) {
			return convNone
		}
		return convUnrelated
	}
	if !multiDim(lt) && !multiDim(rt) || sameDims(lt, rt) {
		return convNone
	}
	if e := expr(); e != nil && (zeroOrUnsized(e) || fittingConcat(e, lt, rt)) {
		return convNone
	}
	return convPacked
}

// unwrapPacked is t resolved, and a packed array of one element its element.
func unwrapPacked(t sema.Type) sema.Type {
	t = sema.Resolve(t)
	if a, ok := t.(*sema.PackedArray); ok && a.Range.Size() == 1 {
		return sema.Resolve(a.Elem)
	}
	return t
}

// namedPacked reports an enum or a packed struct or union.
func namedPacked(t sema.Type) bool {
	switch t := t.(type) {
	case *sema.Enum:
		return true
	case *sema.Struct:
		return t.Packed
	case *sema.Union:
		return t.Packed
	}
	return false
}

// multiDim reports a packed array whose elements are more than one bit: a
// vector "logic [7:0]" is not one, "logic [1:0][3:0]" is.
func multiDim(t sema.Type) bool {
	a, ok := t.(*sema.PackedArray)
	if !ok {
		return false
	}
	w, ok := sema.Bits(a.Elem)
	return ok && w > 1
}

// dims is t's shape as slang sees it: a vector is an array of single bits,
// and any other type that is not a packed array is one dimension of its width.
func dims(t sema.Type) []int {
	switch t := sema.Resolve(t).(type) {
	case *sema.PackedArray:
		return append([]int{t.Range.Size()}, dims(t.Elem)...)
	case *sema.Integral:
		if t.HasRange {
			return []int{t.Range.Size(), 1}
		}
	}
	w, _ := sema.Bits(t)
	return []int{w}
}

func sameDims(a, b sema.Type) bool {
	da, db := dims(a), dims(b)
	if len(da) != len(db) {
		return false
	}
	for i := range da {
		if da[i] != db[i] {
			return false
		}
	}
	return true
}

// identicalAggregate reports two structs, or two unions, declared apart but
// with the same members in the same order. Each pair of member types is
// compared once (done): a struct whose members are one type used twice,
// nested forty deep, has 2^40 paths but forty pairs.
func identicalAggregate(a, b sema.Type) bool {
	return identicalIn(a, b, map[[2]sema.Type]bool{})
}

func identicalIn(a, b sema.Type, done map[[2]sema.Type]bool) bool {
	var am, bm []sema.Member
	a, b = sema.Resolve(a), sema.Resolve(b)
	switch a := a.(type) {
	case *sema.Struct:
		b, ok := b.(*sema.Struct)
		if !ok || a.Packed != b.Packed {
			return false
		}
		am, bm = a.Members, b.Members
	case *sema.Union:
		b, ok := b.(*sema.Union)
		if !ok || a.Packed != b.Packed || a.Tagged != b.Tagged {
			return false
		}
		am, bm = a.Members, b.Members
	default:
		return false
	}
	k := [2]sema.Type{a, b}
	if r, ok := done[k]; ok {
		return r
	}
	r := len(am) == len(bm)
	for i := 0; r && i < len(am); i++ {
		r = ident.Same(am[i].Name, bm[i].Name) && (sema.Matches(am[i].Type, bm[i].Type) || identicalIn(am[i].Type, bm[i].Type, done))
	}
	done[k] = r
	return r
}

// unionMember reports a packed union u one of whose members, or their
// members, has type t. Each union is looked into once (seen).
func unionMember(u, t sema.Type) bool {
	return unionMemberIn(u, t, map[sema.Type]bool{})
}

func unionMemberIn(u, t sema.Type, seen map[sema.Type]bool) bool {
	un, ok := sema.Resolve(u).(*sema.Union)
	if !ok || !un.Packed || seen[un] {
		return false
	}
	seen[un] = true
	for _, m := range un.Members {
		if sema.Matches(m.Type, t) || unionMemberIn(m.Type, t, seen) {
			return true
		}
	}
	return false
}

// zeroOrUnsized reports 0, '0 or '1, which fill any shape.
func zeroOrUnsized(e sema.BoundExpr) bool {
	lit, ok := e.(*sema.BLiteral)
	if !ok {
		return false
	}
	if lit.Kind == ast.LitUnbasedUnsized {
		return true
	}
	return lit.Kind == ast.LitInt && lit.Value.IsKnown() && lit.Value.OnesCount() == 0
}

// fittingConcat reports a concatenation of elements of the target's shape
// filling it exactly: "{a, b, c}" to an array of three such elements.
func fittingConcat(e sema.BoundExpr, lt, rt sema.Type) bool {
	cat, ok := e.(*sema.BConcat)
	if !ok || !multiDim(lt) {
		return false
	}
	lw, ok1 := sema.Bits(lt)
	rw, ok2 := sema.Bits(rt)
	if !ok1 || !ok2 || lw != rw {
		return false
	}
	elem := lt.(*sema.PackedArray).Elem
	for _, x := range cat.Elems {
		if !sameDims(elem, x.Type()) {
			return false
		}
	}
	return true
}

func unparen(e ast.Expr) ast.Expr {
	for {
		p, ok := e.(*ast.Paren)
		if !ok {
			return e
		}
		e = p.X
	}
}
