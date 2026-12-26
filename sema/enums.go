package sema

import (
	"regexp"
	"slices"
	"strconv"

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

var sizedLiteral = regexp.MustCompile(`^(\d+)\s*'`)

func (c *checker) checkEnum(s *Scope, e *ast.Enum) {
	c.checkEnumWith(c.m.newBinder(s), e, enumBaseDependsOnParam(s, e), c.m.classValues(s, e))
}

// enumBaseDependsOnParam reports whether the base of e is built on a parameter
// an instance may override, such as "bit [N-1:0]" or a local type made of it:
// its width, and so which values fit, is then each instance's to decide (LRM
// 6.19, 6.20.2), not the declaration's with the defaults.
func enumBaseDependsOnParam(s *Scope, e *ast.Enum) bool {
	return typeDependsOnParam(s, &e.BaseType, 0)
}

func typeDependsOnParam(s *Scope, t *ast.Type, depth int) bool {
	if s == nil || depth > maxDepth {
		return false
	}
	for i := range t.PackedDims {
		for _, x := range []ast.Expr{t.PackedDims[i].LeftExpr, t.PackedDims[i].RightExpr} {
			if x != nil && exprDependsOnParam(s, x, depth+1) {
				return true
			}
		}
	}
	if t.PackageQualifier != "" || !namesUserType(t) {
		return false
	}
	sym := s.Lookup(t.Name).Symbol
	if sym == nil {
		return false
	}
	switch d := sym.Decl.(type) {
	case *ast.Typedef:
		if ta, ok := d.Underlying.(*ast.TypeAlias); ok {
			return typeDependsOnParam(sym.Scope, &ta.Type, depth+1)
		}
	case *ast.Parameter:
		if !ParamIsLocal(sym) {
			return true
		}
		if te, ok := d.DefaultExpr.(*ast.TypeExpr); ok {
			return typeDependsOnParam(sym.Scope, &te.Type, depth+1)
		}
		return d.DefaultExpr != nil && exprDependsOnParam(sym.Scope, d.DefaultExpr, depth+1)
	}
	return false
}

func exprDependsOnParam(s *Scope, x ast.Expr, depth int) bool {
	if depth > maxDepth {
		return false
	}
	found := false
	ast.Inspect(x, func(n ast.Node) bool {
		id, ok := n.(*ast.Ident)
		if !ok || found {
			return !found
		}
		sym := s.Lookup(id.Name).Symbol
		if p, ok := sym.declParam(); ok {
			if !ParamIsLocal(sym) {
				found = true
			} else if p.DefaultExpr != nil {
				found = exprDependsOnParam(sym.Scope, p.DefaultExpr, depth+1)
			}
		}
		return !found
	})
	return found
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

// classValues finds the members of the enum e, written in scope s, whose value
// rests on a parameter of a class around it, by their index: each
// specialization has its own (LRM 8.25), so what they are is for
// Instance.CheckDeclaration to judge, and not for the class as it is declared.
func (m *Model) classValues(s *Scope, e *ast.Enum) map[int]bool {
	if !inGenericClass(s) {
		return nil
	}
	var out map[int]bool
	for i := range e.Members {
		x := e.Members[i].ValueExpr
		if x == nil {
			continue
		}
		if _, ok := unparen(x).(*ast.Literal); ok {
			continue
		}
		w := dependWalk{m: m, from: s, seen: map[*Symbol]bool{}}
		w.walk(s, x)
		w.run()
		if slices.ContainsFunc(w.params, func(p *Symbol) bool { return p.Scope.Kind == ScopeClass }) {
			if out == nil {
				out = map[int]bool{}
			}
			out[i] = true
		}
	}
	return out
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
	twoState := !IsFourState(base)
	// lo and hi bound the values the base type holds, when they fit an int64.
	var lo, hi int64
	bounded := width >= 1 && width <= 62
	if bounded {
		if IsSigned(base) {
			lo, hi = -(int64(1) << (width - 1)), int64(1)<<(width-1)-1
		} else {
			lo, hi = 0, int64(1)<<width-1
		}
	}
	afterUnknown := false
	var next int64 // the value an unvalued member takes, when known
	nextKnown := true
	seen := map[int64]string{}
	record := func(mem *ast.EnumMember, name string, v int64, at ast.Position, checkRange bool) {
		if bounded && checkRange && (v < lo || v > hi) {
			c.errorf(diag.CodeInvalidEnumValue, "6.19", at, "the value %d of enum member %q does not fit the base type, which holds %d to %d", v, name, lo, hi)
		}
		if other, dup := seen[v]; dup {
			c.errorf(diag.CodeInvalidEnumValue, "6.19", at, "enum member %q has the same value %d as %q", name, v, other)
		}
		seen[v] = name
	}
	for i := range e.Members {
		mem := &e.Members[i]
		names := mem.Names()
		if mem.ValueExpr == nil {
			if afterUnknown {
				c.errorf(diag.CodeInvalidEnumValue, "6.19", mem.Pos(), "enum member %q follows a member with an x or z value and needs a value of its own", mem.Name)
				continue
			}
			for _, name := range names {
				if nextKnown {
					record(mem, name, next, mem.Pos(), true)
					next++
				}
			}
			continue
		}
		afterUnknown = false
		if lit, ok := unparen(mem.ValueExpr).(*ast.Literal); ok && lit.Kind == ast.LitInt {
			if m := sizedLiteral.FindStringSubmatch(lit.Text); m != nil {
				if size, _ := strconv.Atoi(m[1]); size != width {
					c.errorf(diag.CodeInvalidEnumValue, "6.19", lit.Pos(), "the value of enum member %q is %d bits wide, the base type is %d", mem.Name, size, width)
				}
			}
		}
		nextKnown = false
		if open[i] {
			continue
		}
		be := b.bindSelf(mem.ValueExpr)
		if be == nil || IsInvalid(be.Type()) {
			continue
		}
		v, ok := b.evalEnumValue(be)
		if !ok || v.Kind != ConstInt {
			continue
		}
		if !v.Int.IsKnown() {
			afterUnknown = true
			if twoState {
				c.errorf(diag.CodeInvalidEnumValue, "6.19", mem.ValueExpr.Pos(), "enum member %q has an x or z value but the base type is 2-state", mem.Name)
			}
			continue
		}
		var n int64
		if bounded {
			// The value is cast to the base type; only a cast that drops
			// bits that matter is an error (LRM 6.19), so -1 fits an
			// unsigned 32-bit base but not a 4-bit one.
			var fits bool
			if n, fits = enumCast(v.Int, width, IsSigned(base)); !fits {
				c.errorf(diag.CodeInvalidEnumValue, "6.19", mem.ValueExpr.Pos(), "the value of enum member %q does not fit the base type, which holds %d to %d", mem.Name, lo, hi)
				continue
			}
		} else if n, ok = v.Int64(); !ok {
			continue
		}
		next, nextKnown = n, true
		for _, name := range names {
			record(mem, name, next, mem.ValueExpr.Pos(), false)
			next++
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
		c.checkPattern(s, lhs.Type(), a.RHS)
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

// evalEnumValue is the value given to an enum member, which is cast to the base
// type (LRM 6.19): of one wider than any value here, the bits there is room for.
func (b *binder) evalEnumValue(be BoundExpr) (Const, bool) {
	c, ok := b.evalText(be)
	if ok && c.wide != 0 {
		c = b.conv(c, intT(maxWidth, false, true))
	}
	return c, ok
}

// enumCast converts v to a base type of the given width and signedness, as
// the value of an enum member is (LRM 6.19), and reports whether the cast
// kept every bit that mattered: for an unsigned base the dropped bits must be
// zero, for a signed one they must equal the sign bit of the result.
func enumCast(v svint.Value, width int, signed bool) (int64, bool) {
	if v.Width() > width {
		top := v.Bit(width - 1)
		for i := width; i < v.Width(); i++ {
			switch {
			case signed && v.Bit(i) != top, !signed && v.Bit(i) != svint.Bit0:
				return 0, false
			}
		}
	}
	r := v.Resize(width)
	if signed {
		n, _ := r.AsSigned().Int64()
		return n, true
	}
	u, _ := r.AsUnsigned().Uint64()
	return int64(u), true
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

// EnumDecl is an enum and the scope it is written in.
type EnumDecl struct {
	Scope *Scope
	Enum  *ast.Enum
}

// SpecializedEnums finds the enums whose base type or member values rest on
// the parameters of the class they are in, which each specialization of it
// gives values of its own (LRM 8.25, 6.19): by that class, the innermost
// around the enum that has parameters. CheckDeclaration judges one with the
// values of a specialization. Most designs have none.
func (m *Model) SpecializedEnums() map[*ast.Class][]EnumDecl {
	var out map[*ast.Class][]EnumDecl
	for cs := range m.bases {
		if !cs.openEnum {
			continue
		}
		decl, _ := cs.nodeClass()
		var walk func(s *Scope, root ast.Node)
		walk = func(s *Scope, root ast.Node) {
			ast.Inspect(root, func(n ast.Node) bool {
				if n == nil || n == root {
					return true
				}
				if cl, ok := n.(*ast.Class); ok && len(cl.Params) > 0 {
					return false
				}
				if inner, ok := m.ScopeOf(n); ok && inner != s {
					walk(inner, n)
					return false
				}
				if e, ok := n.(*ast.Enum); ok {
					if _, _, open := m.openEnum(s, e); open {
						if out == nil {
							out = map[*ast.Class][]EnumDecl{}
						}
						out[decl] = append(out[decl], EnumDecl{s, e})
					}
				}
				return true
			})
		}
		walk(cs, decl)
	}
	return out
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
