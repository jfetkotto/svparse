package sema

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
	"github.com/jfetkotto/svparse/v2/svint"
)

// checkEnums reports the enumeration declarations in file f that break the
// rules of LRM 6.19: a sized member value must be as wide as the base type, a
// 2-state base takes no x or z value, and the member after an x or z value
// needs a value of its own.
func (c *checker) checkEnums(fileScope *Scope, f *ast.File) {
	stack := []*Scope{fileScope}
	ast.Inspect(f, func(n ast.Node) bool {
		if n == nil {
			stack = stack[:len(stack)-1]
			return true
		}
		s := stack[len(stack)-1]
		if sc, ok := c.m.ScopeOf(n); ok {
			s = sc
		}
		stack = append(stack, s)
		if e, ok := n.(*ast.Enum); ok && s != nil {
			c.checkEnum(s, e)
		}
		if st, ok := n.(*ast.Struct); ok && st.Packed {
			for i := range st.Members {
				if m := &st.Members[i]; m.InitialExpr != nil {
					c.errorf(diag.CodeInvalidType, "7.2.2", m.Pos(), "member %q of a packed structure cannot have a default value", m.Name)
				}
			}
		}
		return true
	})
}

var sizedLiteral = regexp.MustCompile(`^(\d[\d_]*)\s*'`)

func (c *checker) checkEnum(s *Scope, e *ast.Enum) {
	open := c.m.openEnum(s, e)
	c.checkEnumWith(c.m.newBinder(s), e, open.base, open.values)
}

// declParam is the parameter a symbol declares, if it declares one.
func (s *Symbol) declParam() (*ast.Parameter, bool) {
	if s == nil {
		return nil, false
	}
	p, ok := s.Decl.(*ast.Parameter)
	return p, ok
}

// enumBaseProblem says what is wrong with base as the base type of e, or "" if
// nothing is. A type_identifier is legal as an enum_base_type if it denotes an
// integer_atom_type, with which an additional packed dimension is not
// permitted, or an integer_vector_type (LRM 6.19 footnote 19). A type parameter
// that is still one is judged by what it is given.
func enumBaseProblem(base Type) string {
	if IsInvalid(Resolve(base)) || isTypeParam(Resolve(base)) {
		return ""
	}
	// "T [3:0]" is judged by what T is given (LRM 6.19 footnote 19).
	for pa, ok := Resolve(base).(*PackedArray); ok; pa, ok = Resolve(pa.Elem).(*PackedArray) {
		if isTypeParam(Resolve(pa.Elem)) {
			return ""
		}
	}
	if _, ok := Resolve(base).(*Integral); !ok {
		return "the base type of an enum must be an integer atom or vector type, not " + base.String()
	}
	return ""
}

// checkEnumWith is checkEnum with the binder that gives type parameters their
// types: the model's, where the enum is written, or an instance's (see
// Instance.CheckDeclaration). The values of the members in open are not known.
func (c *checker) checkEnumWith(b *binder, e *ast.Enum, deferValues bool, open map[int]bool) {
	base := typeInt
	if e.BaseType.Name != "" || len(e.BaseType.PackedDims) > 0 {
		base = enumBase(b.resolveType(&e.BaseType))
		if msg := enumBaseProblem(base); msg != "" {
			c.errorf(diag.CodeInvalidEnumValue, "6.19", e.BaseType.Pos(), "%s", msg)
			return
		}
	}
	if deferValues {
		return
	}
	width, ok := Bits(base)
	if !ok {
		return
	}
	values := newEnumValues(width, IsSigned(base))
	twoState := !IsFourState(base)
	afterUnknown := false
	next := values.of(svint.New(width, IsSigned(base))) // the value an unvalued member takes, when known
	nextKnown := true
	// take gives the names of mem the values from next on, reported at at. A
	// member after one whose value cannot be is not judged.
	take := func(mem *ast.EnumMember, at ast.Position) {
		for i, name := range mem.Names() {
			switch {
			case i == 0 && mem.ValueExpr != nil:
			case !nextKnown:
				return
			case next.unknown:
				c.errorf(diag.CodeInvalidEnumValue, "6.19", at, "enum member %q follows a member with an x or z value and needs a value of its own", name)
				return
			case next.past:
				c.errorf(diag.CodeInvalidEnumValue, "6.19", at, "%s", values.pastProblem(name))
				nextKnown = false
				return
			}
			if other, dup := values.add(next, name); dup {
				c.errorf(diag.CodeInvalidEnumValue, "6.19", at, "enum member %q has the same value %s as %q", name, values.text(next), other)
			}
			if !next.unknown {
				next = values.after(next)
			}
		}
	}
	for i := range e.Members {
		mem := &e.Members[i]
		if mem.ValueExpr == nil {
			if afterUnknown {
				c.errorf(diag.CodeInvalidEnumValue, "6.19", mem.Pos(), "enum member %q follows a member with an x or z value and needs a value of its own", mem.Name)
				continue
			}
			take(mem, mem.Pos())
			continue
		}
		afterUnknown = false
		if lit, ok := unparen(mem.ValueExpr).(*ast.Literal); ok && lit.Kind == ast.LitInt {
			if m := sizedLiteral.FindStringSubmatch(lit.Text); m != nil {
				if size, _ := strconv.Atoi(strings.ReplaceAll(m[1], "_", "")); size != width {
					c.errorf(diag.CodeInvalidEnumValue, "6.19", lit.Pos(), "the value of enum member %q is %d bits wide, the base type is %d", mem.Name, size, width)
				}
			}
		}
		nextKnown = false
		if open[i] {
			continue
		}
		v, ok := b.enumValue(base, mem.ValueExpr)
		if !ok {
			continue
		}
		if twoState && !v.Int.IsKnown() {
			afterUnknown = true
			c.errorf(diag.CodeInvalidEnumValue, "6.19", mem.ValueExpr.Pos(), "enum member %q has an x or z value but the base type is 2-state", mem.Name)
			continue
		}
		// The value is cast to the base type; only a cast that drops bits that
		// matter is an error (LRM 6.19), so -1 fits an unsigned 32-bit base but
		// not a 4-bit one.
		n, fits := enumCast(v.Int, width, IsSigned(base))
		if !fits {
			c.errorf(diag.CodeInvalidEnumValue, "6.19", mem.ValueExpr.Pos(), "the value of enum member %q does not fit the base type, which holds %s", mem.Name, values.limits())
			continue
		}
		next, nextKnown = values.of(n), true
		take(mem, mem.ValueExpr.Pos())
		if !n.IsKnown() {
			afterUnknown = true
		}
	}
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

// checkEnumAssign reports a procedural assignment that puts a plain integer
// into an enum variable, or applies an arithmetic assignment operator to one:
// only a value of the same enum type, or a cast, converts (LRM 6.19.3,
// 6.19.4).
func (c *checker) checkEnumAssign(s *Scope, a *ast.Assign) {
	if s == nil || a.LHS == nil || a.RHS == nil {
		return
	}
	lhs, _ := c.m.Bind(s, a.LHS)
	if lhs == nil {
		return
	}
	if a.Op == "=" {
		c.checkNew(s, lhs.Type(), a.RHS)
		c.virtualInterfaceAssign(s, lhs.Type(), a.RHS)
	}
	if a.Op == "=" || a.Op == "<=" {
		c.checkPatternAssign(s, a.LHS, a.RHS)
	}
	en, ok := Resolve(lhs.Type()).(*Enum)
	if !ok {
		return
	}
	switch a.Op {
	case "=", "<=":
		_, ds := c.m.BindAssign(s, en, a.RHS)
		for _, d := range ds {
			if d.Code == diag.CodeCastRequired || d.Code == diag.CodeIncompatibleTypes {
				c.set.Add(d)
			}
		}
	default:
		c.errorf(diag.CodeCastRequired, "6.19.4", a.Pos(), "%q on an enum variable needs a cast: write v = type'(v op x)", a.Op)
	}
}

// enumValue is the value x gives a member of an enum with the given base type,
// if it is known: before the cast to the base type, which may not drop any bits
// that matter (LRM 6.19). A cast gives what a variable of the type holds after
// being assigned the expression (LRM 6.24.1), so x is evaluated in at least as
// many bits as the base type has: "enum longint {A = 1 << 40}" is not zero. Of a
// value wider than any here it is the bits there is room for.
func (b *binder) enumValue(base Type, x ast.Expr) (Const, bool) {
	be := b.bindSelf(x)
	if be == nil || IsInvalid(be.Type()) {
		return Const{}, false
	}
	w, ok := Bits(base)
	if own, integral := Bits(be.Type()); ok && integral && IsIntegral(be.Type()) && own < w {
		be = b.bindAssign(base, x)
	}
	c, ok := b.evalText(be)
	if ok && c.wide != 0 {
		c = b.conv(c, intT(maxWidth, false, true))
	}
	return c, ok && c.Kind == ConstInt
}

// enumCast converts v to a base type of the given width and signedness, as
// the value of an enum member is (LRM 6.19), and reports whether the cast
// kept every bit that mattered: for an unsigned base the dropped bits must be
// zero, for a signed one they must equal the sign bit of the result. An x or z
// is not nonzero, so 'bx, which is an x in each of 32 bits or more (LRM 5.7.1),
// fits an unsigned base of any width.
func enumCast(v svint.Value, width int, signed bool) (svint.Value, bool) {
	if v.Width() > width {
		top := v.Bit(width - 1)
		for i := width; i < v.Width(); i++ {
			switch {
			case signed && v.Bit(i) != top, !signed && v.Bit(i) == svint.Bit1:
				return svint.Value{}, false
			}
		}
	}
	return withSign(v.Resize(width), signed), true
}

// literalEnum reports whether e has no base type with a name or a dimension
// and gives its members literals only.
func literalEnum(e *ast.Enum) bool {
	if len(e.BaseType.PackedDims) > 0 || namesUserType(&e.BaseType) {
		return false
	}
	for i := range e.Members {
		if x := e.Members[i].ValueExpr; x != nil {
			if _, ok := unparen(x).(*ast.Literal); !ok {
				return false
			}
		}
	}
	return true
}

// ParameterizedClasses is the scopes of the classes with parameters, in no
// order.
func (m *Model) ParameterizedClasses() []*Scope {
	var out []*Scope
	for cs := range m.bases {
		if cl, ok := cs.nodeClass(); ok && len(cl.Params) > 0 {
			out = append(out, cs)
		}
	}
	return out
}
