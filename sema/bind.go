package sema

import (
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
	"github.com/jfetkotto/svparse/v2/internal/ident"
	"github.com/jfetkotto/svparse/v2/svint"
)

// maxBindDepth bounds how deep an expression is bound, so a hostile program
// cannot overflow the stack.
const maxBindDepth = 400

// Bind types the expression e as seen from scope s, resolving its names. The
// result is the expression's self-determined form (LRM 11.6): each operator's
// operands already carry the width and signedness the operator gives them.
// The diagnostics list undeclared names and illegal operand types. An
// expression that cannot be typed becomes a *BBad with type Invalid, which
// causes no further diagnostics.
func (m *Model) Bind(s *Scope, e ast.Expr) (BoundExpr, []diag.Diagnostic) {
	b := m.newBinder(s)
	r := b.bindSelf(e)
	if r == nil {
		r = &BBad{exprInfo{Invalid, e}}
	}
	return r, b.diags()
}

// BindAssign types e as the right side of an assignment to something of type
// target (LRM 10.7, 11.8.1): its operands are widened to the larger of the two
// sides before the operators apply, so "a + b" assigned to a wider variable
// does not overflow at its own width. It also reports whether the value can be
// assigned to target at all.
func (m *Model) BindAssign(s *Scope, target Type, e ast.Expr) (BoundExpr, []diag.Diagnostic) {
	b := m.newBinder(s)
	r := b.bindAssign(target, e)
	return r, b.diags()
}

func (b *binder) bindAssign(target Type, e ast.Expr) BoundExpr {
	inner := e
	for {
		p, ok := inner.(*ast.Paren)
		if !ok {
			break
		}
		inner = p.X
	}
	if pat, ok := inner.(*ast.AssignPattern); ok {
		return b.bindPattern(target, pat)
	}
	if tg, ok := inner.(*ast.Tagged); ok {
		return b.bindTagged(target, tg)
	}
	if cc, ok := inner.(*ast.Concat); ok {
		// Braces assigned to an array are an unpacked array concatenation,
		// and otherwise a vector or string concatenation (LRM 10.10.2).
		switch Resolve(target).(type) {
		case *UnpackedArray, *DynamicArray, *Queue:
			return b.bindArrayConcat(target, cc)
		case *AssocArray:
			b.errorf(diag.CodeIncompatibleTypes, "10.10", e.Pos(), "an array concatenation cannot be assigned to %s", target)
			return bad(e)
		}
	}
	if nw, ok := inner.(*ast.New); ok {
		return b.bindNew(target, nw)
	}
	if ce, ok := inner.(*ast.Conditional); ok && (needsTarget(ce.Then) || needsTarget(ce.Else)) {
		// "c ? '{1, 2} : '{3, 4}": each branch takes the target's type, as
		// a pattern has none of its own (LRM 10.9, 11.4.11).
		c := b.bindSelf(ce.Cond)
		if c == nil {
			return bad(e)
		}
		b.optional++ // see bindOptional
		defer func() { b.optional-- }()
		return &BCond{exprInfo{target, e}, c, b.bindAssign(target, ce.Then), b.bindAssign(target, ce.Else)}
	}
	r := b.bindSelf(e)
	if r == nil {
		return &BBad{exprInfo{Invalid, e}}
	}
	rt := r.Type()
	widenTo(target, r)
	b.checkAssignTypes(target, e, rt)
	return r
}

// checkAssignTypes also checks a skipped return once the helper's
// specialization supplies its type (LRM 6.22.3, 13.4.1).
func (b *binder) checkAssignTypes(target Type, e ast.Expr, rt Type) {
	if unknownType(target) || unknownType(rt) {
		return
	}
	switch AssignmentOf(target, e, rt) {
	case Incompatible:
		b.errorf(diag.CodeIncompatibleTypes, AssignClause(target, rt), e.Pos(), "cannot assign %s to %s%s", rt, target, ClassDifference(rt, target))
	case CastRequired:
		b.errorf(diag.CodeCastRequired, CastClause(target), e.Pos(), "assigning %s to %s needs a cast", rt, target)
	}
}

// widenTo gives r, the right side of an assignment to something of type target,
// the width it is worked out in: the larger of the two sides. Its signedness
// stays its own (LRM 10.7, 11.6, 11.8.1).
func widenTo(target Type, r BoundExpr) {
	rt := r.Type()
	if IsIntegral(target) && IsIntegral(rt) {
		tw, _ := Bits(target)
		rw, _ := Bits(rt)
		propagate(r, intT(max(tw, rw), IsSigned(rt), IsFourState(rt)))
	}
}

// unknownType reports whether t is not known: Invalid, or a typedef of a type
// that could not be worked out, such as one of an interface whose parameters
// are not known here. Nothing is reported about such a type.
func unknownType(t Type) bool { return IsInvalid(t) || IsInvalid(Resolve(t)) }

// needsTarget reports whether e takes its type from what it is assigned to:
// an assignment pattern, a tagged union expression, "new", or a conditional
// with such a branch.
func needsTarget(e ast.Expr) bool {
	for i := 0; i < maxBindDepth; i++ {
		switch x := e.(type) {
		case *ast.Paren:
			e = x.X
			continue
		case *ast.AssignPattern, *ast.Tagged, *ast.New:
			return true
		case *ast.Conditional:
			return needsTarget(x.Then) || needsTarget(x.Else)
		}
		return false
	}
	return false
}

func bad(e ast.Expr) *BBad { return &BBad{exprInfo{Invalid, e}} }

// bindSelf binds an expression in its self-determined form.
func (b *binder) bindSelf(e ast.Expr) BoundExpr {
	if e == nil {
		return nil
	}
	if b.depth >= maxBindDepth {
		b.errorf(diag.CodeConstantLimit, "", e.Pos(), "expression nested more than %d deep", maxBindDepth)
		return bad(e)
	}
	b.depth++
	defer func() { b.depth-- }()

	switch e := e.(type) {
	case *ast.AssignPattern:
		if e.Type != nil {
			// "T'{...}" has a type of its own (LRM 10.9).
			return b.bindPattern(Invalid, e)
		}
	case *ast.Literal:
		return b.bindLiteral(e)
	case *ast.Ident:
		return b.bindIdent(e)
	case *ast.Paren:
		return b.bindSelf(e.X)
	case *ast.This:
		return b.bindThis(e, false)
	case *ast.Super:
		return b.bindThis(e, true)
	case *ast.New:
		if e.Copy != nil {
			return b.bindNew(nil, e)
		}
		return bad(e)
	case *ast.ScopedName:
		return b.bindScoped(e)
	case *ast.ParameterizedName:
		if e.Scope == nil {
			return b.bindIdent(&ast.Ident{Name: e.Name})
		}
		return b.bindScoped(&ast.ScopedName{Scope: e.Scope, Name: e.Name})
	case *ast.MemberSelect:
		if b.bareMethodSelect(b.scope, e) {
			return bad(e)
		}
		return b.bindMember(e)
	case *ast.Index:
		return b.bindIndex(e)
	case *ast.RangeSelect:
		return b.bindPartSelect(e)
	case *ast.Unary:
		return b.bindUnary(e)
	case *ast.Binary:
		return b.bindBinary(e)
	case *ast.Conditional:
		return b.bindCond(e)
	case *ast.Concat:
		return b.bindConcat(e)
	case *ast.Replicate:
		return b.bindReplicate(e)
	case *ast.Streaming:
		return b.bindStreaming(e)
	case *ast.Cast:
		return b.bindCast(e)
	case *ast.Call:
		return b.bindCall(e)
	case *ast.Inside:
		return b.bindInside(e)
	case *ast.TypeOrExpr:
		if b.scope.ClassifyName(e) == NameType {
			return &BTypeRef{exprInfo{Invalid, e}, b.typeFromName(e.X)}
		}
		return b.bindSelf(e.X)
	case *ast.TypeExpr:
		return &BTypeRef{exprInfo{Invalid, e}, b.resolveType(&e.Type)}
	case *ast.TypeRef:
		return b.bindTypeRef(e)
	case *ast.AssignExpr:
		lhs, rhs := b.bindSelf(e.LHS), b.bindSelf(e.RHS)
		if lhs == nil || rhs == nil {
			return bad(e)
		}
		return &BAssign{exprInfo{lhs.Type(), e}, e.Op, lhs, rhs}
	case *ast.IncDec:
		x := b.bindSelf(e.X)
		if x == nil {
			return bad(e)
		}
		return &BIncDec{exprInfo{x.Type(), e}, e.Op, e.Prefix, x}
	case *ast.MinTypMax:
		return b.bindSelf(e.Typ)
	case *ast.NewArray:
		b.bindOperands(e.Size, e.Init)
		return bad(e)
	case *ast.Dist:
		b.bindOperands(e.X)
		for i := range e.Items {
			if id, ok := e.Items[i].Value.(*ast.Ident); ok && id.Name == "default" {
				b.bindOperands(e.Items[i].Weight) // "default :/ w" (LRM 18.5.3) names no value
				continue
			}
			b.bindOperands(e.Items[i].Value, e.Items[i].Weight)
		}
		return &BBad{exprInfo{intT(1, false, false), e}}
	case *ast.ValueRange:
		b.bindOperands(e.Lo, e.Hi)
		return bad(e)
	}
	return bad(e)
}

// bindTypeRef takes the self-determined type without evaluating the
// operand (LRM 6.23). In a constant function the local-reference rule
// still applies before the bound operand is discarded (LRM 13.4.3).
func (b *binder) bindTypeRef(e *ast.TypeRef) BoundExpr {
	x := b.bindSelf(e.X)
	if x == nil {
		return bad(e)
	}
	if local := b.caseLocal; local != nil && inScope(b.scope, local) {
		if bad, _ := b.varyingItem(x, local); bad != nil {
			b.notConst("13.4.3", bad, "a type reference in a constant function cannot depend on simulation state")
		}
	}
	if tr, ok := x.(*BTypeRef); ok {
		return &BTypeRef{exprInfo{Invalid, e}, tr.T}
	}
	t := x.Type()
	if overWide(t) {
		t = Invalid // nothing can be declared of a type no value is wide enough for
	}
	return &BTypeRef{exprInfo{Invalid, e}, t}
}

// bindOperands binds the operands of an expression that has no value of a type
// to give, for the names and errors in them.
func (b *binder) bindOperands(es ...ast.Expr) {
	for _, e := range es {
		if e != nil {
			b.bindSelf(e)
		}
	}
}

func (b *binder) bindLiteral(e *ast.Literal) BoundExpr {
	switch e.Kind {
	case ast.LitInt, ast.LitUnbasedUnsized:
		// Shared by every binder of the model: nothing changes a bound
		// literal but propagate, and that only an unbased unsized one, which
		// is not kept (LRM 5.7.1).
		if e.Kind == ast.LitInt {
			if lit, ok := b.m.literals.Load(e); ok {
				return lit.(*BLiteral)
			}
		}
		v, err := svint.ParseLiteral(e.Text)
		if err != nil {
			b.errorf(diag.CodeInvalidType, "5.7.1", e.Pos(), "%v", err)
			return bad(e)
		}
		var t Type
		switch {
		case e.Kind == ast.LitUnbasedUnsized:
			t = typeLogic
		case !strings.Contains(e.Text, "'"):
			t = intT(v.Width(), true, true)
			if v.Width() == 32 {
				t = typeInteger
			}
		default:
			t = intT(v.Width(), v.Signed(), true)
		}
		lit := &BLiteral{exprInfo: exprInfo{t, e}, Kind: e.Kind, Value: v}
		if e.Kind == ast.LitInt {
			kept, _ := b.m.literals.LoadOrStore(e, lit)
			return kept.(*BLiteral)
		}
		return lit
	case ast.LitReal, ast.LitTime:
		num := strings.ReplaceAll(e.Text, "_", "")
		unit := ""
		if e.Kind == ast.LitTime {
			i := len(num)
			for i > 0 && (num[i-1] < '0' || num[i-1] > '9') && num[i-1] != '.' {
				i--
			}
			num, unit = num[:i], num[i:]
		}
		f, err := strconv.ParseFloat(num, 64)
		if err != nil {
			b.errorf(diag.CodeInvalidType, "5.7.2", e.Pos(), "invalid real literal %q", e.Text)
			return bad(e)
		}
		t := typeReal
		if e.Kind == ast.LitTime {
			t = typeRealt
		}
		return &BLiteral{exprInfo: exprInfo{t, e}, Kind: e.Kind, Real: f, Str: unit}
	case ast.LitString:
		// Its type is as wide as its text is long, even where no value is
		// (LRM 5.9).
		s := unquote(e.Text)
		return &BLiteral{exprInfo: exprInfo{intT(8*max(len(s), 1), false, false), e}, Kind: e.Kind, Value: svint.FromString(s), Str: s}
	case ast.LitNull:
		return &BLiteral{exprInfo: exprInfo{Null, e}, Kind: e.Kind}
	case ast.LitUnbounded:
		return &BLiteral{exprInfo: exprInfo{typeInt, e}, Kind: e.Kind}
	}
	return bad(e)
}

// unquote strips the quotes of a string literal and decodes its escapes (LRM
// 5.9).
func unquote(s string) string {
	if len(s) >= 6 && strings.HasPrefix(s, `"""`) && strings.HasSuffix(s, `"""`) {
		s = s[3 : len(s)-3]
	} else if len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"' {
		s = s[1 : len(s)-1]
	}
	var sb strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c != '\\' || i+1 >= len(s) {
			sb.WriteByte(c)
			continue
		}
		i++
		switch s[i] {
		case '\n':
			// A backslash before a newline continues the string on the next
			// line; both are dropped (LRM 5.9).
		case '\r':
			if i+1 < len(s) && s[i+1] == '\n' {
				i++ // the CRLF form
			}
		case 'n':
			sb.WriteByte('\n')
		case 't':
			sb.WriteByte('\t')
		case '\\':
			sb.WriteByte('\\')
		case '"':
			sb.WriteByte('"')
		case 'v':
			sb.WriteByte('\v')
		case 'f':
			sb.WriteByte('\f')
		case 'a':
			sb.WriteByte('\a')
		case 'x':
			if i+2 < len(s) {
				if n, err := strconv.ParseUint(s[i+1:i+3], 16, 8); err == nil {
					sb.WriteByte(byte(n))
					i += 2
					continue
				}
			}
			sb.WriteByte('x')
		case '0', '1', '2', '3', '4', '5', '6', '7':
			j := i
			for j < len(s) && j < i+3 && s[j] >= '0' && s[j] <= '7' {
				j++
			}
			n, _ := strconv.ParseUint(s[i:j], 8, 16)
			sb.WriteByte(byte(n))
			i = j - 1
		default:
			sb.WriteByte(s[i])
		}
	}
	return sb.String()
}

// isValueKind reports whether symbols of the kind can appear as operands.
func isValueKind(k SymKind) bool {
	switch k {
	case SymVariable, SymNet, SymGenvar, SymParameter, SymPort, SymArg, SymEnumMember, SymLoopVar, SymClockingSignal:
		return true
	}
	return false
}

func (b *binder) bindIdent(e *ast.Ident) BoundExpr {
	if strings.HasPrefix(e.Name, "$") {
		return b.systemCall(e, e.Name, nil)
	}
	// A name of a type, as in "$bits(a_t)", does not see a typedef below it
	// (see LookupAt).
	res := b.scope.Lookup(e.Name)
	if mayHide(res) {
		res = b.scope.refine(e.Name, e.Pos(), res)
	}
	if valueBelow(res.Symbol, e.Pos(), e) {
		res = Result{Symbol: b.scope.valueAt(e.Name, e.Pos(), e)} // the one meant is further out
	}
	if res.Symbol == nil {
		if len(res.Ambiguous) > 0 {
			b.errorf(diag.CodeUndeclared, "26.3", e.Pos(), "%q is ambiguous: imported from several packages", e.Name)
		} else if _, root := b.m.comp.Lookup(e.Name); !root {
			// A design element's own name is the root of hierarchical names
			// (LRM 23.7), as in $dumpports(top, ...): not a variable, but not
			// undeclared either.
			b.errorf(diag.CodeUndeclared, "23.9", e.Pos(), "%q is not declared", e.Name)
		}
		return bad(e)
	}
	b.checkAccess(e, res.Symbol)
	x := b.nameIn(b.heirOf(res.Symbol), e, res.Symbol)
	if n, ok := x.(*BName); ok && neverConstant(n.Sym) {
		n.mayInherit = b.m.mayInherit(b.scope, e.Name, e.Pos(), n.Sym)
	}
	return x
}

// nameOf turns a resolved symbol into an operand.
func (b *binder) nameOf(e ast.Expr, sym *Symbol) BoundExpr {
	switch {
	case isValueKind(sym.Kind):
		return &BName{exprInfo: exprInfo{b.typeOfSymbol(sym), e}, Sym: sym}
	case sym.Kind.IsType():
		var t Type = Invalid
		b.withScope(sym.Scope, func() {
			switch sym.Kind {
			case SymTypedef:
				t = b.typedefType(sym)
			case SymClass:
				t = b.classType(sym)
			case SymTypeParam:
				t = b.typeParamType(sym)
			}
		})
		return &BTypeRef{exprInfo{Invalid, e}, t}
	case sym.Kind == SymFunction:
		if fn, ok := sym.Decl.(*ast.Function); ok && fn.ReturnType.Name != "void" && fn.ReturnType.Name != "" && sym.Scope != nil && sym.Scope.Kind != ScopeClass && len(fn.Args) == 0 && !fn.Prototype {
			inside := false
			for s := b.scope; s != nil; s = s.Parent {
				if s.Node == ast.Node(fn) {
					inside = true
				}
			}
			if !inside {
				b.errorf(diag.CodeInvalidExpression, "13.5.5", e.Pos(), "a call of the non-void function %q needs parentheses", sym.Name)
			}
		}
		return &BCall{exprInfo: exprInfo{b.returnType(sym), e}, Name: sym.Name, Sym: sym}
	}
	return &BName{exprInfo: exprInfo{Invalid, e}, Sym: sym}
}

func (b *binder) bindScoped(e *ast.ScopedName) BoundExpr {
	if b.env != nil && b.env.cur != nil {
		if sym, t := b.scopedOperand(b.scope, e); sym != nil {
			if isMethod(sym) {
				return b.bindCall(bareMethodCall(e))
			}
			// T::k takes both its type and value from the actual class
			// specialization, including inherited constants (LRM 8.23, 8.25).
			if cl, ok := t.(*Class); ok && (sym.Kind == SymParameter || sym.Kind == SymEnumMember) {
				return b.nameIn(cl, e, sym)
			}
		}
	}
	path, ok := scopedPath(e)
	if !ok {
		return bad(e)
	}
	res := b.scope.LookupQualifiedAt(path, e.Pos())
	if res.Symbol == nil && b.unknowableScope(path) {
		return bad(e)
	}
	if res.Symbol == nil {
		b.errorf(diag.CodeUndeclared, "26.3", e.Pos(), "%q is not declared", strings.Join(path, "::"))
		return bad(e)
	}
	b.checkUnspecialised(e, res.Symbol)
	b.checkAccess(e, res.Symbol)
	b.checkStaticMember(e, res.Symbol)
	return b.nameIn(b.memberClass(e, path, res.Symbol), e, res.Symbol)
}

// checkStaticMember reports "C::n" outside any class where n is a property
// that belongs to each object: only a static one is named through the class
// (LRM 8.9, 8.10).
func (b *binder) checkStaticMember(e *ast.ScopedName, member *Symbol) {
	id, ok := e.Scope.(*ast.Ident)
	if !ok || member.Kind != SymVariable || member.Scope == nil || member.Scope.Kind != ScopeClass || enclosingClass(b.scope) != nil {
		return
	}
	if csym := b.scope.Lookup(id.Name).Symbol; csym == nil || csym.Kind != SymClass {
		return
	}
	if v, ok := member.Decl.(*ast.Variable); ok && !v.IsStatic && !(v.Const && v.InitialExpr != nil) {
		b.errorf(diag.CodeInvalidExpression, "8.9", e.Pos(), "%q is a property of each object of class %q; only a static one is named through the class", e.Name, id.Name)
	}
}

// unknowableScope reports whether a scoped name starts in a scope whose
// members are not known here: the built-in std package and its classes, or a
// type parameter ("TYPE::type_name"), whose members are those of the type it
// takes in each specialisation (LRM 8.25).
func (b *binder) unknowableScope(path []string) bool {
	if builtinScope(path) {
		return true
	}
	if len(path) < 2 {
		return false
	}
	sym := b.scope.Lookup(path[0]).Symbol
	return sym != nil && sym.Kind == SymTypeParam
}

// checkUnspecialised reports "C::name" where C is a class with parameters,
// written without "#(...)", outside C and its subclasses: the scope of a
// parameterised class is one of its specialisations, so C must say which, and
// "C#()::name" selects the default one (LRM 8.25.1). Only data and parameters
// are checked; static method calls through the bare name are widely accepted.
func (b *binder) checkUnspecialised(e *ast.ScopedName, member *Symbol) {
	id, ok := e.Scope.(*ast.Ident)
	if !ok {
		return
	}
	csym := b.scope.Lookup(id.Name).Symbol
	if csym == nil || csym.Kind != SymClass {
		return
	}
	cl, ok := csym.Decl.(*ast.Class)
	if !ok || len(cl.Params) == 0 {
		return
	}
	for s := b.scope; s != nil; s = s.Parent {
		for k, n := s, 0; k != nil && n < baseChainLimit; k, n = b.m.superScope(k), n+1 {
			if k.Node == ast.Node(cl) {
				return
			}
		}
	}
	b.errorf(diag.CodeInvalidExpression, "8.25.1", e.Pos(), "class %q has parameters: write %s#()::%s to use its default specialisation", cl.Name, cl.Name, e.Name)
}

// returnType resolves a function's declared return type.
// returnKey marks a function whose return type is being resolved.
type returnKey struct{ sym *Symbol }

func (b *binder) returnType(sym *Symbol) Type {
	fn, ok := sym.Decl.(*ast.Function)
	if !ok {
		return Invalid
	}
	// A return type whose size calls the function itself has no type: stop
	// there rather than resolve it again at every level.
	t := b.signatureType(returnKey{sym}, func(b *binder) Type {
		var t Type = Invalid
		b.withScope(sym.Scope, func() { t = b.resolveType(&fn.ReturnType) })
		// With nothing written before the name the function returns one bit;
		// a range or "signed" alone makes it a logic vector (LRM 13.4.1).
		if rt := &fn.ReturnType; rt.Name == "" && len(rt.PackedDims) == 0 && !rt.Signed {
			return typeLogic
		}
		return t
	})
	if t == nil {
		return Invalid
	}
	return t
}

// signatureType is the return type (returnKey) or the type of a formal
// argument (formalKey) of a subroutine, which resolve works out. Every call
// of the subroutine asks for them, and each ask claimed the model's cache,
// so calls bound on several goroutines at once (hover requests) waited on
// each other, every time. Now the type is kept once worked out and read
// without a claim after that.
//
// It is kept and read only at the top: when the ask uses the model's own
// cache, is not a step of some larger resolution there (no claim held) and
// is not part of a constant evaluation running on the environment. A private
// cache (an Env's, an Instance's) is never used: its asks run inside an
// evaluation, and a resolution in progress in another cache could not be
// seen from it. A type is kept only if working it out raised no diagnostic
// and named nothing in another instance (which an Instance records, see
// UsedHierarchy), so a later ask that reads it misses nothing it would have
// reported or recorded. A quiet ask (Query) skips some reports, such as LRM
// 8.25's in checkSpecialisation, so what it works out is kept apart (quiet
// in signatureKey) and read only by quiet asks; a quiet ask may also read
// what a reporting one kept, as quiet only takes reports away. Either way a kept
// type changes no answer and no diagnostic, whatever was asked first. An ask
// from inside a resolution, which might meet a cycle in progress, works the
// type out again, as before, and so does one whose type is reported. It is
// nil, and nothing is resolved, if key is being resolved already: its type
// depends on itself.
func (b *binder) signatureType(key any, resolve func(*binder) Type) Type {
	tc := b.cache()
	top := !b.building && tc.shared != nil && (b.env == nil || b.env.nest == 0)
	own := signatureKey{key, b.quiet}
	lookup := func() (Type, bool) {
		if t, ok := cached(b, tc, signatureTypes, own); ok || !b.quiet {
			return t, ok
		}
		return cached(b, tc, signatureTypes, signatureKey{key, false})
	}
	if top {
		if t, ok := lookup(); ok {
			return t
		}
	}
	defer b.claim(tc)()
	if top {
		if t, ok := lookup(); ok {
			return t
		}
	}
	busy := tc.working()
	if busy[key] {
		return nil
	}
	busy[key] = true
	defer delete(busy, key)
	if !top {
		return resolve(b)
	}
	// On a copy of the binder, to see the diagnostics this raises and the
	// other instances it names alone.
	sub := *b
	sub.set = diag.Set{}
	var hierarchical bool
	sub.hierarchical = &hierarchical
	t := resolve(&sub)
	if hierarchical && b.hierarchical != nil {
		*b.hierarchical = true
	}
	if sub.set.Len() > 0 {
		b.set.AddAll(sub.set.Sorted())
	} else if !hierarchical {
		keep(b, tc, signatureTypes, own, t)
	}
	return t
}

// signatureKey is what a signature type is kept under: its returnKey or
// formalKey, and whether the ask that worked it out was quiet (see
// signatureType).
type signatureKey struct {
	key   any
	quiet bool
}

// definitionScope is the scope of the module, interface or program that s is
// in, or nil.
func definitionScope(s *Scope) *Scope {
	for ; s != nil; s = s.Parent {
		if s.Def != nil {
			return s
		}
	}
	return nil
}

// dottedPath returns the names of a chain of member selects over an identifier.
func dottedPath(e ast.Expr) ([]string, bool) {
	switch e := e.(type) {
	case *ast.Ident:
		return []string{e.Name}, true
	case *ast.MemberSelect:
		p, ok := dottedPath(e.X)
		if !ok {
			return nil, false
		}
		return append(p, e.Member), true
	}
	return nil, false
}

func (b *binder) bindMember(e *ast.MemberSelect) BoundExpr {
	if b.astray && b.leavesInstance(e) {
		return bad(e)
	}
	if id, ok := e.X.(*ast.Ident); ok {
		it := b.scope.Lookup(id.Name).Symbol
		if valueBelow(it, id.Pos(), id) {
			it = b.scope.valueAt(id.Name, id.Pos(), id)
		}
		if it != nil {
			// The index symbol is named "iter.index"; the method is matched
			// by its own name, either spelling (LRM 5.6.1).
			if idx := b.m.indexOf(it); idx != nil && len(idx.Name) > len(it.Name) && sameName(idx.Name[len(it.Name)+1:], e.Member) {
				return &BName{exprInfo: exprInfo{b.typeOfSymbol(idx), e}, Sym: idx}
			}
		}
	}
	if path, ok := dottedPath(e); ok {
		if first := b.scope.Lookup(path[0]).Symbol; first == nil || !isValueKind(first.Kind) && !first.Kind.IsType() {
			// A hierarchical name through instances and blocks.
			sym, rest := b.scope.LookupPath(path)
			if sym != nil && sym.Kind == SymVariable && b.automaticMember(first, sym) {
				b.errorf(diag.CodeInvalidExpression, "6.21", e.Pos(), "%q is an automatic variable and cannot be named hierarchically", sym.Name)
			}
			away := sym != nil && b.scope.elsewhere(path, sym)
			var reached *Env
			if sym == nil && first == nil || away {
				if b.hierarchical != nil {
					*b.hierarchical = true
				}
				displaced := b.displaced()
				if displaced && (sym == nil || !b.m.dependsOn(sym, false).fixed()) {
					return bad(e)
				}
				b.env.named(b.scope, path)
				if s, r, env, ok := b.env.reached(path); ok && !displaced {
					if sym == nil && !b.quiet {
						b.m.noteUpward(b.scope, e, path) // still to be checked
					}
					sym, rest = clockvarOf(s, r)
					reached = env
				}
			}
			if sym != nil {
				nb := b
				if reached != nil || away || definitionScope(sym.Scope) != definitionScope(b.scope) {
					// Into another instance (LRM 23.6): its parameters are
					// that instance's, which only elaboration knows. It says
					// for an interface instance; otherwise the name is typed
					// by the definition's defaults, and what they would
					// report is left to the instance itself.
					nb = &binder{m: b.m, scope: b.scope, building: b.building, quiet: b.quiet, hierarchical: b.hierarchical, outer: b.around()}
					if b.undecided() {
						nb.env, nb.tc = b.env, b.tc
					} else if reached != nil {
						nb.env, nb.tc = reached, reached.types()
						done, ok := b.toInstance(nb, sym, e.Pos())
						if !ok {
							return bad(e)
						}
						defer done()
					} else if first != nil {
						if ie := b.env.connected(first); ie != nil {
							nb.env, nb.tc = ie, ie.types()
						}
					}
				}
				// "f.m" inside function f reads its return variable (LRM
				// 13.4.1), so the call is bound to the name alone and only
				// then is the member taken from its value.
				head := ast.Expr(e)
				if sym.Kind == SymFunction {
					for range rest {
						head = head.(*ast.MemberSelect).X
					}
				}
				var x BoundExpr = nb.nameOf(head, sym)
				if bn, ok := x.(*BName); ok && nb != b && sym.Kind == SymParameter {
					// Only the parameters of an interface instance's own
					// can be read through its name: elaboration says what
					// they are. Any other's value is not known here.
					if first != nil && b.m.interfaceOwns(first, sym) {
						bn.Via = first
					} else {
						bn.Hierarchical = true
					}
				}
				for _, f := range rest {
					x = b.memberOf(e, x, f)
				}
				b.own(x, sym, path)
				return x
			}
			if first == nil {
				// Perhaps an upward reference (LRM 23.8): "a.b" with a an
				// instance or module above whatever instantiates this one.
				// Only elaboration can tell; see UpwardRefs.
				// Computing a shared entry the text is a declaration's own, whoever asked.
				if !b.quiet || b.building {
					b.m.noteUpward(b.scope, e, path)
				}
				return bad(e)
			}
		}
	}
	if x := b.elementParameter(e); x != nil {
		return x
	}
	if x := b.loopIteration(e.X); x != nil {
		return b.memberOf(e, x, e.Member)
	}
	if x := b.indexedHierarchical(e); x != nil {
		return x
	}
	x := b.bindSelf(e.X)
	if x == nil {
		return bad(e)
	}
	return b.memberOf(e, x, e.Member)
}

// displaced reports whether b's environment is of no instance of the design element
// that its scope is in: b works for a member of an object, named in another
// element, whose class says which values are around it but not where in the
// hierarchy it is. A hierarchical name there leads to an instance that is not
// known. "$bits(u.x)" is legal in the size of such a member (LRM 20.6.2; only 6.23
// and 20.6.1 forbid the name), and what u.x is with the defaults, or from where the
// object is named, would make it a wrong one.
func (b *binder) displaced() bool {
	return b.env != nil && !b.env.plain() && !b.undecided() && !b.env.sees(b.scope) && !b.scope.element().around(b.env.nestedIn())
}

// indexedHierarchical binds a hierarchical name that picks out an element of an
// instance array or an iteration of a generate loop, "u[1].sig" or "g[i].sig",
// when the environment knows what it reaches. It returns nil otherwise.
func (b *binder) indexedHierarchical(e *ast.MemberSelect) BoundExpr {
	path, ok := b.indexedPath(e)
	if !ok {
		return nil
	}
	if b.hierarchical != nil {
		*b.hierarchical = true
	}
	if b.displaced() {
		return bad(e)
	}
	b.env.named(b.scope, path)
	sym, rest, env, ok := b.env.reached(path)
	sym, rest = clockvarOf(sym, rest)
	// A parameter is not a constant read this way, and an interface's has its
	// own rules (see elementParameter).
	if !ok || sym.Kind != SymVariable && sym.Kind != SymNet && sym.Kind != SymClockingSignal {
		return nil
	}
	nb := &binder{m: b.m, scope: b.scope, env: env, tc: env.types(), quiet: b.quiet, building: b.building, hierarchical: b.hierarchical, outer: b.around()}
	done, ok := b.toInstance(nb, sym, e.Pos())
	if !ok {
		return bad(e)
	}
	defer done()
	var x BoundExpr = nb.nameOf(e, sym)
	for _, f := range rest {
		x = b.memberOf(e, x, f)
	}
	b.own(x, sym, path)
	b.set.AddAll(nb.diags())
	return x
}

// clockvarOf is sym with the names rest selected from it, and if sym is a clocking
// block the clockvar that the first of them is, with the rest: elaboration follows
// a name no further than what an instance or a generate block declares.
func clockvarOf(sym *Symbol, rest []string) (*Symbol, []string) {
	if sym != nil && sym.Kind == SymClocking && len(rest) > 0 {
		if v, ok := sym.Child.Own(rest[0]); ok {
			return v, rest[1:]
		}
	}
	return sym, rest
}

// indexedPath is the hierarchical name e, with each constant index of an
// instance array element or generate loop iteration folded into its
// component ("u[1]"), when b has an environment to follow it in and at least
// one component is indexed. The first name must not be a value, type or port.
func (b *binder) indexedPath(e *ast.MemberSelect) ([]string, bool) {
	var path []string
	var indexed bool
	var walk func(x ast.Expr) bool
	walk = func(x ast.Expr) bool {
		switch x := x.(type) {
		case *ast.Ident:
			path = append(path, x.Name)
			s := b.scope.Lookup(x.Name).Symbol
			return s == nil || !isValueKind(s.Kind) && !s.Kind.IsType() && s.Kind != SymPort
		case *ast.MemberSelect:
			if !walk(x.X) {
				return false
			}
			path = append(path, x.Member)
			return true
		case *ast.Index:
			if !walk(x.X) {
				return false
			}
			n := &binder{m: b.m, scope: b.scope, env: b.env, tc: b.tc, quiet: true, building: b.building, outer: b.around()}
			be := n.bindSelf(x.Index)
			if be == nil || IsInvalid(be.Type()) {
				return false
			}
			c, ok := n.eval(be)
			if !ok {
				return false
			}
			v, ok := c.Int64()
			if !ok {
				return false
			}
			path[len(path)-1] = ident.Elem(path[len(path)-1], "["+strconv.FormatInt(v, 10)+"]")
			indexed = true
			return true
		}
		return false
	}
	if b.env == nil || !walk(e) || !indexed {
		return nil, false
	}
	return path, true
}

// interfaceOwns reports whether sym is declared by the interface that inst is
// an instance of.
func (m *Model) interfaceOwns(inst, sym *Symbol) bool {
	if inst.Kind != SymInstance {
		return false
	}
	def, ok := m.comp.Lookup(inst.Target)
	if !ok || def.Kind != DefInterface {
		return false
	}
	d := definitionScope(sym.Scope)
	return d != nil && d.Def == def
}

// elementParameter binds "arr[1].W", a parameter of an element of an array of
// interface instances, or returns nil if e is not one. The elements share their
// parameters, so which is selected does not matter to the value.
func (b *binder) elementParameter(e *ast.MemberSelect) BoundExpr {
	x, selects := e.X, 0
	for ix, ok := x.(*ast.Index); ok; ix, ok = x.(*ast.Index) {
		x, selects = ix.X, selects+1
	}
	id, ok := x.(*ast.Ident)
	if !ok || selects == 0 {
		return nil
	}
	inst := b.scope.Lookup(id.Name).Symbol
	if inst == nil || inst.Kind != SymInstance {
		return nil
	}
	if in, ok := inst.Decl.(*ast.Instance); !ok || len(in.UnpackedDims) != selects {
		return nil
	}
	if def, ok := b.m.comp.Lookup(inst.Target); !ok || def.Kind != DefInterface {
		return nil
	}
	sym, rest := b.scope.LookupPath([]string{id.Name, e.Member})
	if sym == nil || len(rest) > 0 || sym.Kind != SymParameter {
		return nil
	}
	var t Type
	b.inInterface(inst, func() { t = b.typeOfSymbol(sym) })
	return &BName{exprInfo: exprInfo{t, e}, Sym: sym, Via: inst}
}

// interfaceMemberType is the type of sym, a member of the interface that x (an
// interface port, an instance nested in one, or an element of an array of
// them) reaches: with the parameters of the instance there when the
// environment knows it, and the interface's defaults otherwise. A typedef or
// type parameter has the type it names (LRM 6.18).
func (b *binder) interfaceMemberType(x BoundExpr, sym *Symbol) Type {
	return b.throughInterface(x, sym, func() Type { return b.memberType(sym) })
}

// throughInterface is what f finds for interfaceMemberType.
func (b *binder) throughInterface(x BoundExpr, sym *Symbol, f func() Type) Type {
	if chain := interfaceChain(x); chain != nil && b.env.connected(chain[0].sym) != nil {
		var t Type
		b.inInterfaces(chain, func() { t = f() })
		return t
	} else if chain != nil && b.displaced() && !b.m.dependsOn(sym, false).fixed() {
		return Invalid
	}
	// A virtual interface written with "#(...)": its members' types follow
	// those values (LRM 25.9).
	return b.inVirtualInterface(x.Type(), sym, x.Source().Pos(), f)
}

// memberType is the type a member of an interface has: the one a typedef or
// type parameter names, and the declared type of anything else.
func (b *binder) memberType(sym *Symbol) Type {
	switch sym.Kind {
	case SymTypedef:
		return b.typedefType(sym)
	case SymTypeParam:
		return b.typeParamType(sym)
	}
	return b.typeOfSymbol(sym)
}

// interfaceHop is one step of a name into an interface: the port or instance
// sym, or the generate block called block.
type interfaceHop struct {
	sym   *Symbol
	block string
}

// isBlockStep reports whether x names a generate block of the interface behind
// a port, "p.g" or "p.f[1]": a BMember whose Field is the block's name and
// whose Sym is the block (see blockStep).
func isBlockStep(x BoundExpr) bool {
	m, ok := x.(*BMember)
	return ok && m.Sym != nil && m.Sym.Kind == SymGenerateBlock
}

// interfaceChain lists what x goes through to reach an interface: an interface
// port or instance, then the instances and generate blocks in it, as
// "p.g.i.arr[1]" does. It is nil if x is not such a name, as a virtual
// interface variable is not.
func interfaceChain(x BoundExpr) []interfaceHop {
	var chain []interfaceHop
	for {
		switch n := x.(type) {
		case *BIndex:
			x = n.X
		case *BMember:
			switch {
			case isBlockStep(n):
				chain = append(chain, interfaceHop{block: n.Field})
			case n.Sym != nil && n.Sym.Kind == SymInstance:
				chain = append(chain, interfaceHop{sym: n.Sym})
			default:
				return nil
			}
			x = n.X
		case *BName:
			if n.Sym.Kind != SymPort && n.Sym.Kind != SymInstance {
				return nil
			}
			chain = append(chain, interfaceHop{sym: n.Sym})
			slices.Reverse(chain)
			return chain
		default:
			return nil
		}
	}
}

// inInterfaces runs f in the environment at the end of chain, each step found
// from the one before it.
func (b *binder) inInterfaces(chain []interfaceHop, f func()) {
	if len(chain) == 0 {
		f()
		return
	}
	rest := func() { b.inInterfaces(chain[1:], f) }
	if chain[0].block == "" {
		b.inInterface(chain[0].sym, rest)
		return
	}
	if b.env != nil && b.env.Block != nil {
		if be, _ := b.env.Block(chain[0].block); be != nil {
			defer b.useEnv(be)()
		}
	}
	rest()
}

// generated is the scope of the generate block called name where chain ends,
// or nil if the environment knows of none.
func (b *binder) generated(chain []interfaceHop, name string) *Scope {
	if len(chain) == 0 || b.env.connected(chain[0].sym) == nil {
		return nil
	}
	var sc *Scope
	b.inInterfaces(chain, func() {
		if b.env != nil && b.env.Block != nil {
			_, sc = b.env.Block(name)
		}
	})
	return sc
}

// blockStep binds e, the generate block sym called name where x reaches, or
// returns nil if the instance there has not generated it. Which blocks there
// are depends on its parameters, so only elaboration knows.
func (b *binder) blockStep(e ast.Expr, x BoundExpr, name string, sym *Symbol) BoundExpr {
	if b.generated(interfaceChain(x), name) == nil {
		return nil
	}
	return &BMember{exprInfo{Invalid, e}, x, name, sym}
}

// blockMember selects name in the generate block x names (LRM 23.6). A type
// declared in a block cannot be reached through a port (LRM 6.18).
func (b *binder) blockMember(e ast.Expr, x *BMember, name string) BoundExpr {
	none := &BMember{exprInfo{Invalid, e}, x, name, nil}
	chain := interfaceChain(x)
	if len(chain) == 0 {
		return none
	}
	sc := b.generated(chain[:len(chain)-1], x.Field)
	if sc == nil {
		return none
	}
	sym, ok := sc.Own(name)
	switch {
	case !ok:
		b.errorf(diag.CodeUndeclared, "25.3", e.Pos(), "generate block %s has no member %q", x.Field, name)
	case sym.Kind == SymGenerateBlock:
		if step := b.blockStep(e, x, name, sym); step != nil {
			return step
		}
	case sym.Kind == SymInstance:
		if t := b.nestedInterface(x, sym); t != nil {
			return &BMember{exprInfo{t, e}, x, name, sym}
		}
	case !sym.Kind.IsType():
		return &BMember{exprInfo{b.interfaceMemberType(x, sym), e}, x, name, sym}
	}
	return none
}

// loopIteration binds "p.f[1]", an iteration of a generate loop of the
// interface behind a port, or returns nil if x is not one.
func (b *binder) loopIteration(x ast.Expr) BoundExpr {
	ix, ok := x.(*ast.Index)
	if !ok {
		return nil
	}
	ms, ok := ix.X.(*ast.MemberSelect)
	if !ok {
		return nil
	}
	head := ast.Expr(ms)
	for {
		if m, ok := head.(*ast.MemberSelect); ok {
			head = m.X
		} else if i, ok := head.(*ast.Index); ok {
			head = i.X
		} else {
			break
		}
	}
	id, ok := head.(*ast.Ident)
	if !ok {
		return nil
	}
	if s := b.scope.Lookup(id.Name).Symbol; s == nil || s.Kind != SymPort {
		return nil
	}
	base := b.bindSelf(ms.X)
	chain := interfaceChain(base)
	if chain == nil {
		return nil
	}
	var parent *Scope
	if last := chain[len(chain)-1]; last.block != "" {
		parent = b.generated(chain[:len(chain)-1], last.block)
	} else if vi, ok := Resolve(base.Type()).(*VirtualInterface); ok {
		if def, ok := b.interfaceDefinition(base, vi); ok {
			parent = b.m.defs[def]
		}
	}
	if parent == nil {
		return nil
	}
	sym, ok := parent.Own(ms.Member)
	if !ok || sym.Kind != SymGenerateBlock {
		return nil
	}
	n := &binder{m: b.m, scope: b.scope, env: b.env, tc: b.tc, quiet: true, building: b.building, outer: b.around()}
	be := n.bindSelf(ix.Index)
	if be == nil || IsInvalid(be.Type()) {
		return nil
	}
	c, ok := n.eval(be)
	if !ok {
		return nil
	}
	v, ok := c.Int64()
	if !ok {
		return nil
	}
	return b.blockStep(ix, base, ident.Elem(ms.Member, "["+strconv.FormatInt(v, 10)+"]"), sym)
}

// nestedInterface is the type of sym, an interface instance inside the
// interface that x reaches ("p.i", LRM 25.3), so that its members can be named
// in turn; nil if sym is not one or x is not a port or instance.
func (b *binder) nestedInterface(x BoundExpr, sym *Symbol) Type {
	chain := interfaceChain(x)
	if sym.Kind != SymInstance || chain == nil {
		return nil
	}
	def, ok := b.m.comp.Lookup(sym.Target)
	in, isInst := sym.Decl.(*ast.Instance)
	if !ok || !isInst || def.Kind != DefInterface {
		return nil
	}
	var t Type
	b.inInterfaces(chain, func() {
		b.withScope(sym.Scope, func() {
			t = b.wrapUnpacked(&VirtualInterface{Interface: def.Name}, in.UnpackedDims, in.Pos())
		})
	})
	return t
}

// modportExpression is the type of the modport expression port name of the
// modport of x, a virtual interface or interface port, whose interface has scope
// sc, ".name(expr)" (LRM 25.5.4): the type of expr as the interface sees it,
// Invalid for ".name()". ok is false when the modport has no such port. Problems
// in expr are reported where the modport is declared, so a sub-binder binds it
// and its diagnostics are dropped.
func (b *binder) modportExpression(x BoundExpr, sc *Scope, name string) (Type, bool) {
	vi, _ := Resolve(x.Type()).(*VirtualInterface)
	if vi == nil {
		return nil, false
	}
	port := b.m.modportPort(sc, vi.Modport, name)
	if port == nil {
		return nil, false
	}
	o := port.Decl.(*ast.ModportItem)
	if o.Expr == nil {
		return Invalid, true
	}
	return b.throughInterface(x, port, func() Type { return b.typeAsDeclared(sc, o.Expr) }), true
}

// typeAsDeclared is the type of e, written in the scope sc of a declaration that
// reports what is wrong with it. Through a virtual interface it is not known
// which instance the declaration is in (LRM 25.9), so neither are the instances
// that e reaches from it: a name into one has no type then, as the defaults of
// its parameters may give a wrong one.
func (b *binder) typeAsDeclared(sc *Scope, e ast.Expr) Type {
	sub := &binder{m: b.m, scope: sc, env: b.env, tc: b.tc, quiet: true, building: b.building, hierarchical: b.hierarchical, asked: b.asked, outer: b.around()}
	if d := definitionScope(sc); d != nil && b.env != nil && !b.undecided() {
		sub.astray = b.env.instanceOf() != d.Def
	}
	be := sub.bindSelf(e)
	b.takeCircular(sub)
	if be == nil {
		return Invalid
	}
	return be.Type()
}

// leavesInstance reports whether e, "a.b" or "a[1].b.c", is a name that starts at
// an instance, an interface port or something that is not declared here.
func (b *binder) leavesInstance(e ast.Expr) bool {
	for {
		switch x := e.(type) {
		case *ast.MemberSelect:
			e = x.X
			continue
		case *ast.Index:
			e = x.X
			continue
		case *ast.Ident:
			sym := b.scope.Lookup(x.Name).Symbol
			if sym != nil && sym.Kind == SymPort {
				_, iface := Resolve(b.typeOfSymbol(sym)).(*VirtualInterface)
				return iface
			}
			return sym == nil || sym.Kind == SymInstance
		}
		return false
	}
}

// clockvarType is the type of sym, the clockvar that d declares: that of the
// expression it stands for (LRM 14.5), or of the signal of its name in the scope
// around the clocking block (LRM 14.3).
func (b *binder) clockvarType(sym *Symbol, d *ast.ClockingSignal) Type {
	around := sym.Scope.Parent
	if d.Expr != nil {
		return b.typeAsDeclared(around, d.Expr)
	}
	signal := around.Lookup(d.Name).Symbol
	if signal == nil || !isValueKind(signal.Kind) {
		return Invalid
	}
	return b.typeOfSymbol(signal)
}

// modportPort is the symbol that stands for the port ".name(expr)" of modport mp
// of the interface with scope sc, or nil if there is none. The scope has none, as
// only the modport sees the name (LRM 25.5.4).
func (m *Model) modportPort(sc *Scope, mp, name string) *Symbol {
	if mp == "" {
		return nil
	}
	msym, ok := sc.Own(mp)
	if !ok {
		return nil
	}
	decl, ok := msym.Decl.(*ast.Modport)
	if !ok {
		return nil
	}
	for i := range decl.Others {
		o := &decl.Others[i]
		if o.Kind == "expression" && sameName(o.Name, name) {
			port, _ := m.modportPorts.LoadOrStore(o, &Symbol{Name: o.Name, Kind: SymPort, Scope: sc, Decl: o})
			return port.(*Symbol)
		}
	}
	return nil
}

// inInterface runs f with the values and types of the interface instance
// behind sym, if the environment knows it.
func (b *binder) inInterface(sym *Symbol, f func()) {
	if ie := b.env.connected(sym); ie != nil {
		defer b.useEnv(ie)()
	}
	f()
}

// interfaceDefinition is the interface that x, of type t, reaches: the one t
// names, or, for a generic "interface p" port, the one the environment has
// connected to it (LRM 25.3.3).
func (b *binder) interfaceDefinition(x BoundExpr, t *VirtualInterface) (*Definition, bool) {
	if t.Interface != "" {
		return b.m.comp.Lookup(t.Interface)
	}
	chain := interfaceChain(x)
	if len(chain) == 0 || b.env.connected(chain[0].sym) == nil {
		return nil, false
	}
	var def *Definition
	b.inInterfaces(chain, func() { def = b.env.Definition })
	return def, def != nil
}

// memberOf selects field name of x by x's type.
func (b *binder) memberOf(e ast.Expr, x BoundExpr, name string) BoundExpr {
	if isBlockStep(x) {
		return b.blockMember(e, x.(*BMember), name)
	}
	if m, ok := x.(*BMember); ok {
		if sym, left := clockvarOf(m.Sym, []string{name}); len(left) == 0 {
			return &BMember{exprInfo{b.interfaceMemberType(m.X, sym), e}, x, name, sym}
		}
	}
	if IsInvalid(x.Type()) {
		return &BMember{exprInfo{Invalid, e}, x, name, nil}
	}
	switch t := Resolve(x.Type()).(type) {
	case *Struct:
		return b.fieldOf(e, x, name, t.Members, t.owner)
	case *Union:
		return b.fieldOf(e, x, name, t.Members, t.owner)
	case *Class:
		if cs := b.scopeOfClass(t); cs != nil {
			sym, ok := cs.syms[key(name)]
			if !ok {
				sym, ok = b.m.inheritedMember(cs, name, nil)
			}
			if ok {
				b.checkAccess(e, sym)
				if b.probing() != nil && !t.specialized() && b.otherSpecialization(x, sym) {
					return &BMember{exprInfo{Invalid, e}, x, name, sym}
				}
				typ := b.typeIn(b.receiver(x, t), sym, e.Pos(), func() Type {
					if sym.Kind == SymFunction {
						return b.returnType(sym)
					}
					return b.typeOfSymbol(sym)
				})
				return &BMember{exprInfo{typ, e}, x, name, sym}
			}
		}
		if builtinClasses[t.Name] == t {
			// The members of the built-in std classes are not modelled.
			return &BMember{exprInfo{Invalid, e}, x, name, nil}
		}
		// A base that cannot be found, in a library that is not part of the
		// compilation, may well have the member.
		if cs := b.scopeOfClass(t); cs == nil || !b.m.hasOpenBase(cs) {
			b.errorf(diag.CodeUndeclared, "8.5", e.Pos(), "class %s has no member %q", t.Name, name)
		}
		return &BMember{exprInfo{Invalid, e}, x, name, nil}
	case *VirtualInterface:
		if def, ok := b.interfaceDefinition(x, t); ok {
			if sc, ok := b.m.defs[def]; ok {
				if sym, ok := sc.syms[key(name)]; ok {
					if sym.Kind == SymGenerateBlock {
						if step := b.blockStep(e, x, name, sym); step != nil {
							return step
						}
						return &BMember{exprInfo{Invalid, e}, x, name, nil}
					}
					if t := b.nestedInterface(x, sym); t != nil {
						return &BMember{exprInfo{t, e}, x, name, sym}
					}
					return &BMember{exprInfo{b.interfaceMemberType(x, sym), e}, x, name, sym}
				}
				if ty, ok := b.modportExpression(x, sc, name); ok {
					return &BMember{exprInfo{ty, e}, x, name, nil}
				}
				if sym := sc.Lookup(name).Symbol; sym == nil {
					b.errorf(diag.CodeUndeclared, "25.3", e.Pos(), "interface %s has no member %q", def.Name, name)
				}
			}
		}
		return &BMember{exprInfo{Invalid, e}, x, name, nil}
	case *Enum:
		if name == "name" {
			return &BMember{exprInfo{String, e}, x, name, nil}
		}
	}
	return &BMember{exprInfo{Invalid, e}, x, name, nil}
}

// otherSpecialization reports whether sym, a member reached through the handle
// recv, is declared in a class whose parameters b's environment gives values,
// and recv is not this or super. The values are those of the specialization
// being checked, and a class is one type for all of them (see Class), so recv
// may be another specialization: the member's type is not known.
func (b *binder) otherSpecialization(recv BoundExpr, sym *Symbol) bool {
	if b.env == nil || len(b.env.Params)+len(b.env.Types) == 0 || sym.Scope == nil {
		return false
	}
	if _, ok := recv.(*BThis); ok {
		return false
	}
	cl, ok := sym.Scope.Node.(*ast.Class)
	if !ok {
		return false
	}
	for i := range cl.Params {
		p := sym.Scope.syms[key(cl.Params[i].Name)]
		if p == nil {
			continue
		}
		if _, ok := b.env.Types[p]; ok {
			return true
		}
		if _, ok := b.env.Params[p]; ok {
			return true
		}
	}
	return false
}

func (b *binder) fieldOf(e ast.Expr, x BoundExpr, name string, members []Member, owner *instancePath) BoundExpr {
	for _, m := range members {
		if ident.Same(m.Name, name) {
			return &BMember{exprInfo{owned(m.Type, owner), e}, x, name, nil}
		}
	}
	b.errorf(diag.CodeUndeclared, MemberClause(x.Type()), e.Pos(), "%s has no member %q", x.Type(), name)
	return &BMember{exprInfo{Invalid, e}, x, name, nil}
}

func (b *binder) bindIndex(e *ast.Index) BoundExpr {
	x, idx := b.bindSelf(e.X), b.bindSelf(e.Index)
	if x == nil || idx == nil || b.bareMethodSelect(b.scope, e) {
		return bad(e)
	}
	var t Type = Invalid
	b.checkVectored(e.X, e.Pos())
	b.selectOfExpression(e.X, e.Pos())
	if IsReal(x.Type()) {
		b.errorf(diag.CodeInvalidExpression, "6.12", e.Pos(), "a real value cannot be indexed")
	} else if _, assoc := Resolve(x.Type()).(*AssocArray); !assoc && IsReal(idx.Type()) {
		b.errorf(diag.CodeInvalidExpression, "11.5.1", e.Index.Pos(), "an index cannot be real")
	}
	switch xt := Resolve(x.Type()).(type) {
	case *PackedArray:
		t = xt.Elem
	case *UnpackedArray:
		t = xt.Elem
	case *DynamicArray:
		t = xt.Elem
	case *Queue:
		t = xt.Elem
	case *AssocArray:
		t = xt.Elem
		if xt.Index != nil && !unknownType(idx.Type()) {
			ix := Resolve(xt.Index)
			switch {
			case ix == String && IsIntegral(idx.Type()) && !LiteralString(e.Index):
				b.errorf(diag.CodeInvalidExpression, "7.8.2", e.Index.Pos(), "an array indexed by string takes a string index, not %s", idx.Type())
			case IsIntegral(ix) && Resolve(idx.Type()) == String:
				b.errorf(diag.CodeInvalidExpression, "7.8.4", e.Index.Pos(), "an array indexed by %s takes an integral index, not a string", xt.Index)
			}
		}
	case *Integral, *Enum, *Struct, *Union:
		if in, ok := xt.(*Integral); ok && !in.HasRange && (in.Base == BaseBit || in.Base == BaseLogic) {
			_, selected := x.(*BIndex)
			named := false
			if bn, ok := x.(*BName); ok && bn.Sym != nil {
				named = scalarDecl(bn.Sym)
			}
			if selected || named {
				b.errorf(diag.CodeInvalidExpression, "7.4.5, 11.5.1", e.Pos(), "a single bit has nothing to select")
			}
		}
		if IsIntegral(xt) {
			t = intT(1, false, IsFourState(xt))
		}
	default:
		if xt == String {
			t = NewIntegral(BaseByte)
		}
	}
	return &BIndex{exprInfo{t, e}, x, idx}
}

// checkVectored reports a bit-select or part-select of a net declared
// "vectored", which hides its bits (LRM 6.9.2).
func (b *binder) checkVectored(x ast.Expr, at ast.Position) {
	id, ok := x.(*ast.Ident)
	if !ok {
		return
	}
	if sym := b.scope.Lookup(id.Name).Symbol; sym != nil {
		if v, ok := sym.Decl.(*ast.Variable); ok && v.NetQualifier == "vectored" {
			b.errorf(diag.CodeInvalidExpression, "6.9.2", at, "%q is a vectored net and cannot be bit-selected or part-selected", id.Name)
		}
	}
}

func (b *binder) bindPartSelect(e *ast.RangeSelect) BoundExpr {
	x, l, r := b.bindSelf(e.X), b.bindSelf(e.Left), b.bindSelf(e.Right)
	if x == nil || l == nil || r == nil || b.bareMethodSelect(b.scope, e) {
		return bad(e)
	}
	var t Type = Invalid
	b.checkVectored(e.X, e.Pos())
	b.selectOfExpression(e.X, e.Pos())
	if IsReal(x.Type()) {
		b.errorf(diag.CodeInvalidExpression, "6.12", e.Pos(), "a real value cannot be part-selected")
	}
	// w is the number of elements selected: bits of a vector, at most
	// maxWidth, or elements of an unpacked array, at most maxElems (LRM
	// 11.5.1, 7.4.3).
	w := 0
	switch e.Kind {
	case ast.RangeColon:
		lv, ok1 := b.constInt(e.Left)
		rv, ok2 := b.constInt(e.Right)
		if ok1 && ok2 {
			w = int(abs64(lv-rv)) + 1
		}
	default:
		if n, ok := b.constInt(e.Right); ok && n > 0 {
			w = int(n)
		}
	}
	if w > 0 && w <= maxElems {
		switch xt := Resolve(x.Type()).(type) {
		case *PackedArray:
			// A slice of "logic [N-1:0][7:0]" is still an array of bytes, so
			// its width is the element count times the element width.
			if w <= maxWidth {
				t = &PackedArray{Elem: xt.Elem, Range: Range{Left: w - 1, Right: 0}}
			}
		case *UnpackedArray:
			t = &UnpackedArray{Elem: xt.Elem, Range: Range{Left: w - 1, Right: 0}}
		default:
			if IsIntegral(x.Type()) && w <= maxWidth {
				t = intT(w, false, IsFourState(x.Type()))
			}
		}
	}
	return &BPartSelect{exprInfo{t, e}, x, e.Kind, l, r}
}

func abs64(n int64) int64 {
	if n < 0 {
		return -n
	}
	return n
}

func (b *binder) bindUnary(e *ast.Unary) BoundExpr {
	x := b.bindSelf(e.X)
	if x == nil {
		return bad(e)
	}
	xt := x.Type()
	var t Type = Invalid
	switch e.Op {
	case "+", "-":
		if IsNumeric(xt) {
			t = xt
		}
	case "~":
		if IsIntegral(xt) {
			t = xt
		}
	case "!":
		t = intT(1, false, IsFourState(xt))
	case "&", "|", "^", "~&", "~|", "~^", "^~":
		if IsIntegral(xt) {
			t = intT(1, false, IsFourState(xt))
		}
	}
	if IsInvalid(t) && !IsInvalid(xt) && !isTypeParam(Resolve(xt)) {
		b.errorf(diag.CodeIncompatibleTypes, "11.3", e.Pos(), "operator %s does not apply to %s", e.Op, xt)
	}
	return &BUnary{exprInfo{t, e}, e.Op, x}
}

var (
	arithOps = map[string]bool{"+": true, "-": true, "*": true, "/": true, "%": true, "&": true, "|": true, "^": true, "~^": true, "^~": true}
	shiftOps = map[string]bool{"<<": true, ">>": true, "<<<": true, ">>>": true, "**": true}
	relOps   = map[string]bool{"<": true, "<=": true, ">": true, ">=": true, "==": true, "!=": true, "===": true, "!==": true, "==?": true, "!=?": true}
	logicOps = map[string]bool{"&&": true, "||": true, "->": true, "<->": true}
)

// unify is the type two operands are brought to (LRM 11.8.1): real if either
// is real, else integral with the larger width, signed only if both are.
func unify(a, b Type) Type {
	a, b = Resolve(a), Resolve(b)
	if IsInvalid(a) || IsInvalid(b) {
		return Invalid
	}
	if IsReal(a) || IsReal(b) {
		if IsNumeric(a) && IsNumeric(b) {
			ra, okA := a.(*Real)
			rb, okB := b.(*Real)
			if okA && okB && ra.Kind == KindShortreal && rb.Kind == KindShortreal {
				return typeShortr
			}
			return typeReal
		}
		return Invalid
	}
	if IsIntegral(a) && IsIntegral(b) {
		wa, _ := Bits(a)
		wb, _ := Bits(b)
		return intT(max(wa, wb), IsSigned(a) && IsSigned(b), IsFourState(a) || IsFourState(b))
	}
	if a == String && b == String {
		return String
	}
	return Invalid
}

// arithmeticResult keeps shortreal precision for arithmetic and conditional
// results with an integral operand (LRM 11.3.1, 11.4.11). Comparisons
// use unify directly because their result is always one bit (LRM 11.8.2).
func arithmeticResult(a, b Type) Type {
	u := unify(a, b)
	if u == typeReal && (Matches(a, typeShortr) && IsIntegral(b) || Matches(b, typeShortr) && IsIntegral(a)) {
		return typeShortr
	}
	return u
}

func (b *binder) bindBinary(e *ast.Binary) BoundExpr {
	var x, y BoundExpr
	switch {
	case equalityOps[e.Op] && needsTarget(e.Y) && !needsTarget(e.X):
		// "A !== '{1, 2}": the pattern has no type of its own and takes
		// the other operand's, as in an assignment (LRM 10.9).
		x = b.bindSelf(e.X)
		if x != nil {
			y = b.bindAssign(x.Type(), e.Y)
		}
	case equalityOps[e.Op] && needsTarget(e.X) && !needsTarget(e.Y):
		y = b.bindSelf(e.Y)
		if y != nil {
			x = b.bindAssign(y.Type(), e.X)
		}
	case logicOps[e.Op] && e.Op != "<->":
		x, y = b.bindSelf(e.X), b.bindOptional(e.Y)
	default:
		x, y = b.bindSelf(e.X), b.bindSelf(e.Y)
	}
	if x == nil || y == nil {
		return bad(e)
	}
	// Compared with a string, a string literal is one too (LRM 6.16).
	if relOps[e.Op] {
		switch {
		case Resolve(x.Type()) == String && LiteralString(e.Y):
			y = &BCast{exprInfo: exprInfo{String, e.Y}, X: y}
		case Resolve(y.Type()) == String && LiteralString(e.X):
			x = &BCast{exprInfo: exprInfo{String, e.X}, X: x}
		}
	}
	xt, yt := x.Type(), y.Type()
	n := &BBinary{exprInfo: exprInfo{Invalid, e}, Op: e.Op, X: x, Y: y, OperandType: Invalid, XSelf: xt, YSelf: yt}
	if _, ok := x.(*BTypeRef); ok && equalityOps[e.Op] {
		if _, ok := y.(*BTypeRef); ok {
			// "type(a) == type(b)": one bit, 1 if the two types match
			// (LRM 6.23, 6.22.1). It is a constant, so it picks a generate
			// branch.
			n.typ = intT(1, false, false)
			return n
		}
	}
	switch e.Op {
	case "==?", "!=?":
		if IsReal(xt) || IsReal(yt) {
			b.errorf(diag.CodeInvalidExpression, "11.4.6", e.Pos(), "operator %s does not take a real operand", e.Op)
		}
	case "%", "&", "|", "^", "~^", "^~", "<<", ">>", "<<<", ">>>", "&&&":
		if (IsReal(xt) || IsReal(yt)) && e.Op != "&&&" {
			b.errorf(diag.CodeInvalidExpression, "11.3.1", e.Pos(), "operator %s does not take a real operand", e.Op)
		}
	}
	switch {
	case e.Op == "**" && (IsReal(xt) || IsReal(yt)), arithOps[e.Op]:
		// Floating power follows the arithmetic result rules (LRM 11.3.1,
		// 11.4.3). Its exponent remains self-determined because propagate
		// stops at a floating context (LRM 11.8.2).
		u := arithmeticResult(xt, yt)
		// Even two-state operands can give an all-x quotient or remainder
		// when the divisor is zero (LRM 11.3.4, 11.4.3).
		if (e.Op == "/" || e.Op == "%") && IsIntegral(u) && !IsFourState(u) {
			u = intT(widthOf(u), IsSigned(u), true)
		}
		if u == String {
			u = Invalid // strings have no arithmetic
		}
		n.typ, n.OperandType = u, u
		propagate(x, u)
		propagate(y, u)
	case relOps[e.Op]:
		u := unify(xt, yt)
		n.OperandType = u
		four := IsFourState(xt) || IsFourState(yt)
		if equalityOps[e.Op] {
			// An aggregate with a four-state element can compare unknown.
			four = four || holdsFourState(xt, 0) || holdsFourState(yt, 0)
		}
		caseEquality := e.Op == "===" || e.Op == "!=="
		if caseEquality {
			four = false
		}
		n.typ = intT(1, false, four)
		if IsInvalid(u) && (e.Op == "==" || e.Op == "!=" || e.Op == "===" || e.Op == "!==") && comparableOperands(xt, yt) {
			u = xt // handles, strings, enums of one type: compared as they are
			n.OperandType = u
		}
		propagate(x, u)
		propagate(y, u)
		// A type parameter's type is not known here (see isTypeParam).
		realCase := caseEquality && (IsReal(xt) || IsReal(yt))
		if (IsInvalid(u) || realCase) && !unknownType(xt) && !unknownType(yt) && !b.openClass(xt) && !b.openClass(yt) &&
			!isTypeParam(Resolve(xt)) && !isTypeParam(Resolve(yt)) {
			// Table 11-1 excludes floating operands only from case
			// equality among the four equality operators (LRM 11.3).
			if realCase {
				if (b.env == nil || b.undecided()) && b.caseTypeMayChange(e) {
					return n
				}
				b.errorf(diag.CodeInvalidExpression, "11.3", e.Pos(), "operator %s does not take a real operand", e.Op)
			} else {
				b.errorf(diag.CodeIncompatibleTypes, "11.4.5", e.Pos(), "cannot compare %s with %s", xt, yt)
			}
		}
		return n
	case shiftOps[e.Op]:
		if IsNumeric(xt) && IsNumeric(yt) {
			// An unknown shift count or exponent gives all x. Even a
			// two-state signed exponent can do so for zero raised to a
			// negative power (LRM 11.3.4, 11.4.3, 11.4.10). Only the left
			// operand supplies width and sign and receives context (LRM 11.8.2).
			canGiveX := IsFourState(yt) || e.Op == "**" && IsSigned(yt)
			if IsIntegral(xt) && canGiveX && !IsFourState(xt) {
				xt = intT(widthOf(xt), IsSigned(xt), true)
				propagate(x, xt)
			}
			n.typ = xt
			n.OperandType = xt
		}
	case logicOps[e.Op]:
		n.typ = intT(1, false, IsFourState(xt) || IsFourState(yt))
		return n
	default:
		return n
	}
	// A type parameter's type is not known where a class's types are named
	// from outside it, "C #(shortint)::value_t" (see isTypeParam).
	if IsInvalid(n.typ) && !IsInvalid(xt) && !IsInvalid(yt) && !isTypeParam(Resolve(xt)) && !isTypeParam(Resolve(yt)) {
		b.errorf(diag.CodeIncompatibleTypes, "11.3", e.Pos(), "operator %s does not apply to %s and %s", e.Op, xt, yt)
	}
	return n
}

// An untyped parameter takes its type from its final value (LRM 6.20.2).
// Follow localparams too, so a default alone cannot rule out case equality
// before the instance supplies its overrides.
func (b *binder) caseTypeMayChange(e *ast.Binary) bool {
	w := dependWalk{m: b.m, from: b.scope, seen: map[*Symbol]bool{}, final: true}
	w.walk(b.scope, e)
	w.run()
	for _, sym := range w.params {
		if p, ok := sym.Decl.(*ast.Parameter); ok && p.Type.Name == "" && len(p.Type.PackedDims) == 0 {
			return true
		}
	}
	return false
}

// equalityOps are the operators that compare two values for (in)equality,
// whole aggregates included (LRM 7.4.3, 11.2.2).
var equalityOps = map[string]bool{"==": true, "!=": true, "===": true, "!==": true}

// holdsFourState reports whether an unpacked array or struct has a four-state
// value somewhere in it.
func holdsFourState(t Type, depth int) bool {
	var memo typeMemo[Type, bool]
	return holdsFourStateIn(t, depth, &memo)
}

func holdsFourStateIn(t Type, depth int, memo *typeMemo[Type, bool]) bool {
	if depth > maxDepth {
		memo.cuts++
		return false
	}
	switch t := Resolve(t).(type) {
	case *UnpackedArray:
		return holdsFourStateIn(t.Elem, depth+1, memo)
	case *DynamicArray:
		return holdsFourStateIn(t.Elem, depth+1, memo)
	case *Queue:
		return holdsFourStateIn(t.Elem, depth+1, memo)
	case *Struct:
		if !t.Packed {
			cuts := memo.cuts
			if r, ok := memo.getAt(t, depth); ok {
				return r
			}
			for _, m := range t.Members {
				if holdsFourStateIn(m.Type, depth+1, memo) {
					return memo.put(t, true)
				}
			}
			return memo.putAt(t, false, depth, cuts)
		}
	}
	return IsFourState(t)
}

// comparableOperands reports whether two non-numeric operands can be compared
// with == because they have the same type: class handles, strings, events.
func comparableOperands(a, b Type) bool {
	a, b = Resolve(a), Resolve(b)
	if a == Null || b == Null {
		return true
	}
	if isAggregate(a) && isAggregate(b) {
		return Equivalent(a, b) // LRM 11.2.2: the ranges may differ
	}
	if ac, ok := a.(*Class); ok {
		// Handles compare when one is assignment compatible with the other
		// (LRM 8.4, 11.4.5).
		if bc, ok := b.(*Class); ok {
			return ac.DerivesFrom(bc) || bc.DerivesFrom(ac)
		}
	}
	return Matches(a, b) || (a == String && b == String)
}

// condClass is the type of a conditional whose branches are handles of tc and
// fc (LRM 11.4.11): the one the other is assignment compatible with, or else
// the closest class both derive from; nil if there is none.
func condClass(t, f Type, tc, fc *Class) Type {
	switch {
	case tc.DerivesFrom(fc):
		return f
	case fc.DerivesFrom(tc):
		return t
	}
	for a := tc.Super; a != nil; a = a.Super {
		if fc.DerivesFrom(a) {
			return a
		}
	}
	return nil
}

// isAggregate reports whether t is an unpacked array or unpacked struct, which
// compares as a whole with another of an equivalent type (LRM 11.2.2).
func isAggregate(t Type) bool {
	switch t := Resolve(t).(type) {
	case *UnpackedArray, *DynamicArray, *Queue, *AssocArray:
		return true
	case *Struct:
		return !t.Packed
	}
	return false
}

// BadComparison reports whether e compares aggregates that may not be compared:
// they are not of equivalent type (LRM 11.2.2).
func BadComparison(e BoundExpr) bool {
	n, ok := e.(*BBinary)
	if !ok || !equalityOps[n.Op] {
		return false
	}
	x, y := n.X.Type(), n.Y.Type()
	return isAggregate(x) && isAggregate(y) && !comparableOperands(x, y)
}

// bindStreaming binds a streaming concatenation whose operands are plain
// integral values and whose slice size is a number or a built-in type (LRM
// 11.4.14); any other form is left unbound, as it has no type of its own.
func (b *binder) bindStreaming(e *ast.Streaming) BoundExpr {
	n := &BStream{exprInfo: exprInfo{Invalid, e}, Left: e.Op == "<<", Slice: 1}
	switch s := e.SliceSize.(type) {
	case nil:
	case *ast.Literal:
		w, ok := b.constInt(s)
		if ok && w < 1 {
			b.errorf(diag.CodeInvalidExpression, "11.4.14.2", s.Pos(), "the slice size of a streaming operator is positive")
		}
		if !ok || w < 1 || w > maxWidth {
			return bad(e)
		}
		n.Slice = int(w)
	case *ast.TypeExpr:
		w, ok := Bits(b.resolveType(&s.Type))
		if !ok || w < 1 {
			return bad(e)
		}
		n.Slice = w
	default:
		if b.nonConstName(e.SliceSize) {
			b.errorf(diag.CodeInvalidExpression, "11.4.14.2", e.SliceSize.Pos(), "the slice size of a streaming operator is constant")
		}
		return bad(e)
	}
	for _, el := range e.Elems {
		if _, ok := el.(*ast.WithRange); ok {
			return bad(e)
		}
		x := b.bindSelf(el)
		if x != nil && IsReal(x.Type()) {
			b.errorf(diag.CodeInvalidExpression, "11.4.14", el.Pos(), "a real value cannot be streamed")
		}
		if x == nil || !IsIntegral(x.Type()) {
			return bad(e)
		}
		n.Elems = append(n.Elems, x)
	}
	return n
}

// bindOptional is bindSelf for an operand of "&&", "||", "->" or "?:" that is
// not evaluated if the others decide the value (LRM 11.3.5). A specialization
// it names that never ends is then no fault (see specChain.unsure): "(N >= 0)
// ? $bits(C#(N)::A) : 0" is written for an N below 0 too.
func (b *binder) bindOptional(e ast.Expr) BoundExpr {
	b.optional++
	defer func() { b.optional-- }()
	return b.bindSelf(e)
}

func (b *binder) bindCond(e *ast.Conditional) BoundExpr {
	var c, t, f BoundExpr
	if s, ok := b.m.ScopeOf(e); ok {
		// The variables of a "matches" condition are seen by its guards and
		// the true branch, not by the false one (LRM 12.6.3).
		b.withScope(s, func() { c, t = b.bindSelf(e.Cond), b.bindOptional(e.Then) })
		f = b.bindOptional(e.Else)
	} else {
		c, t, f = b.bindSelf(e.Cond), b.bindOptional(e.Then), b.bindOptional(e.Else)
	}
	if c == nil || t == nil || f == nil {
		return bad(e)
	}
	u := arithmeticResult(t.Type(), f.Type())
	if _, ok := Resolve(t.Type()).(*Enum); ok && Matches(t.Type(), f.Type()) {
		u = t.Type() // both branches are the same enum: the result is that enum (LRM 6.19.3)
	} else if IsFourState(c.Type()) && IsIntegral(u) && !IsFourState(u) {
		// An ambiguous predicate can introduce x bits even when both
		// branches are two-state (LRM 11.4.11, Table 11-20).
		u = intT(widthOf(u), IsSigned(u), true)
	}
	tt, ft := Resolve(t.Type()), Resolve(f.Type())
	tc, tok := tt.(*Class)
	fc, fok := ft.(*Class)
	switch {
	case !IsInvalid(u):
	case tok && fok:
		if c := condClass(t.Type(), f.Type(), tc, fc); c != nil {
			u = c
		}
	case tt == String && LiteralString(e.Else), ft == String && LiteralString(e.Then):
		// A string literal beside a string is a string (LRM 6.16), as in an
		// assignment to one; slang takes it so.
		u = String
	case comparableOperands(t.Type(), f.Type()):
		u = t.Type()
		if tt == Null {
			u = f.Type()
		}
	}
	if IsInvalid(u) && !unknownType(t.Type()) && !unknownType(f.Type()) && !isTypeParam(tt) && !isTypeParam(ft) &&
		!b.openClass(tt) && !b.openClass(ft) {
		b.errorf(diag.CodeIncompatibleTypes, "11.4.11", e.Pos(), "the branches of ?: have types %s and %s", t.Type(), f.Type())
	}
	propagate(t, u)
	propagate(f, u)
	return &BCond{exprInfo{u, e}, c, t, f}
}

func (b *binder) bindList(list []ast.Expr) ([]BoundExpr, bool) {
	out := make([]BoundExpr, 0, len(list))
	ok := true
	for _, x := range list {
		be := b.bindSelf(x)
		if be == nil {
			ok = false
			continue
		}
		out = append(out, be)
	}
	return out, ok
}

// joined is what the operands in a pair of braces are together, worked out once,
// when they are bound (see binder.join). The type of a concatenation or
// replication, the checks on it and its evaluation all follow from it.
type joined struct {
	// str says that an operand has type string, so that the whole has (LRM
	// 11.4.12.2); literals that all operands are string literals, or made of
	// them alone, which are a vector until they meet a string (LRM Table 6-9).
	str, literals bool
	// empty says that there are no bits or characters, as every operand is a
	// replication of zero, or the multiplier is.
	empty bool
	// bad marks a replication of zero that is a vector and has no operand of a
	// positive size beside it (LRM 11.4.12.1), here or further in.
	bad bool
	// unknown says that the type of an operand is not known, or is that of a
	// type parameter, so that it may be a string.
	unknown bool
}

// stringy reports operands whose replication is one of strings, which may have
// a multiplier that is zero, for the empty string, or not constant (LRM Table
// 6-9).
func (j joined) stringy() bool { return j.str || j.literals }

// joinedOf is what el is as an operand of braces.
func joinedOf(el BoundExpr) joined {
	switch n := el.(type) {
	case *BConcat:
		return n.joined
	case *BReplicate:
		return n.joined
	}
	t := Resolve(el.Type())
	if t == String {
		return joined{str: true}
	}
	src, ok := el.Source().(ast.Expr)
	return joined{literals: ok && LiteralString(src), unknown: IsInvalid(t) || isTypeParam(t)}
}

// ignored reports an operand of braces that adds nothing to them: a replication
// of zero (LRM 11.4.12.1), or what is made of such alone.
func ignored(el BoundExpr) bool { return joinedOf(el).empty }

// bindBraces binds the operands in a pair of braces.
func (b *binder) bindBraces(list []ast.Expr) []BoundExpr {
	for _, el := range list {
		if r, ok := unparen(el).(*ast.Replicate); ok {
			if b.operands == nil {
				b.operands = map[*ast.Replicate]bool{}
			}
			b.operands[r] = true
		}
	}
	elems, _ := b.bindList(list)
	return elems
}

// join classifies the operands in a pair of braces, and gives the type of their
// concatenation: a string if any is one or all are empty strings, else an
// unsigned vector as wide as they are together. It may be wider than any value
// if it is made of bytes, as it may be text (see wideConst).
func (b *binder) join(elems []BoundExpr) (joined, Type) {
	all := joined{literals: len(elems) > 0, empty: len(elems) > 0}
	var zero BoundExpr // the first replication of zero that is a vector
	total, four, bytes, typed := 0, false, true, true
	for _, el := range elems {
		o := joinedOf(el)
		all.str = all.str || o.str
		all.literals = all.literals && o.literals
		all.empty = all.empty && o.empty
		all.bad = all.bad || o.bad
		all.unknown = all.unknown || o.unknown
		if o.empty {
			if zero == nil && !o.stringy() {
				zero = el
			}
			continue // whatever is in it, it is ignored beside other operands
		}
		t := Resolve(el.Type())
		w, ok := Bits(t)
		if !ok || !IsIntegral(t) {
			typed = false
			continue
		}
		total += w
		four = four || IsFourState(t)
		bytes = bytes && w%8 == 0
		if total > maxWidth && !bytes || total > maxBitCount {
			total, typed = 0, false
		}
	}
	switch {
	case all.bad:
		all.empty = false // reported, where it is
		return all, Invalid
	case all.unknown && all.empty:
		return all, Invalid
	case all.empty && zero != nil:
		all.bad, all.empty = true, false
		b.lonelyZero(zero, false)
		return all, Invalid
	case all.str || all.empty:
		return all, String
	case !typed || total == 0:
		return all, Invalid
	}
	return all, intT(total, false, four)
}

// lonelyZero reports el, a replication of zero that is a vector with no operand
// of a positive size beside it. When it is bound that is known only of a
// multiplier made of literals. One that names a parameter is judged for the
// value in each instance, when it is evaluated: in the same words, as the first
// is evaluated too.
func (b *binder) lonelyZero(el BoundExpr, evaluated bool) {
	n, ok := el.(*BReplicate)
	if !ok {
		return
	}
	if e, ok := n.src.(*ast.Replicate); ok && (evaluated || literalOnly(e.Count)) {
		b.errorf(diag.CodeInvalidExpression, "11.4.12.1", e.Pos(), "a replication of zero is only allowed inside a larger concatenation")
	}
}

func (b *binder) bindConcat(e *ast.Concat) BoundExpr {
	elems := b.bindBraces(e.Elems)
	for i, el := range elems {
		// A real, a handle or null is no operand of a concatenation (LRM 11.4.12).
		switch t := Resolve(el.Type()); {
		case IsInvalid(t) || isTypeParam(t):
		case IsReal(t) || t == Null || t == Chandle || t == Event || isClass(t):
			if _, isType := el.(*BTypeRef); !isType && i < len(e.Elems) {
				b.errorf(diag.CodeIncompatibleTypes, "11.4.12", e.Elems[i].Pos(), "%s is no operand of a concatenation", el.Type())
			}
		}
	}
	all, t := b.join(elems)
	return &BConcat{exprInfo{t, e}, elems, all}
}

// bindArrayConcat binds the items of an unpacked array concatenation (LRM
// 10.10): each has its own type and is one element of target, or an array of
// them.
func (b *binder) bindArrayConcat(target Type, e *ast.Concat) BoundExpr {
	var elem Type
	switch t := Resolve(target).(type) {
	case *UnpackedArray:
		elem = t.Elem
	case *DynamicArray:
		elem = t.Elem
	case *Queue:
		elem = t.Elem
	}
	n := &BArrayConcat{exprInfo: exprInfo{Invalid, e}}
	ok := !IsInvalid(elem)
	count, counted := 0, true // the elements, where that is already known
	for _, item := range e.Elems {
		x := unparen(item)
		if p, isPattern := x.(*ast.AssignPattern); isPattern && p.Type == nil {
			b.errorf(diag.CodeIncompatibleTypes, "10.10", item.Pos(), "an assignment pattern has no type of its own in an array concatenation")
			ok = false
			continue
		}
		be := b.bindSelf(item)
		if be == nil {
			be = bad(item)
		}
		t := be.Type()
		spread := false
		switch {
		case IsInvalid(t) || IsInvalid(elem):
			ok = false
		case Resolve(t) == Null && Assignment(elem, t) != Assignable:
			b.errorf(diag.CodeIncompatibleTypes, "10.10", item.Pos(), "null cannot be an element of %s", target)
			ok = false
		case AssignmentOf(elem, item, t) == Assignable:
			count++
		case isSequence(Resolve(t)) && Assignment(elem, elemOf(Resolve(t))) == Assignable:
			spread = true
			if ua, fixed := Resolve(t).(*UnpackedArray); fixed && !ua.Range.open() {
				count += ua.Range.Size()
			} else {
				counted = false
			}
		default:
			b.errorf(diag.CodeIncompatibleTypes, "10.10", item.Pos(), "%s is neither an element of %s nor an array of them", t, target)
			ok = false
		}
		n.Elems = append(n.Elems, be)
		n.Spread = append(n.Spread, spread)
	}
	if ua, fixed := Resolve(target).(*UnpackedArray); ok && fixed && counted && !ua.Range.open() && count != ua.Range.Size() {
		b.errorf(diag.CodeIncompatibleTypes, "10.10", e.Pos(), "the concatenation has %d elements for %d", count, ua.Range.Size())
		ok = false
	}
	if ok {
		n.typ = target
	}
	return n
}

func (b *binder) bindReplicate(e *ast.Replicate) BoundExpr {
	n := &BReplicate{exprInfo: exprInfo{Invalid, e}}
	var one Type
	if e.Pattern {
		n.Elems, _ = b.bindList(e.Elems)
	} else {
		n.Elems = b.bindBraces(e.Elems)
	}
	n.Count = b.bindSelf(e.Count)
	n.joined, one = b.join(n.Elems)
	if !e.Pattern {
		if b.nonConstName(e.Count) && !n.stringy() {
			b.errorf(diag.CodeInvalidExpression, "11.4.12.1", e.Count.Pos(), "a replication count is a constant expression")
		}
		if lit, ok := e.Count.(*ast.Literal); ok && strings.ContainsAny(strings.ToLower(lit.Text), "xz") {
			b.errorf(diag.CodeInvalidExpression, "11.4.12.1", e.Count.Pos(), "a replication count cannot be x or z")
		}
		if literalOnly(e.Count) {
			if cnt, ok := b.constInt(e.Count); ok && cnt < 0 {
				b.errorf(diag.CodeInvalidExpression, "11.4.12.1", e.Count.Pos(), "a replication count is not negative")
			}
		}
	}
	if n.stringy() && varyingCount(n.Count) {
		// Only a string may have a count that is not constant (LRM
		// 11.4.12.2): "r = {i{"Hi"}}" is invalid for a vector r (LRM 6.16).
		// What the count is now, in a constant function that is running, says
		// nothing of the next time.
		n.typ, n.str, n.empty = String, true, false
		return n
	}
	if one == String {
		n.typ = String // whatever the count is
	}
	cnt, ok := b.constInt(e.Count)
	if !ok || cnt < 0 {
		return n
	}
	n.Zero = cnt == 0
	if n.Zero && !n.bad {
		n.empty = true
		switch {
		case e.Pattern:
		case n.stringy():
			n.typ = String // the empty string, of literals too (LRM Table 6-9)
		case !n.unknown && !b.operands[e]:
			b.lonelyZero(n, false)
		}
	}
	if w, ok := Bits(one); ok && cnt >= 1 && one != String {
		if cnt <= int64(maxWidth/w) || w%8 == 0 && cnt <= int64(maxBitCount/w) {
			n.typ = intT(int(cnt)*w, false, IsFourState(one))
		} else {
			n.over = w%8 == 0
		}
	}
	return n
}

// varyingCount reports whether the bound replication count reads what can never
// be part of a constant expression (LRM 11.2.1): a variable, a "const" one too
// (LRM 6.20.6), a net, a port, an argument, or a system function like $urandom.
// What only may vary, like a parameter of an interface behind a port, does not
// count, nor what a method gives, unless it is known to depend on the value of
// what it is called on: "e.num()" is constant for a variable e.
func varyingCount(count BoundExpr) bool {
	varies := false
	WalkBound(count, func(be BoundExpr) bool {
		switch n := be.(type) {
		case *BName:
			if n.Sym != nil && !n.mayInherit && neverConstant(n.Sym) {
				if _, ifc := Resolve(n.typ).(*VirtualInterface); !ifc && !IsInvalid(n.typ) {
					varies = true
				}
			}
		case *BMember:
			// Through an interface port, whose own name is left out above.
			varies = varies || n.Sym != nil && neverConstant(n.Sym)
		case *BCall:
			if typeQueries[n.Name] || n.With != nil || n.Method != "" && !readsReceiver(n) {
				return false
			}
			varies = varies || varyingFunctions[n.Name]
		}
		return !varies
	})
	return varies
}

// readsReceiver reports a built-in method whose result depends on the value it
// is called on: those of a string (LRM 6.16) and "next", "prev" and "name" of an
// enum (LRM 6.19.5).
func readsReceiver(n *BCall) bool {
	if n.Recv == nil {
		return false
	}
	switch t := Resolve(n.Recv.Type()).(type) {
	case *Enum:
		return n.Method == "next" || n.Method == "prev" || n.Method == "name"
	default:
		return t == String
	}
}

// tooManyBits reports whether be has no type because a replication in it is
// larger than any type of this tool, which evaluating it reports.
func tooManyBits(be BoundExpr) bool {
	switch n := be.(type) {
	case *BReplicate:
		return n.over
	case *BConcat:
		return IsInvalid(n.typ) && slices.ContainsFunc(n.Elems, tooManyBits)
	}
	return false
}

// bindCast binds a cast. Its value is the one a variable of the casting type
// would hold after being assigned the operand (LRM 6.24.1), so the operand is
// bound on its own and then widened as the right side of an assignment is. A
// cast to a signing assigns to as many bits as the operand has, and widens
// nothing. The cast is self-determined towards what is around it.
func (b *binder) bindCast(e *ast.Cast) BoundExpr {
	x := b.bindSelf(e.X)
	if x == nil {
		return bad(e)
	}
	n := &BCast{exprInfo: exprInfo{Invalid, e}, X: x}
	switch t := e.Type.(type) {
	case *ast.Literal:
		n.Kind = CastSize
		if w, ok := b.constInt(t); IsIntegral(x.Type()) {
			sizeCast(n, w, ok)
		}
		return n
	case *ast.Paren, *ast.Binary, *ast.Ident, *ast.ScopedName, *ast.MemberSelect, *ast.Call:
		// A size may be any constant expression, "cfg.W'(x)" and
		// "$clog2(N)'(x)" among them (LRM 6.24.1).
		if id, ok := t.(*ast.Ident); ok && (id.Name == "signed" || id.Name == "unsigned") {
			return b.signCast(n, id.Name == "signed")
		}
		if b.scope.ClassifyName(t) == NameType {
			n.typ = b.typeFromName(t)
		} else if w, ok := b.constInt(t); IsIntegral(x.Type()) {
			sizeCast(n, w, ok) // "N'(x)" with a constant expression N
			return n
		}
	case *ast.TypeExpr:
		if t.Type.Name == "" && len(t.Type.PackedDims) == 0 && (t.Type.Signed || t.Type.Unsigned) {
			return b.signCast(n, t.Type.Signed)
		}
		if t.Type.Name == "const" && len(t.Type.PackedDims) == 0 {
			n.typ = x.Type() // const'(x) keeps x's type and makes it a constant (LRM 6.24.1)
			return n
		}
		n.typ = b.resolveType(&t.Type)
	case *ast.TypeOrExpr:
		if b.scope.ClassifyName(t) != NameType {
			// "W'(x)" with W a parameter: a size, not a type (LRM 6.24.1).
			if w, ok := b.constInt(t.X); ok && w >= 1 && w <= maxWidth {
				if IsIntegral(x.Type()) {
					sizeCast(n, w, true)
					return n
				}
				if unknownType(x.Type()) {
					return n // what is cast is not known, which is reported where it is
				}
				b.errorf(diag.CodeIncompatibleTypes, "6.24.1", e.Pos(), "a size cast needs an integral operand, not %s", x.Type())
				return n
			}
		}
		n.typ = b.typeFromName(t.X)
	case *ast.TypeRef:
		// "type(v)'(x)": a type reference is used like a type name in a cast
		// (LRM 6.23).
		tr, ok := b.bindSelf(t).(*BTypeRef)
		if !ok {
			return n
		}
		n.typ = tr.T
	default:
		return n
	}
	// void'(f()) throws a value away, of any type (LRM 13.4.1).
	if !IsInvalid(n.typ) && !IsInvalid(x.Type()) && Resolve(n.typ) != Void && !Castable(n.typ, x.Type()) && !b.classCast(n.typ, x) {
		b.errorf(diag.CodeIncompatibleTypes, "6.24.1", e.Pos(), "cannot cast %s to %s", x.Type(), n.typ)
	}
	if _, known := Bits(n.typ); unknownType(n.typ) || isTypeParam(Resolve(n.typ)) || IsIntegral(n.typ) && !known {
		n.unsure = true
		return n
	}
	widenTo(n.typ, x)
	return n
}

// sizeCast makes n a cast of its operand, which is integral, to w bits: an
// assignment to a packed array of so many, signed and 2-state if the operand is
// (LRM 6.24.1). known is false if w is not known. A size that is not known, is
// none, or is past maxWidth leaves n without a type.
func sizeCast(n *BCast, w int64, known bool) {
	xt := n.X.Type()
	switch {
	case !known:
		n.unsure = true
	case w > maxWidth:
		n.over = takesWidth(n.X)
	case w >= 1:
		n.Kind = CastSize
		n.typ = intT(int(w), IsSigned(xt), IsFourState(xt))
		widenTo(n.typ, n.X)
	}
}

// takesWidth reports whether the value of be, which is integral, may be another
// in the width of what it is assigned to (see propagate) than in its own. It
// asks about the width alone: be keeps its own signedness, as the right side of
// an assignment does (LRM 10.7). Where an operand beside be can make it unsigned
// ask takesSign too.
func takesWidth(be BoundExpr) bool {
	switch n := be.(type) {
	case *BLiteral:
		return n.Kind == ast.LitUnbasedUnsized
	case *BUnary:
		return n.Op == "-" || n.Op == "~" || n.Op == "+" && takesWidth(n.X)
	case *BBinary:
		switch n.Op {
		case "&", "|", "^": // of extended operands is the extended result
			return takesWidth(n.X) || takesWidth(n.Y)
		}
		return arithOps[n.Op] || shiftOps[n.Op]
	case *BCond:
		return takesWidth(n.Then) || takesWidth(n.Else)
	}
	return false
}

// takesSign reports whether the value of be, which is signed and takesWidth does
// not hold for, may be another beside an unsigned operand: be is then unsigned,
// and so an operand in it that is narrower is extended with zeros and not with
// its sign (LRM 11.8.1, 11.8.2). "4'shf | 8'sh00" is 8'hff, but 8'h0f beside
// 8'h0f. If be is not signed those operands are extended with zeros already.
func takesSign(be BoundExpr) bool {
	if !IsSigned(be.Type()) {
		return false
	}
	of := func(x BoundExpr) bool { return widthOf(x.Type()) < widthOf(be.Type()) || takesSign(x) }
	switch n := be.(type) {
	case *BUnary:
		return n.Op == "+" && of(n.X)
	case *BBinary:
		switch n.Op {
		case "&", "|", "^":
			return of(n.X) || of(n.Y)
		}
	case *BCond:
		return of(n.Then) || of(n.Else)
	}
	return false
}

// classCast reports whether x is a class handle that converts to dst as a bit
// stream.
func (b *binder) classCast(dst Type, x BoundExpr) bool {
	cl, ok := Resolve(x.Type()).(*Class)
	if !ok {
		return false
	}
	if _, isClass := Resolve(dst).(*Class); isClass {
		return false
	}
	_, this := x.(*BThis)
	return b.classStreamCast(dst, cl, this)
}

func (b *binder) signCast(n *BCast, signed bool) BoundExpr {
	n.Kind = CastSign
	if xt := n.X.Type(); IsIntegral(xt) {
		w, _ := Bits(xt)
		n.typ = intT(w, signed, IsFourState(xt))
	}
	return n
}

func (b *binder) bindInside(e *ast.Inside) BoundExpr {
	x := b.bindSelf(e.X)
	if x == nil {
		return bad(e)
	}
	if len(e.Ranges) == 0 {
		b.errorf(diag.CodeInvalidExpression, "11.4.13", e.Pos(), "an inside set has at least one value")
	}
	n := &BInside{exprInfo: exprInfo{intT(1, false, true), e}, X: x}
	for _, r := range e.Ranges {
		if vr, ok := r.(*ast.ValueRange); ok {
			if vr.Tolerance != "" {
				return bad(e) // a tolerance range is not evaluated: better unknown than wrong
			}
			lo, hi := b.bindSelf(vr.Lo), b.bindSelf(vr.Hi)
			if lo != nil && hi != nil {
				n.Ranges = append(n.Ranges, &BRange{exprInfo{Invalid, r}, lo, hi})
			}
			continue
		}
		if be := b.bindSelf(r); be != nil {
			n.Ranges = append(n.Ranges, be)
		}
	}
	n.types = setTypes(x, n.Ranges)
	n.left, n.several = leftIn(x, n.types)
	return n
}

// ---- width and sign propagation (LRM 11.8) ----

// propagate applies a context type t to a context-determined operand: the
// operators that take their type from the surrounding expression pass it on to
// their own context-determined operands. Everything else (names, literals of
// fixed size, selects, concatenations, calls, comparisons) keeps its own type
// and is converted at the use. Real contexts do not change integral operands.
//
// A node is bound with its operands already given its own type, so when t
// leaves the node's width, signedness and four-state-ness as they are, nothing
// below it changes either and the descent stops. Without that, a chain of n
// operators ("a + b + c + ...") walked its whole subtree at every level: n^2
// (LRM 11.6.1 gives the rule, 11.8 the types).
func propagate(n BoundExpr, t Type) {
	if IsInvalid(t) || !IsIntegral(t) {
		return
	}
	// setType gives the node the context's width and signedness. ok is false
	// for a node that is not integral; changed is false when the node already
	// had that shape, so its operands have it too.
	setType := func(info *exprInfo) (ok, changed bool) {
		if IsInvalid(info.typ) || !IsIntegral(info.typ) {
			return false, false
		}
		w, signed, four := widthOf(t), IsSigned(t), IsFourState(info.typ) || IsFourState(t)
		changed = widthOf(info.typ) != w || IsSigned(info.typ) != signed || IsFourState(info.typ) != four
		info.typ = intT(w, signed, four)
		return true, changed
	}
	switch n := n.(type) {
	case *BLiteral:
		if n.Kind == ast.LitUnbasedUnsized {
			setType(&n.exprInfo)
		}
	case *BUnary:
		if n.Op == "+" || n.Op == "-" || n.Op == "~" {
			if ok, changed := setType(&n.exprInfo); ok && changed {
				propagate(n.X, n.typ)
			}
		}
	case *BBinary:
		switch {
		case arithOps[n.Op]:
			if ok, changed := setType(&n.exprInfo); ok {
				n.OperandType = n.typ
				if changed {
					propagate(n.X, n.typ)
					propagate(n.Y, n.typ)
				}
			}
		case shiftOps[n.Op]:
			if ok, changed := setType(&n.exprInfo); ok {
				n.OperandType = n.typ
				if changed {
					propagate(n.X, n.typ)
				}
			}
		}
	case *BCond:
		if ok, changed := setType(&n.exprInfo); ok && changed {
			propagate(n.Then, n.typ)
			propagate(n.Else, n.typ)
		}
	}
}

func widthOf(t Type) int { w, _ := Bits(t); return w }

// bindTagged binds "tagged Member [X]" against the tagged union it is
// assigned to (LRM 7.3.2, 11.9).
func (b *binder) bindTagged(target Type, e *ast.Tagged) BoundExpr {
	u, ok := Resolve(target).(*Union)
	if !ok || !u.Tagged {
		if !IsInvalid(target) {
			b.errorf(diag.CodeIncompatibleTypes, "11.9", e.Pos(), "a tagged expression needs a tagged union, not %s", target)
		}
		return bad(e)
	}
	for i, m := range u.Members {
		if !ident.Same(m.Name, e.Member) {
			continue
		}
		n := &BTagged{exprInfo: exprInfo{target, e}, Member: i}
		switch {
		case m.Type == Void && e.X != nil:
			b.errorf(diag.CodeIncompatibleTypes, "11.9", e.Pos(), "member %s of %s is void and takes no value", m.Name, target)
			return bad(e)
		case m.Type != Void && e.X == nil:
			b.errorf(diag.CodeIncompatibleTypes, "11.9", e.Pos(), "member %s of %s needs a value", m.Name, target)
			return bad(e)
		case e.X != nil:
			n.X = b.bindAssign(m.Type, e.X)
		}
		return n
	}
	b.errorf(diag.CodeIncompatibleTypes, "11.9", e.Pos(), "%s has no member %s", target, e.Member)
	return bad(e)
}

// wholeValue reports whether a default pattern value is a whole struct or
// array (a pattern, or a value of an unpacked aggregate type), rather than a
// value for the leaves of one.
func (b *binder) wholeValue(v ast.Expr) bool {
	if _, ok := v.(*ast.AssignPattern); ok {
		return true
	}
	return isUnpackedAggregate(b.bindSelf(v).Type())
}

// defaultPattern is "'{default: v}", made once per v so that its bound form
// can be cached like any other expression.
func (b *binder) defaultPattern(v ast.Expr) ast.Expr {
	m := b.m
	m.madeMu.Lock()
	defer m.madeMu.Unlock()
	if m.defaultPats == nil {
		m.defaultPats = map[ast.Expr]ast.Expr{}
	}
	if p, ok := m.defaultPats[v]; ok {
		return p
	}
	item := &ast.PatternItem{IsDefault: true, Value: v}
	item.SetPos(v.Pos())
	p := &ast.AssignPattern{Items: []ast.Expr{item}}
	p.SetPos(v.Pos())
	m.defaultPats[v] = p
	return p
}

// bindAssocPattern binds "'{k: v, ...}" for an associative array (LRM
// 10.9.2): each key against the index type, each value against the element
// type. Anything else ("default:", positional items, a "[*]" array) is left
// unmodelled.
func (b *binder) bindAssocPattern(aa *AssocArray, p *ast.AssignPattern, n *BAssignPattern) BoundExpr {
	for _, it := range p.Items {
		if pi, ok := it.(*ast.PatternItem); !ok || (!pi.IsDefault && pi.Key == nil) {
			b.errorf(diag.CodeIncompatibleTypes, "7.9.11", it.Pos(), "an associative array literal gives index:value pairs")
			return n
		}
	}
	if aa.Index == nil {
		return n
	}
	for _, it := range p.Items {
		pi, ok := it.(*ast.PatternItem)
		if !ok || pi.IsDefault || pi.Key == nil {
			return n
		}
		n.Keys = append(n.Keys, b.bindAssign(aa.Index, pi.Key))
		n.Items = append(n.Items, b.bindAssign(aa.Elem, pi.Value))
		n.ElemTypes = append(n.ElemTypes, aa.Elem)
	}
	n.typ = aa
	return n
}

// bindPattern binds an assignment pattern against the type it is assigned to
// (LRM 10.9.1): the items of an unpacked array or the members of an unpacked
// struct, matched up by position, by member name or by "default".
func (b *binder) bindPattern(target Type, p *ast.AssignPattern) BoundExpr {
	t := Resolve(target)
	if p.Type != nil {
		t = Resolve(b.typeFromName(p.Type))
	}
	n := &BAssignPattern{exprInfo: exprInfo{Invalid, p}}
	// scale is how many elements of the outermost pattern this one fills
	// (see bindNested), 0 if it is the outermost: its values, and those of
	// the patterns nested in it, are then counted afresh (see
	// patternItems). Nothing else bound here is nested in it.
	scale := b.patScale
	b.patScale = 0
	if scale == 0 {
		total, over := b.patTotal, b.patOver
		b.patTotal, b.patOver = 0, false
		defer func() { b.patTotal, b.patOver = total, over }()
	}
	scale = max(scale, 1)
	if aa, ok := t.(*AssocArray); ok {
		return b.bindAssocPattern(aa, p, n)
	}
	fail := func(clause string, format string, args ...any) BoundExpr {
		if !IsInvalid(t) {
			b.errorf(diag.CodeIncompatibleTypes, clause, p.Pos(), format, args...)
		}
		return n
	}
	// The positional items, a replication kept as one run of its items
	// rather than written out: '{16777216{8'h1}} lists 2^24 elements
	// without a slice of them, and one too many for its target is reported
	// without being made (see positionalItems).
	var positional positionalItems
	var defaultValue ast.Expr
	named := map[string]ast.Expr{} // by canonical name (LRM 5.6.1)
	spelled := map[string]string{} // each key of named as written, for a message
	var indexed []ast.PatternItem  // "'{1: x}" for an array of a fixed size
	// Type keys ("'{int: 0}"): what each gives the elements of its type, after
	// the member and index keys and before default (LRM 10.9.2).
	type typedValue struct {
		t     Type
		value ast.Expr
	}
	var typed []typedValue
	rng, fixed := fixedArrayRange(t)
	openCount := rng.open() // the items or elements are as many as a parameter says
	for _, it := range p.Items {
		switch it := it.(type) {
		case *ast.PatternItem:
			id, isID := it.Key.(*ast.Ident)
			switch {
			case it.IsDefault:
				defaultValue = it.Value
			case isID && b.typeKey(t, id.Name):
				kt := b.typeFromName(id)
				if IsInvalid(kt) {
					return n // a type that cannot be worked out: say nothing about the pattern
				}
				typed = append(typed, typedValue{kt, it.Value})
			case isTypeExpr(it.Key):
				kt := b.resolveType(&it.Key.(*ast.TypeExpr).Type)
				if IsInvalid(kt) {
					return n
				}
				typed = append(typed, typedValue{kt, it.Value})
			case fixed && it.Key != nil:
				indexed = append(indexed, *it)
			case !isID:
				return n // an index key of an array whose size the value decides
			default:
				named[canonName(id.Name)] = it.Value
				spelled[canonName(id.Name)] = id.Name
			}
		case *ast.Replicate:
			if !it.Pattern {
				// "{4{1'b1}}" written as an item is one vector value.
				positional.add([]ast.Expr{it}, 1)
				break
			}
			count, ok := b.constInt(it.Count)
			if !ok && b.undecided() {
				openCount = true
				positional.add(it.Elems, 1)
				break
			}
			if !ok || count < 0 {
				return n
			}
			positional.add(it.Elems, count)
		default:
			positional.add([]ast.Expr{it}, 1)
		}
	}

	// The elements are count values of one type (an array or vector), or the
	// members of a struct, each of its own type (memberTypes). A large array
	// is never listed element by element here.
	var uniform Type
	var count int
	var memberTypes []Type
	var names []string
	switch t := t.(type) {
	case *AssocArray:
		return n // any keys and any number of entries
	case *TypeParam:
		return n // a type parameter's value is known per specialisation
	case *PackedArray:
		// "logic [1:0][7:0] v = '{a, b}": a packed array takes a pattern as
		// an unpacked one does (LRM 10.9.1).
		if t.Range.Size() > maxWidth {
			return n
		}
		uniform, count = t.Elem, t.Range.Size()
	case *UnpackedArray:
		uniform, count = t.Elem, t.Range.Size()
	case *Integral:
		// "bit [2:0] v = '{a, b, c}": a vector is a packed array of bits and
		// takes a pattern as one, an item per bit (LRM 7.4.1, 10.9.1). An
		// integer atom ("int", "byte") is a simple bit vector too (LRM
		// 6.11.1), of the width it has.
		size := t.Range.Size()
		if !t.HasRange {
			w, ok := Bits(t)
			if !ok {
				return n
			}
			if w == 1 { // a scalar "bit" or "logic" is no vector
				return fail("10.9", "an assignment pattern needs an array or struct, not %s", t)
			}
			size = w
		}
		uniform, count = &Integral{Base: t.Base}, size
	case *DynamicArray:
		if positional.n > maxElems {
			b.patternOver(p)
			return n
		}
		uniform, count = t.Elem, int(positional.n)
	case *Queue:
		if positional.n > maxElems {
			b.patternOver(p)
			return n
		}
		uniform, count = t.Elem, int(positional.n)
	case *Struct:
		for _, m := range t.Members {
			memberTypes = append(memberTypes, owned(m.Type, t.owner))
			names = append(names, m.Name)
		}
		count = len(memberTypes)
	default:
		return fail("10.9", "an assignment pattern needs an array or struct, not %s", t)
	}
	if openCount {
		if uniform == nil {
			return n // which member takes which item is not known
		}
		// Whether the items are as many as the elements is for each instance to
		// say; that each is a value of an element, and that no index is given
		// twice, is not.
		for _, r := range positional.runs {
			for _, value := range r.items {
				b.bindNested(uniform, value, scale)
			}
		}
		if _, ok := b.patternIndexes(indexed, rng, positional.n > 0); !ok {
			return n
		}
		for _, it := range indexed {
			b.bindNested(uniform, it.Value, scale)
		}
		if defaultValue != nil && (!isUnpackedAggregate(uniform) || b.wholeValue(defaultValue)) {
			b.bindNested(uniform, defaultValue, scale)
		}
		return n
	}
	// The array elements a pattern gives values to, with those of the
	// patterns nested in it, are limited together (see patternItems).
	elements := unpackedArrayType(t)
	if elements && !b.patternItems(p, count, scale) {
		return n
	}
	if positional.n > int64(count) {
		return fail("10.9", "the pattern has %d items for %d elements", positional.n, count)
	}
	byIndex, ok := b.patternIndexes(indexed, rng, positional.n > 0)
	if !ok {
		return n
	}
	if len(named) > 0 && len(names) == 0 {
		return fail("10.9", "a named pattern item needs a struct")
	}
	typedKey := func(et Type) ast.Expr {
		for _, tv := range typed {
			if Matches(et, tv.t) {
				return tv.value
			}
		}
		return nil
	}
	used := map[string]bool{} // the keys of named that name a member
	pick := func(i int) (et Type, value ast.Expr, isDefault, ok bool) {
		et = uniform
		if memberTypes != nil {
			et = memberTypes[i]
		}
		switch {
		case int64(i) < positional.n:
			value = positional.at(i)
		case byIndex[i] != nil:
			value = byIndex[i]
		case names != nil && named[canonName(names[i])] != nil:
			value = named[canonName(names[i])]
			used[canonName(names[i])] = true
		case typedKey(et) != nil:
			value = typedKey(et)
		case defaultValue != nil:
			value, isDefault = defaultValue, true
		default:
			return et, nil, false, false
		}
		return et, value, isDefault, true
	}
	// bindRun binds value for run elements of type et and counts them
	// against the limit (see patternItems). ok is false if the pattern is not
	// bound further. A value is bound once however many elements it fills:
	// bound values are immutable, so the elements share it.
	bindRun := func(et Type, value ast.Expr, run int) (item BoundExpr, ok bool) {
		// An element counts here unless it is an array, whose own pattern
		// counts its elements; one given a pattern (a struct, a vector)
		// counts here only if nothing in that pattern counted.
		_, nested := unparen(value).(*ast.AssignPattern)
		counted := elements && !(nested && unpackedArrayType(et))
		if counted && !nested && !b.patternValues(p, int64(run), scale) {
			return nil, false
		}
		before := b.patTotal
		item = b.bindNested(et, value, scale*int64(run))
		if b.patOver {
			return nil, false // reported where the limit was passed
		}
		if counted && nested && b.patTotal == before && !b.patternValues(p, int64(run), scale) {
			return nil, false
		}
		return item, true
	}
	// The positions of the index keys, in order: the elements between two
	// take the same type key or default value (see the run below).
	var keys []int
	if len(byIndex) > 0 {
		keys = slices.Sorted(maps.Keys(byIndex))
	}
	var shared BoundExpr // the value of the elements of an array between its index keys
	// size is room for the items: one per member of a struct, and for an
	// array one per item written and one per stretch between index keys,
	// at most.
	size := count
	if memberTypes == nil {
		size = 2*len(byIndex) + 1
		for _, r := range positional.runs {
			size += len(r.items)
		}
		size = min(size, count)
	}
	for i := 0; i < count; {
		if int64(i) < positional.n && memberTypes == nil {
			// A positional run of items ("a, b", or "3{a, b}") is kept as
			// one, each of its items bound once for all the elements it
			// fills: '{8388608{a, b}} costs two items, not 2^24 (LRM 10.9.1).
			r := positional.runFrom(i)
			for _, value := range r.items {
				item, ok := bindRun(uniform, value, int(r.times))
				if !ok {
					return n
				}
				n.add(item, uniform, size)
			}
			n.repeat(len(r.items), int(r.times))
			i += int(r.len())
			continue
		}
		et, value, isDefault, ok := pick(i)
		if !ok && b.undecided() && len(typed) > 0 {
			return n // a type key may match with the size a parameter gives
		}
		if !ok {
			return fail("10.9", "the pattern gives no value for element %d", i)
		}
		// The elements after it that take the same expression at the same
		// type ("default:", a type key) bind to the same value, with the same
		// diagnostics, so it is bound once and the bound value shared: a
		// million-element '{default: 0} costs one binding, not a million
		// (LRM 10.9.1). A pattern nested in it counts once per element that
		// shares it.
		run := 1
		if memberTypes == nil && byIndex[i] == nil {
			// Every element of an array up to the next index key takes the
			// same type key or default value.
			next, _ := slices.BinarySearch(keys, i+1)
			run = count - i
			if next < len(keys) {
				run = keys[next] - i
			}
		}
		for i+run < count {
			et2, v2, _, ok2 := pick(i + run)
			if !ok2 || v2 != value || et2 != et {
				break
			}
			run++
		}
		if isDefault && isUnpackedAggregate(et) && !b.wholeValue(defaultValue) {
			// A default that is not a value of the member's own type
			// applies to the member's members and elements in turn
			// (LRM 10.9.2): '{default: 0} zeroes a struct of arrays.
			value = b.defaultPattern(defaultValue)
		}
		var item BoundExpr
		switch {
		case memberTypes == nil && byIndex[i] == nil && shared != nil:
			item = shared
		case memberTypes == nil && byIndex[i] == nil:
			// The value is bound once for every element left that has no
			// index key, so index keys between them do not bind it again
			// for each stretch: a pattern nested in it, with keys of its
			// own, would otherwise be bound once per stretch at each level.
			next, _ := slices.BinarySearch(keys, i)
			if item, ok = bindRun(et, value, count-i-(len(keys)-next)); !ok {
				return n
			}
			shared = item
		default:
			if item, ok = bindRun(et, value, run); !ok {
				return n
			}
		}
		if memberTypes != nil {
			// A struct's members are one item each, so that Items[i] is
			// member i; members that share a value share the bound value.
			for range run {
				n.add(item, et, size)
			}
		} else {
			n.add(item, et, size)
			n.repeat(1, run)
		}
		i += run
	}
	for name := range named {
		if !used[name] {
			return fail("10.9", "the struct has no member %q", spelled[name])
		}
	}
	n.typ = t
	return n
}

// patternItems checks that the count elements of the unpacked array that
// pattern p gives values to, which p does for scale elements of the outermost
// pattern, fit the limit on the elements one assignment pattern gives values
// to with the patterns nested in it: maxElems in all, as LRM 7.4.2 asks for
// arrays of at least 2^24 elements. Only elements of unpacked arrays are
// counted, innermost: an element that is an array counts its own elements; a
// struct element counts the elements of the unpacked arrays among its
// members, as their patterns count them, or once if it has none (a vector
// counts once, whatever its bits; see patternValues). Each of the count
// elements counts at least one, so the check is made before any is bound.
// Passing the limit is a limit of this tool, reported once at the pattern
// that passes it, citing no clause; the pattern is not bound further. It
// reports whether p is within the limit.
func (b *binder) patternItems(p *ast.AssignPattern, count int, scale int64) bool {
	if b.patOver || int64(count) > (maxElems-b.patTotal)/scale {
		return b.patternOver(p)
	}
	return true
}

// patternValues counts run elements of the unpacked array pattern p gives
// values to, which p does for scale elements of the outermost pattern,
// against the limit (see patternItems).
func (b *binder) patternValues(p *ast.AssignPattern, run, scale int64) bool {
	if b.patOver || run > (maxElems-b.patTotal)/scale {
		return b.patternOver(p)
	}
	b.patTotal += run * scale
	return true
}

// patternOver reports, once for the outermost pattern, that pattern p passed
// the limit on its values (see patternItems).
func (b *binder) patternOver(p *ast.AssignPattern) bool {
	if !b.patOver {
		b.patOver = true
		b.errorf(diag.CodeInvalidExpression, "", p.Pos(), "the assignment pattern expands to more than the %d values svparse allows", maxElems)
	}
	return false
}

// bindNested binds the value of a pattern item. A nested pattern fills scale
// elements of the outermost pattern and counts its values against that
// pattern's limit (see patternItems); any other expression is bound as one of
// its own, and a pattern inside it (a function's argument, say) is limited by
// itself.
func (b *binder) bindNested(et Type, value ast.Expr, scale int64) BoundExpr {
	if _, ok := unparen(value).(*ast.AssignPattern); ok {
		b.patScale = scale
		defer func() { b.patScale = 0 }()
	}
	return b.bindAssign(et, value)
}

// positionalItems are the positional items of an assignment pattern, as runs
// of items each repeated: an item written alone is a run of one, repeated
// once, and a replication ("'{4{a, b}}") the items it repeats. n counts them
// all, without overflow: past maxPositional it stops counting, as no array
// has that many elements.
type positionalItems struct {
	runs []positionalRun
	n    int64
	// cur and start are the run the last at found and its first index:
	// items are asked for in order, so finding the next costs nothing.
	cur   int
	start int64
}

type positionalRun struct {
	items []ast.Expr
	times int64
}

const maxPositional = 1 << 40

func (p *positionalItems) add(items []ast.Expr, times int64) {
	if len(items) == 0 || times == 0 {
		return
	}
	if times > (maxPositional-p.n)/int64(len(items)) {
		p.n = maxPositional
		return
	}
	switch k := len(p.runs) - 1; {
	case times == 1 && k >= 0 && p.runs[k].times == 1:
		p.runs[k].items = append(p.runs[k].items, items...)
	case times == 1:
		// Items after it join this run, so it holds a slice of its own:
		// items may be a replication's, which belongs to the AST.
		p.runs = append(p.runs, positionalRun{slices.Clone(items), 1})
	default:
		p.runs = append(p.runs, positionalRun{items, times})
	}
	p.n += times * int64(len(items))
}

func (r positionalRun) len() int64 { return r.times * int64(len(r.items)) }

// at is item i, for i below n.
func (p *positionalItems) at(i int) ast.Expr {
	k := int64(i)
	if k < p.start {
		p.cur, p.start = 0, 0
	}
	for k >= p.start+p.runs[p.cur].len() {
		p.start += p.runs[p.cur].len()
		p.cur++
	}
	r := p.runs[p.cur]
	return r.items[(k-p.start)%int64(len(r.items))]
}

// runFrom is the run of items that starts at item i, which is where the run
// before it ends.
func (p *positionalItems) runFrom(i int) positionalRun {
	p.at(i)
	return p.runs[p.cur]
}

// add appends item, of type et, to the items of the pattern, making room for
// size of them at the first.
func (n *BAssignPattern) add(item BoundExpr, et Type, size int) {
	if n.Items == nil {
		// Made once the first item is known to fit, so that a pattern
		// over the limit allocates nothing.
		n.Items = make([]BoundExpr, 0, size)
		n.ElemTypes = make([]Type, 0, size)
	}
	n.Items = append(n.Items, item)
	n.ElemTypes = append(n.ElemTypes, et)
}

// unpackedArrayType reports an unpacked array of any kind, whose elements the
// limit on a pattern counts (see patternItems).
func unpackedArrayType(t Type) bool {
	switch Resolve(t).(type) {
	case *UnpackedArray, *DynamicArray, *Queue:
		return true
	}
	return false
}

// fixedArrayRange is the range of t if it is an array of a fixed size: a
// packed or unpacked array, or a vector, whose pattern items are listed from
// the left bound (LRM 10.9.1).
func fixedArrayRange(t Type) (Range, bool) {
	switch t := t.(type) {
	case *PackedArray:
		return t.Range, true
	case *UnpackedArray:
		return t.Range, true
	case *Integral:
		return t.Range, t.HasRange
	}
	return Range{}, false
}

// patternIndexes places the index:value items of an array pattern (LRM
// 10.9.1) by position from the left bound of rng. An index outside rng, or
// given twice, is an error. ok is false if the pattern cannot be modelled:
// an index that is not known here, or index keys mixed with positional items,
// which the grammar does not allow (LRM A.6.7.1) and is reported elsewhere.
func (b *binder) patternIndexes(items []ast.PatternItem, rng Range, positional bool) (map[int]ast.Expr, bool) {
	if len(items) == 0 {
		return nil, true
	}
	if positional {
		return nil, false
	}
	out := make(map[int]ast.Expr, len(items))
	for _, it := range items {
		idx, ok := b.constInt(it.Key)
		if !ok {
			return nil, false
		}
		lo, hi := min(rng.Left, rng.Right), max(rng.Left, rng.Right)
		if !rng.open() && (idx < int64(lo) || idx > int64(hi)) {
			b.errorf(diag.CodeIncompatibleTypes, "10.9.1", it.Key.Pos(), "index %d is outside the array's range [%d:%d]", idx, rng.Left, rng.Right)
			return nil, false
		}
		pos := int(idx) - rng.Left
		if rng.Left > rng.Right {
			pos = rng.Left - int(idx)
		}
		if out[pos] != nil {
			b.errorf(diag.CodeIncompatibleTypes, "10.9.1", it.Key.Pos(), "index %d is given twice in the pattern", idx)
			return nil, false
		}
		out[pos] = it.Value
	}
	return out, true
}

// typeKey reports whether pattern key name, given for target t, names a type
// rather than a member: t has no member of that name and it is a type in
// scope (LRM 10.9.2).
func isTypeExpr(e ast.Expr) bool {
	_, ok := e.(*ast.TypeExpr)
	return ok
}

func (b *binder) typeKey(t Type, name string) bool {
	if st, ok := t.(*Struct); ok {
		for _, m := range st.Members {
			if ident.Same(m.Name, name) {
				return false
			}
		}
	}
	sym := b.scope.Lookup(name).Symbol
	return sym != nil && (sym.Kind == SymTypedef || sym.Kind == SymTypeParam || sym.Kind == SymClass)
}

// LiteralString reports whether e is a string literal, or only parentheses,
// concatenations, replications and conditions of them.
func LiteralString(e ast.Expr) bool {
	switch x := e.(type) {
	case *ast.Literal:
		return x.Kind == ast.LitString
	case *ast.Paren:
		return LiteralString(x.X)
	case *ast.Conditional:
		return LiteralString(x.Then) && LiteralString(x.Else)
	case *ast.Concat:
		for _, el := range x.Elems {
			if !LiteralString(el) {
				return false
			}
		}
		return len(x.Elems) > 0
	case *ast.Replicate:
		// "b = {5{"Hi"}}" is no less a string (LRM 6.16).
		for _, el := range x.Elems {
			if !LiteralString(el) {
				return false
			}
		}
		return len(x.Elems) > 0 && !x.Pattern
	}
	return false
}

func isClass(t Type) bool { _, ok := t.(*Class); return ok }

// selectOfExpression reports a bit-select or part-select of an operator's
// result: only a name or a concatenation can be selected from (LRM 11.5.1).
func (b *binder) selectOfExpression(x ast.Expr, at ast.Position) {
	switch unparen(x).(type) {
	case *ast.Binary, *ast.Unary, *ast.Conditional:
		b.errorf(diag.CodeInvalidExpression, "11.5.1", at, "a select applies to a name, not to an expression")
	}
}

// nonConstName reports an expression that names a variable or net, so it is
// not a constant.
func (b *binder) nonConstName(e ast.Expr) bool {
	bad := false
	inspectRead(e, func(x ast.Node) bool {
		if call, ok := x.(*ast.Call); ok {
			if id, ok := call.Func.(*ast.Ident); ok && strings.HasPrefix(id.Name, "$") {
				return false // $bits(v), $size(v) and the like take a name but are constant
			}
		}
		if id, ok := x.(*ast.Ident); ok {
			if sym := b.scope.valueAt(id.Name, id.Pos(), id); sym != nil && (sym.Kind == SymVariable || sym.Kind == SymNet) {
				if v, isVar := sym.Decl.(*ast.Variable); !isVar || !v.Const {
					bad = true
				}
			}
		}
		return !bad
	})
	return bad
}

// scalarDecl reports a variable or net declared as a single bit, with no
// packed or unpacked dimension, which has no bits to select (LRM 11.5.1).
func scalarDecl(sym *Symbol) bool {
	switch d := sym.Decl.(type) {
	case *ast.Variable:
		return len(d.UnpackedDims) == 0 && len(d.Type.PackedDims) == 0 && (d.Type.Name == "logic" || d.Type.Name == "bit" || d.Type.Name == "reg" || d.Type.Name == "" && d.NetType != "")
	case *ast.Port:
		return len(d.UnpackedDims) == 0 && len(d.Type.PackedDims) == 0 && (d.Type.Name == "logic" || d.Type.Name == "bit" || d.Type.Name == "reg")
	}
	return false
}

// literalOnly reports an expression with no names in it, whose value does not
// depend on any parameter an instance overrides.
func literalOnly(e ast.Expr) bool {
	only := true
	ast.Inspect(e, func(x ast.Node) bool {
		switch x.(type) {
		case *ast.Ident, *ast.ScopedName, *ast.Call, *ast.MemberSelect:
			only = false
		}
		return only
	})
	return only
}
