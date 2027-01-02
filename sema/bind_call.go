package sema

import (
	"fmt"
	"strings"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
	"github.com/jfetkotto/svparse/v2/internal/ident"
)

func (b *binder) bindCall(e *ast.Call) BoundExpr {
	switch f := e.Func.(type) {
	case *ast.Ident:
		if strings.HasPrefix(f.Name, "$") {
			return b.systemCall(e, f.Name, e.Args)
		}
		// A call is bound to what the lexical search finds, wherever the
		// scope declares it: all of a scope's identifiers are searched for
		// a call, then the next outer scope's (LRM 26.3), and the
		// compilation unit only after that (LRM 23.8.1). A value found so
		// is reported (see notCallable).
		res := b.scope.Lookup(f.Name)
		// "randomize(v)" outside a class is the scope randomize function,
		// whose "std::" may be left off (LRM 18.12).
		if res.Symbol == nil && (classBuiltinMethods[f.Name] && b.scope.inClass() || f.Name == "randomize") {
			if f.Name == "randomize" {
				b.scopeRandomizeArgs(e)
			}
			b.bindArgsSelf(e.Args)
			return bad(e)
		}
		if res.Symbol == nil && inInstantiable(b.scope) {
			// A task or function not declared around the call is looked
			// for in the modules above each instance (LRM 23.8, 23.8.1).
			// Only elaboration can tell: bound with an instance's
			// environment, the call is one of what it finds there (see
			// Env.Subroutine); otherwise see UpwardRefs.
			if sym := b.env.subroutine(f.Name); sym != nil {
				b.usedHierarchy()
				return b.userCall(e, sym, nil)
			}
			b.upwardCall(e, UpwardRef{Scope: b.scope, Path: []string{f.Name}, At: f.Pos(), Call: e})
			b.bindArgsSelf(e.Args)
			return bad(e)
		}
		if res.Symbol == nil {
			clause := "13.5"
			if d := definitionScope(b.scope); d != nil && d.Def.Kind == DefPackage {
				// Not part of the hierarchy, a package sees only what it
				// declares or imports (LRM 26.2).
				clause = "26.2"
			}
			b.errorf(diag.CodeUndeclared, clause, f.Pos(), "function %q is not declared", f.Name)
			b.bindArgsSelf(e.Args)
			return bad(e)
		}
		b.checkAccess(f, res.Symbol)
		return b.userCall(e, res.Symbol, b.heirOf(res.Symbol))
	case *ast.ScopedName:
		path, ok := scopedPath(f)
		if !ok {
			return bad(e)
		}
		if len(path) == 2 && path[0] == "std" && path[1] == "randomize" {
			b.scopeRandomizeArgs(e)
		}
		if b.env != nil && b.env.cur != nil && b.env.cur.sym != nil && isStaticMethod(b.env.cur.sym) {
			if param := methodTypeParameter(b.scope, f); param != nil {
				return b.bindTypeParameterCall(e, f, param)
			}
		}
		res := b.scope.LookupQualifiedAt(path, f.Pos())
		if res.Symbol == nil && b.unknowableScope(path) {
			b.bindArgsSelf(e.Args)
			return bad(e)
		}
		if res.Symbol == nil && len(path) == 2 && path[1] == "get_coverage" {
			// "cg::get_coverage()" asks the covergroup type for its overall
			// coverage (LRM 19.8).
			if cg := b.scope.Lookup(path[0]).Symbol; cg != nil && cg.Kind == SymCovergroup {
				b.bindArgsSelf(e.Args)
				return &BBad{exprInfo{typeReal, e}}
			}
		}
		if res.Symbol == nil {
			b.missingScopedFunction(f, path)
			b.bindArgsSelf(e.Args)
			return bad(e)
		}
		b.checkAccess(f, res.Symbol)
		b.checkUnspecialised(f, res.Symbol)
		return b.userCall(e, res.Symbol, b.memberClass(f, path, res.Symbol))
	case *ast.MemberSelect:
		return b.methodCall(e, f)
	}
	b.bindArgsSelf(e.Args)
	return bad(e)
}

// missingScopedFunction gives the name check and constant evaluation
// the same diagnostic for a missing subroutine (LRM 13.5).
func (b *binder) missingScopedFunction(f *ast.ScopedName, path []string) {
	b.errorf(diag.CodeUndeclared, "13.5", f.Pos(), "function %q is not declared", strings.Join(path, "::"))
}

// methodTypeParameter identifies T::h without consulting a default.
// Only the calling specialization supplies T (LRM 6.20.3, 8.23, 8.25).
func methodTypeParameter(s *Scope, f *ast.ScopedName) *Symbol {
	if id, ok := f.Scope.(*ast.Ident); ok {
		if t := s.Lookup(id.Name).Symbol; t != nil && t.Kind == SymTypeParam {
			return t
		}
	}
	return nil
}

// classCallScope distinguishes a class-qualified call from a package
// call without substituting a type parameter's default (LRM 8.23, 8.25).
func (m *Model) classCallScope(s *Scope, f *ast.ScopedName) *Symbol {
	if param := methodTypeParameter(s, f); param != nil {
		return param
	}
	if path, ok := scopedPath(f); ok {
		return m.classOf(lookupPath(s, path[:len(path)-1], f.Pos()), 0)
	}
	return nil
}

// possibleMethod leaves the choice between a method and a value of T
// to the specialization (LRM 8.23, 13.5.5).
func possibleMethod(s *Scope, f *ast.ScopedName) bool {
	if methodTypeParameter(s, f) != nil {
		return true
	}
	sym := scopedSymbol(s, f)
	return sym != nil && isMethod(sym)
}

// scopedOperand distinguishes T::h from a parameter, property or
// typedef of the actual class, even in skipped code (LRM 8.23, 13.5.5).
func (b *binder) scopedOperand(s *Scope, f *ast.ScopedName) (*Symbol, Type) {
	if param := methodTypeParameter(s, f); param != nil {
		var t Type
		b.withScope(s, func() { t = Resolve(b.typeParamType(param)) })
		if cl, ok := t.(*Class); ok {
			return b.classMember(cl, f.Name), cl
		}
		if !unknownType(t) && !isTypeParam(t) {
			return nil, t
		}
	}
	return scopedSymbol(s, f), nil
}

// bareMethodSelect keeps a method name from being used as its result.
// A select needs the implicit variable of an explicit call (LRM 13.4.1).
func (b *binder) bareMethodSelect(s *Scope, n ast.Node) bool {
	var base ast.Expr
	switch x := n.(type) {
	case *ast.Index:
		base = x.X
	case *ast.RangeSelect:
		base = x.X
	case *ast.MemberSelect:
		base = x.X
	default:
		return false
	}
	f, ok := unparen(base).(*ast.ScopedName)
	if !ok {
		return false
	}
	sym, _ := b.scopedOperand(s, f)
	if sym == nil || !isMethod(sym) {
		return false
	}
	b.errorf(diag.CodeInvalidExpression, "13.4.1", f.Pos(), "selecting from the result of %q requires parentheses", sym.Name)
	return true
}

// bareMethodCall supplies the optional empty list (LRM 13.5.5) without
// changing the syntax tree shared by all specializations.
func bareMethodCall(f *ast.ScopedName) *ast.Call {
	call := &ast.Call{Func: f}
	call.SetPos(f.Pos())
	return call
}

// typeParameterMethod checks the selected specialization without
// executing the call. A skipped invocation must also name an accessible
// static constant function (LRM 8.18, 8.23, 13.4.3).
func (b *binder) typeParameterMethod(param *Symbol, f *ast.ScopedName) (*Symbol, *Class) {
	t := Resolve(b.typeParamType(param))
	if unknownType(t) || isTypeParam(t) {
		return nil, nil
	}
	cl, _ := t.(*Class)
	return b.constantMethod(cl, f, nil), cl
}

// constantMethod applies the same restrictions to J::p and T::p when
// T denotes J (LRM 8.18, 8.23, 13.4.3).
// A direct call also gets the ordinary name check's diagnostic (LRM 13.5).
func (b *binder) constantMethod(cl *Class, f *ast.ScopedName, direct *ast.Call) *Symbol {
	var sym *Symbol
	if cl != nil {
		sym = b.classMember(cl, f.Name)
	}
	if direct != nil {
		if sym == nil {
			path, _ := scopedPath(f)
			b.missingScopedFunction(f, path)
			return nil
		}
		if notCallable(sym) {
			b.notCallable(direct)
			return nil
		}
	}
	if sym == nil || sym.Kind != SymFunction || !isStaticMethod(sym) {
		b.errorf(diag.CodeClassRule, "8.23", f.Pos(), "%q does not name a static function", ast.ExprString(f))
		return nil
	}
	if !b.specializedAccess(f, cl, sym) || !b.constantInputs(f, sym) {
		return nil
	}
	return sym
}

// constantInputs checks the arguments of helpers reached directly
// or through another constant function (LRM 13.4.3).
func (b *binder) constantInputs(f ast.Expr, sym *Symbol) bool {
	for _, arg := range formalArgs(sym) {
		if arg.Direction == ast.DirOutput || arg.Direction == ast.DirInout || arg.Direction == ast.DirRef {
			b.notConst("13.4.3", f, "constant function %q has argument %q with direction %s", sym.Name, arg.Name, arg.Direction)
			return false
		}
	}
	return true
}

// bindTypeParameterCall prevents recovery from supplying a value for
// an invalid invocation (LRM 13.4.3).
func (b *binder) bindTypeParameterCall(e *ast.Call, f *ast.ScopedName, param *Symbol) BoundExpr {
	sym, cl := b.typeParameterMethod(param, f)
	if sym == nil {
		b.bindArgsSelf(e.Args)
		return bad(e)
	}
	before := b.set.Len()
	call := b.userCall(e, sym, cl)
	if b.set.Len() != before && b.set.HasErrors() {
		return bad(e)
	}
	return call
}

// inInstantiable reports whether s is inside a module, interface or program:
// a design element whose instances sit below others, so that a name it does
// not declare may still be found upward (LRM 23.8). A package or the
// compilation unit has nothing above it to look in.
func inInstantiable(s *Scope) bool {
	d := definitionScope(s)
	if d == nil {
		return false
	}
	switch d.Def.Kind {
	case DefModule, DefInterface, DefProgram:
		return true
	}
	return false
}

// upwardCall hands the call of a task or function not visible where it is
// written, r, to the name check binding it (see binder.upCalls), which notes it
// for elaboration to look for upward (UpwardRefs) unless it is in a place
// where an undeclared name is not reported. Any other binder leaves it: the
// name check binds every call there is, and what is checked must not depend
// on which binder came first.
func (b *binder) upwardCall(e ast.Expr, r UpwardRef) {
	if b.upCalls != nil {
		*b.upCalls = append(*b.upCalls, pendingUpward{e, r})
	}
}

// usedHierarchy tells Instance.UsedHierarchy that what was bound depends on
// where the body sits in the hierarchy.
func (b *binder) usedHierarchy() {
	if b.hierarchical != nil {
		*b.hierarchical = true
	}
}

// pendingUpward is an upward call bound by the name check, not yet noted.
type pendingUpward struct {
	e ast.Expr
	r UpwardRef
}

func (b *binder) bindArgsSelf(args []ast.Expr) []BoundExpr {
	out := make([]BoundExpr, 0, len(args))
	for _, a := range args {
		switch a := a.(type) {
		case *ast.Empty:
			continue
		case *ast.NamedArg:
			if a.Value != nil {
				if be := b.bindSelf(a.Value); be != nil {
					out = append(out, be)
				}
			}
			continue
		}
		if be := b.bindSelf(a); be != nil {
			out = append(out, be)
		}
	}
	return out
}

// userCall binds a call of a declared function: each argument is assigned to
// its formal, positionally or by name. in is the class the function is reached
// through, if its values matter (see memberClass), or nil. path is the
// hierarchical name it is called by, if it is.
func (b *binder) userCall(e *ast.Call, sym *Symbol, in *Class, path ...string) BoundExpr {
	if l, ok := sym.Decl.(*ast.Let); ok && sym.Kind == SymLet {
		named, required := false, 0
		for _, a := range e.Args {
			if _, isNamed := a.(*ast.NamedArg); isNamed {
				named = true
			}
		}
		for _, p := range l.Ports {
			if p.DefaultExpr == nil {
				required++
			}
		}
		if !named && (len(e.Args) > len(l.Ports) || len(e.Args) < required) {
			b.errorf(diag.CodeArgumentCount, "11.12", e.Pos(), "let %s takes %d argument(s), not %d", l.Name, len(l.Ports), len(e.Args))
		}
	}
	if sym.Kind != SymFunction {
		if notCallable(sym) {
			b.notCallable(e)
		}
		b.bindArgsSelf(e.Args)
		if sym.Kind == SymTask {
			b.checkArguments(e, sym, &calledBy{in: in, path: path, at: e.Pos()})
			return &BCall{exprInfo: exprInfo{Void, e}, Name: sym.Name, Sym: sym}
		}
		return bad(e)
	}
	b.checkArguments(e, sym, &calledBy{in: in, path: path, at: e.Pos()})
	var t Type
	if in == nil {
		t = b.calledAt(sym, sym, path, e.Pos(), func(b *binder) Type { return b.returnType(sym) })
	} else {
		t = b.returnTypeIn(in, sym, e.Pos())
	}
	n := &BCall{exprInfo: exprInfo{t, e}, Name: sym.Name, Sym: sym, Spec: b.callClass(in, sym)}
	if in != nil && len(e.Args) > 0 && b.mayBeLeftOut() {
		n.later = &laterActuals{e.Args, b.scope, in}
		return n
	}
	n.Args, n.Formals = b.bindActuals(e.Args, sym, in, path...)
	return n
}

// notCallable reports whether sym names something that is never called: a
// value (a variable, net, parameter, port, argument, enum literal, loop or
// clocking variable), an instance or a block. Only a task or function is
// called (LRM 13.5, Syntax 13-3: a tf_call names a tf_identifier), and a
// sequence, property or let is instantiated with arguments as well. A formal
// argument of a sequence or property is left alone: its actual is substituted
// for it (LRM 16.8, F.4.1), so it may stand for something that is
// instantiated. A local variable formal argument is a local variable (LRM
// 16.8.2), so it is a value like any other.
func notCallable(sym *Symbol) bool {
	switch sym.Kind {
	case SymArg:
		if sym.Scope == nil || sym.Scope.Kind != ScopeProperty {
			return true
		}
		a, ok := sym.Decl.(*ast.Arg)
		return ok && a.Local
	case SymInstance, SymGenerateBlock, SymBlock:
		return true
	}
	return isValueKind(sym.Kind)
}

// notCallable reports the call e of something that is not a task or function
// (see notCallable).
func (b *binder) notCallable(e *ast.Call) {
	b.set.Add(notCallableDiag(e))
}

// ObjectInlineConstraints reports whether call is a class's randomize() with an
// inline constraint block and no identifier list, "h.randomize() with { ... }"
// or, inside a class, "randomize() with { ... }". A name in that block is
// looked up first in the object's class (LRM 18.7), which name resolution does
// not do yet (roadmap bugfix/inline-constraint-class-names), so a call in the
// block is not reported as a call of a value (LRM 13.5): the value found may
// hide the class's function. In std::randomize() the names are those of the
// scope of the call (LRM 18.12), and in "with (a) { ... }" all but those
// listed are (LRM 18.7), so those stay checked.
func ObjectInlineConstraints(s *Scope, call *ast.Call) bool {
	if call == nil || call.Constraints == nil || call.With != nil || len(call.WithVars) > 0 {
		return false
	}
	switch f := call.Func.(type) {
	case *ast.MemberSelect:
		return f.Member == "randomize"
	case *ast.Ident:
		return f.Name == "randomize" && enclosingClass(s) != nil
	}
	return false
}

// notCallableDiag is the report of the call e of something that is not a
// task or function (LRM 13.5).
func notCallableDiag(e *ast.Call) diag.Diagnostic {
	return diag.Diagnostic{Code: diag.CodeInvalidExpression, Clause: "13.5", Severity: diag.Error, Range: e.Func.Pos(),
		Message: fmt.Sprintf("%q is not a task or function, and cannot be called", ast.ExprString(e.Func))}
}

// indexedNotCallable reports whether the callee f of a call picks out an
// element of an instance array or an iteration of a generate loop,
// "u[1].v" or "g[i].v", and reaches there something that is not a task or
// function (see notCallable). Only an environment knows what such a name
// reaches, as for indexedHierarchical.
func (b *binder) indexedNotCallable(f *ast.MemberSelect) bool {
	// Most callees select nothing: say so before any name is looked up.
	if b.env == nil || !ast.SelectsElement(f.X) {
		return false
	}
	path, ok := b.indexedPath(f)
	if !ok {
		return false
	}
	b.usedHierarchy()
	b.env.named(b.scope, path)
	sym, rest, _, ok := b.env.reached(path)
	return ok && len(rest) == 0 && notCallable(sym)
}

// formalKey marks a formal argument whose type is being resolved.
type formalKey struct {
	sym *Symbol
	i   int
}

// bindActuals binds the actual arguments args of a call of the subroutine sym,
// reached through the class in or by the name path (see userCall): its formals have
// the types that gives them.
func (b *binder) bindActuals(args []ast.Expr, sym *Symbol, in *Class, path ...string) ([]BoundExpr, []int) {
	formals := formalArgs(sym)
	var out []BoundExpr
	var idx []int
	for i, a := range args {
		var formal *ast.Arg
		fi := -1
		value := a
		switch a := a.(type) {
		case *ast.Empty:
			continue
		case *ast.NamedArg:
			value = a.Value
			for k := range formals {
				if ident.Same(formals[k].Name, a.Name) {
					formal, fi = &formals[k], k
				}
			}
		default:
			if i < len(formals) {
				formal, fi = &formals[i], i
			}
		}
		if value == nil {
			continue
		}
		var be BoundExpr
		// A formal whose type's size calls the function itself has no type
		// while it is being resolved (see returnKey).
		var ft Type
		if formal != nil && formal.Direction != ast.DirOutput && formal.Direction != ast.DirRef {
			find := func(b *binder) Type {
				return b.signatureType(formalKey{sym, fi}, func(b *binder) Type {
					var t Type
					b.withScope(sym.Scope, func() { t = b.varType(&formal.Type, formal.UnpackedDims) })
					return t
				})
			}
			if fsym, ok := sym.Child.Own(formal.Name); in == nil && (!ok || len(path) < 2) {
				ft = find(b)
			} else if in == nil {
				ft = b.calledAt(sym, fsym, path, value.Pos(), find)
			} else if ok {
				ft = b.typeIn(in, fsym, value.Pos(), func() Type { return find(b) })
			}
		}
		if ft != nil {
			be = b.bindAssign(ft, value)
		} else {
			be = b.bindSelf(value)
		}
		if be != nil {
			out = append(out, be)
			idx = append(idx, fi)
		}
	}
	return out, idx
}

// methodCall binds "obj.method(args)", "arr.size()", "u.f(x)" and the like.
func (b *binder) methodCall(e *ast.Call, f *ast.MemberSelect) BoundExpr {
	// A function reached through instances or blocks: "u0.sub.f(x)".
	if path, ok := dottedPath(f); ok {
		if first := b.scope.Lookup(path[0]).Symbol; first == nil || !isValueKind(first.Kind) && !first.Kind.IsType() {
			sym, rest := b.scope.LookupPath(path)
			if sym != nil && len(rest) == 0 {
				return b.userCall(e, sym, nil, path...)
			}
			if sym == nil && first == nil && inInstantiable(b.scope) {
				// "u.f(x)" with u neither visible here nor a design
				// element: an instance or block found upward from the
				// instance (LRM 23.8), as for any hierarchical name. An
				// instance's environment says what it reaches there.
				b.env.named(b.scope, path)
				if s, r, _, ok := b.env.reached(path); ok && len(r) == 0 && (s.Kind == SymFunction || s.Kind == SymTask) {
					b.usedHierarchy()
					return b.userCall(e, s, nil, path...)
				}
				b.upwardCall(f, UpwardRef{Scope: b.scope, Path: path, At: f.Pos(), Call: e})
				b.bindArgsSelf(e.Args)
				return bad(e)
			}
		}
	}
	if b.indexedNotCallable(f) {
		b.notCallable(e)
		b.bindArgsSelf(e.Args)
		return bad(e)
	}
	b.checkIndexedRefs(e, f)
	recv := b.bindSelf(f.X)
	if recv == nil {
		return bad(e)
	}
	if n := b.arrayMethodWith(e, f, recv); n != nil {
		b.checkArrayMethod(e, f.Member, recv.Type(), nil)
		return n
	}
	rt := Resolve(recv.Type())
	var args []BoundExpr
	if f.Member == "randomize" {
		args = b.randomizeArgs(e, rt)
	} else {
		args = b.bindArgsSelf(e.Args)
	}
	n := &BCall{exprInfo: exprInfo{Invalid, e}, Name: f.Member, Method: f.Member, Recv: recv, Args: args}
	if _, isClass := rt.(*Class); !isClass && f.Member == "rand_mode" {
		b.randModeRules(e, recv)
	}
	if cl, ok := rt.(*Class); ok {
		if cs := b.scopeOfClass(cl); cs != nil {
			sym, found := cs.syms[key(f.Member)]
			if !found {
				sym, found = b.m.inheritedMember(cs, f.Member, nil)
			}
			if found {
				b.checkAccess(f, sym)
			}
			if found && notCallable(sym) {
				// A property or parameter of the class is no method
				// (LRM 13.5: a method_call names a method).
				b.notCallable(e)
				return bad(e)
			}
			if found && b.probing() != nil && b.otherSpecialization(recv, sym) {
				n.Sym = sym // its result and arguments' types are not known here
				return n
			}
			in := cl
			if found {
				if in = b.receiver(recv, cl); b.probing() != nil || b.m.dependsOn(sym, true).fixed() {
					in = nil
				}
			}
			if found && sym.Kind == SymFunction {
				n.Sym = sym
				n.typ = b.returnTypeIn(in, sym, e.Pos())
				b.checkArguments(e, sym, &calledBy{in: in, at: e.Pos()})
				n.Args, n.Formals = b.bindActuals(e.Args, sym, in)
				n.Spec = b.callClass(in, sym)
				return n
			}
			if found && sym.Kind == SymTask {
				n.Sym, n.typ = sym, Void
				b.checkArguments(e, sym, &calledBy{in: in, at: e.Pos()})
				return n
			}
		}
	}
	var fields []Member
	switch t := rt.(type) {
	case *Struct:
		fields = t.Members
	case *Union:
		fields = t.Members
	}
	for _, m := range fields {
		if ident.Same(m.Name, f.Member) {
			// A member of a struct or union holds a value (LRM 13.5).
			b.notCallable(e)
			return bad(e)
		}
	}
	if vi, ok := rt.(*VirtualInterface); ok {
		// "i.x(1)" through an interface port or virtual interface: only a
		// task or function of the interface is called (LRM 13.5, 25.7).
		if def, ok := b.interfaceDefinition(recv, vi); ok {
			if sc, ok := b.m.defs[def]; ok {
				if sym, ok := sc.syms[key(f.Member)]; ok && notCallable(sym) {
					b.notCallable(e)
					return bad(e)
				} else if ok && (sym.Kind == SymFunction || sym.Kind == SymTask) {
					b.checkRefTypes(e, sym, &calledBy{recv: recv, vi: vi, at: e.Pos()})
				}
			}
		}
	}
	if cl, isClass := rt.(*Class); isClass && builtinClasses["process"] == cl && !processMethods[f.Member] {
		b.errorf(diag.CodeInvalidExpression, "9.7", f.Pos(), "process has no method %q", f.Member)
	}
	n.typ = builtinMethodType(rt, f.Member)
	b.checkBuiltinArity(e, rt, f.Member)
	b.checkArrayMethod(e, f.Member, rt, args)
	return n
}

// builtinArity is how many arguments the built-in methods of strings (LRM
// 6.16) and enums (LRM 6.19.5) take, as a minimum and a maximum.
var (
	stringArity = map[string][2]int{
		"len": {0, 0}, "putc": {2, 2}, "getc": {1, 1}, "toupper": {0, 0}, "tolower": {0, 0},
		"compare": {1, 1}, "icompare": {1, 1}, "substr": {2, 2},
		"atoi": {0, 0}, "atohex": {0, 0}, "atooct": {0, 0}, "atobin": {0, 0}, "atoreal": {0, 0},
		"itoa": {1, 1}, "hextoa": {1, 1}, "octtoa": {1, 1}, "bintoa": {1, 1}, "realtoa": {1, 1},
	}
	classArity = map[string][2]int{
		"srandom": {1, 1}, "get_randstate": {0, 0}, "set_randstate": {1, 1},
		"pre_randomize": {0, 0}, "post_randomize": {0, 0}, "constraint_mode": {0, 1},
	}
	enumArity = map[string][2]int{
		"first": {0, 0}, "last": {0, 0}, "num": {0, 0}, "name": {0, 0}, "next": {0, 1}, "prev": {0, 1},
	}
)

// checkBuiltinArity reports a call of a built-in string or enum method with
// the wrong number of arguments.
func (b *binder) checkBuiltinArity(e *ast.Call, recv Type, name string) {
	var want [2]int
	var ok bool
	switch {
	case recv == String:
		want, ok = stringArity[name]
	default:
		switch recv.(type) {
		case *Enum:
			want, ok = enumArity[name]
		case *Class:
			want, ok = classArity[name]
		}
	}
	if !ok {
		return
	}
	switch got := len(e.Args); {
	case got > want[1]:
		b.errorf(diag.CodeArgumentCount, methodClause(recv, name), e.Pos(), "%s takes at most %d argument(s), not %d", name, want[1], got)
	case got < want[0]:
		b.errorf(diag.CodeArgumentCount, methodClause(recv, name), e.Pos(), "%s takes at least %d argument(s), not %d", name, want[0], got)
	}
}

// randomizeArgs binds the arguments of "obj.randomize(v, w)": names of the
// object's properties, to make random for the call (LRM 18.11), so they are
// looked up in its class. With a class this layer cannot see, they are not
// bound at all.
func (b *binder) randomizeArgs(e *ast.Call, recv Type) []BoundExpr {
	cl, ok := recv.(*Class)
	if !ok {
		return nil
	}
	cs := b.scopeOfClass(cl)
	if cs == nil {
		return nil
	}
	if !cl.OpenBase {
		// The arguments name properties of the object (LRM 18.11).
		for _, a := range e.Args {
			id, ok := a.(*ast.Ident)
			if !ok {
				continue
			}
			if _, found := cs.syms[key(id.Name)]; !found && b.scope.Lookup(id.Name).Symbol != nil {
				if _, found = b.m.inheritedMember(cs, id.Name, nil); !found {
					b.errorf(diag.CodeInvalidExpression, "18.11", id.Pos(), "%q is not a property of class %s, so randomize cannot make it random", id.Name, cl.Name)
				}
			}
		}
	}
	outer := b.scope
	b.scope = cs
	defer func() { b.scope = outer }()
	return b.bindArgsSelf(e.Args)
}

// builtinMethodType is the result type of a built-in method (LRM 7.12, 7.10,
// 7.9, 6.16, 6.19.5), or Invalid for one this layer does not know.
func builtinMethodType(recv Type, name string) Type {
	switch name {
	case "size", "num", "len", "exists", "randomize":
		return typeInt
	case "delete", "push_back", "push_front", "insert", "clear", "sort", "rsort", "reverse", "shuffle":
		return Void
	}
	switch t := recv.(type) {
	case *Enum:
		switch name {
		case "name":
			return String
		case "first", "last", "next", "prev":
			return t
		}
	case *DynamicArray:
		return arrayMethod(t.Elem, name)
	case *UnpackedArray:
		return arrayMethod(t.Elem, name)
	case *Queue:
		switch name {
		case "pop_front", "pop_back":
			return t.Elem
		}
		return arrayMethod(t.Elem, name)
	case *AssocArray:
		switch name {
		case "first", "last", "next", "prev":
			return typeInt
		}
		return arrayMethod(t.Elem, name)
	default:
		if recv == String {
			switch name {
			case "toupper", "tolower", "substr", "itoa", "hextoa", "octtoa", "bintoa", "realtoa":
				return String
			case "getc":
				return NewIntegral(BaseByte)
			case "compare", "icompare", "atoi", "atohex", "atooct", "atobin":
				return typeInt
			case "atoreal":
				return typeReal
			}
		}
	}
	return Invalid
}

func arrayMethod(elem Type, name string) Type {
	switch name {
	case "sum", "product", "and", "or", "xor":
		return elem
	case "min", "max", "unique", "reverse", "sort", "rsort", "shuffle", "find", "find_first", "find_last":
		return &Queue{Elem: elem, Bound: -1}
	case "find_index", "find_first_index", "find_last_index", "unique_index":
		return &Queue{Elem: typeInt, Bound: -1}
	}
	return Invalid
}

// sizeQueries are the system functions that give the int size or a bound of
// their first argument, a type or an expression (LRM 20.6.2, 20.7).
var sizeQueries = map[string]bool{
	"$bits": true, "$size": true, "$left": true, "$right": true, "$low": true,
	"$high": true, "$increment": true, "$dimensions": true, "$unpacked_dimensions": true,
}

// mayBeLeftOut reports whether b binds what an evaluation may leave out, for a
// member of a specialization. The arm of "(i <= 0) ? 0 : $bits(C#(i-1)::A)" that
// is not taken is not evaluated (LRM 11.3.5), and working out all the same what
// the type of the arm does not need would go on without end.
func (b *binder) mayBeLeftOut() bool {
	return b.optional > 0 && b.env != nil && b.env.chain != nil && b.env.chain.probe == nil
}

// sizeLater reports whether the first of args, those of a call of one of
// sizeQueries, is to be worked out only when the call is evaluated: it may be
// left out, or it is a type in a constant function that works out a member of a
// specialization, where a statement may be left out too.
func (b *binder) sizeLater(args []ast.Expr) bool {
	if len(args) == 0 || b.env == nil || b.env.chain == nil || b.env.chain.probe != nil {
		return false
	}
	if b.mayBeLeftOut() {
		_, empty := args[0].(*ast.Empty)
		_, named := args[0].(*ast.NamedArg)
		return !empty && !named
	}
	if b.env.cur == nil {
		return false
	}
	switch a := args[0].(type) {
	case *ast.TypeExpr, *ast.TypeRef:
		return true
	case *ast.TypeOrExpr:
		return b.scope.ClassifyName(a) == NameType
	}
	return false
}

// systemCall binds a call of a system function (LRM 20, 21). Arguments are
// self-determined; some, like $bits, accept a type.
func (b *binder) systemCall(e ast.Expr, name string, args []ast.Expr) BoundExpr {
	n := &BCall{exprInfo: exprInfo{Invalid, e}, Name: name}
	if sizeQueries[name] && b.sizeLater(args) {
		n.typ = typeInt
		n.Args = append([]BoundExpr{&laterType{exprInfo{Invalid, args[0]}, b.scope}}, b.bindArgsSelf(args[1:])...)
		return n
	}
	n.Args = b.bindSystemArgs(name, args)
	first := Type(Invalid)
	if len(n.Args) > 0 {
		first = n.Args[0].Type()
		if tr, ok := n.Args[0].(*BTypeRef); ok {
			first = tr.T
		}
	}
	b.systemArguments(name, args, n.Args)
	b.systemArity(e, name, args)
	b.systemNameRules(e, name, args, n.Args)
	// A query of an object can run at simulation time, but a dynamically
	// sized type identifier is illegal even then (LRM 20.7).
	if sizeQueries[name] && name != "$bits" && len(n.Args) > 0 {
		if _, isType := n.Args[0].(*BTypeRef); isType {
			// A string has one dimension but its length can vary (LRM 6.16, 20.7).
			t := b.argType(n)
			if Resolve(t) == String || dynamicArrayQueryType(t) {
				b.fixedArrayQueryType(n, t)
			}
		} else if len(n.Args) == 2 && (b.env == nil || b.env.cur == nil) {
			b.checkQueryDimension(n)
		}
	}
	if name == "$cast" && len(args) == 2 {
		dest := args[0]
		bad := !isLvalueExpr(dest)
		if id, ok := dest.(*ast.Ident); ok && !bad {
			if sym := b.scope.Lookup(id.Name).Symbol; sym != nil && (sym.Kind == SymEnumMember || sym.Kind == SymParameter) {
				bad = true
			}
		}
		if bad {
			b.errorf(diag.CodeInvalidExpression, "6.24.2", dest.Pos(), "the destination of $cast is a variable")
		}
	}
	if name == "$bits" && !IsInvalid(first) && bitsOverInt(first) {
		// Reported where the call is bound, so that a call no evaluation
		// reaches (an assignment's, a task's argument) is reported too.
		b.bitsOverLimit(e, first)
	}
	switch name {
	case "$signed", "$unsigned":
		if IsIntegral(first) {
			w, _ := Bits(first)
			n.typ = intT(w, name == "$signed", IsFourState(first))
		}
	case "$clog2", "$bits", "$size", "$left", "$right", "$low", "$high", "$increment", "$dimensions",
		"$unpacked_dimensions", "$countones", "$countbits", "$onehot", "$onehot0", "$isunknown", "$cast",
		"$test$plusargs", "$value$plusargs", "$isunbounded", "$rtoi", "$fopen", "$feof", "$fgetc", "$sscanf", "$fscanf", "$ferror":
		n.typ = typeInt
		if name == "$onehot" || name == "$onehot0" || name == "$isunknown" || name == "$isunbounded" {
			n.typ = intT(1, false, false)
		}
	case "$display", "$displayb", "$displayh", "$displayo", "$write", "$writeb", "$writeh", "$writeo",
		"$strobe", "$strobeb", "$strobeh", "$strobeo", "$monitor", "$monitorb", "$monitorh", "$monitoro",
		"$fdisplay", "$fdisplayb", "$fdisplayh", "$fdisplayo", "$fwrite", "$fwriteb", "$fwriteh", "$fwriteo",
		"$finish", "$stop", "$exit", "$readmemb", "$readmemh", "$writememb", "$writememh", "$fclose", "$fflush":
		n.typ = Void // system tasks, which give no value (LRM 20.1)
	case "$random":
		n.typ = typeInt
	case "$urandom", "$urandom_range":
		n.typ = intT(32, false, false)
	case "$time":
		n.typ = typeTime
	case "$stime":
		n.typ = intT(32, false, false)
	case "$realtime", "$itor", "$bitstoreal", "$sqrt", "$pow", "$exp", "$ln", "$log10", "$sin", "$cos", "$tan",
		"$asin", "$acos", "$atan", "$atan2", "$sinh", "$cosh", "$tanh", "$asinh", "$acosh", "$atanh",
		"$floor", "$ceil", "$hypot":
		n.typ = typeReal
	case "$realtobits":
		n.typ = intT(64, false, false)
	case "$shortrealtobits":
		n.typ = intT(32, false, false)
	case "$bitstoshortreal":
		// The 32-bit argument supplies the width even to operations
		// inside the bit pattern (LRM 20.5, 11.8.2).
		if len(n.Args) != 0 {
			widenTo(typeInt, n.Args[0])
		}
		n.typ = typeShortr
	case "$typename", "$sformatf", "$psprintf":
		n.typ = String
	}
	return n
}

func (b *binder) bindSystemArgs(name string, args []ast.Expr) []BoundExpr {
	if name == "$bits" && len(args) == 1 {
		if arg := b.bindBitsOperand(args[0]); arg != nil {
			return []BoundExpr{arg}
		}
	}
	return b.bindArgsSelf(args)
}

// bindBitsOperand can size a direct hierarchical member before the child
// exists. Bind its type in the child's instance without evaluating its value
// (LRM 20.6.2, 23.6).
func (b *binder) bindBitsOperand(arg ast.Expr) BoundExpr {
	if b.building || b.undecided() || b.displaced() {
		return nil
	}
	for paren, ok := arg.(*ast.Paren); ok; paren, ok = arg.(*ast.Paren) {
		arg = paren.X
	}
	sel, ok := arg.(*ast.MemberSelect)
	if !ok {
		return nil
	}
	id, ok := sel.X.(*ast.Ident)
	if !ok {
		return nil
	}
	inst := b.scope.Lookup(id.Name).Symbol
	if inst == nil || inst.Kind != SymInstance {
		return nil
	}
	path := []string{id.Name, sel.Member}
	sym, rest := b.scope.LookupPath(path)
	if sym == nil || len(rest) != 0 || !isValueKind(sym.Kind) {
		return nil
	}
	for env := b.env; env != nil; env = env.Instance {
		if env.BitsChild != nil {
			child, known := env.BitsChild(inst, sel.Member)
			if !known {
				return nil
			}
			if child == nil {
				b.errorf(diag.CodeNotConstant, "20.6.2", sel.Pos(), "the instance type of %s.%s is not known while evaluating $bits", id.Name, sel.Member)
				return bad(arg)
			}
			nb := &binder{m: b.m, scope: b.scope, env: child, tc: child.types(), building: b.building, quiet: b.quiet, outer: b.around()}
			x := nb.nameOf(sel, sym)
			b.set.AddAll(nb.diags())
			return x
		}
		if env.Instance == env {
			break
		}
	}
	return nil
}

// classBuiltinMethods are the methods every class has without declaring them
// (LRM 18.6, 18.8, 18.9, 18.13), callable unqualified from inside the class.
var classBuiltinMethods = map[string]bool{
	"randomize": true, "pre_randomize": true, "post_randomize": true,
	"rand_mode": true, "constraint_mode": true,
	"srandom": true, "get_randstate": true, "set_randstate": true,
}

// inClass reports whether s is, or is nested in, a class scope.
func (s *Scope) inClass() bool {
	for ; s != nil; s = s.Parent {
		if s.Kind == ScopeClass {
			return true
		}
	}
	return false
}

// checkQueryDimension rejects a variable-size dimension after the first,
// even in a procedural query (LRM 20.7.1). A runtime index is left alone.
func (b *binder) checkQueryDimension(n *BCall) {
	// Even a literal dimension is checked only in the generate blocks
	// that are instantiated (LRM 27.4, 27.5). See Instance.CheckValues.
	if decided(b.scope) && b.env.instanceOf() == nil {
		return
	}
	t := b.argType(n)
	if !dynamicArrayQueryType(t) {
		return
	}
	// The dimension expression need not be constant (LRM 20.7).
	probe := *b
	probe.set = diag.Set{}
	probe.quiet = true
	// The default may select a different dimension in every instance.
	// CheckValues will supply overrides and generate indices (LRM 23.10, 27.4).
	if probe.env == nil || probe.env.plain() {
		probe.env = &Env{open: true}
	}
	defer probe.evaluation()()
	dim, ok := probe.evalInt(n.Args[1])
	if ok {
		b.invalidQueryDimension(n, t, dim)
	}
}

// invalidQueryDimension also checks the actual index inside a constant
// function, where a bound call can run with different indices (LRM 20.7.1).
func (b *binder) invalidQueryDimension(n *BCall, t Type, dim int64) bool {
	if dim <= 1 {
		return false
	}
	seen := make(map[Type]bool)
	for i := int64(1); i < dim; i++ {
		if seen[t] {
			return false
		}
		seen[t] = true
		elem, _, array := arrayElemIndex(t)
		if !array {
			return false
		}
		t = elem
	}
	switch Resolve(t).(type) {
	case *DynamicArray, *Queue, *AssocArray:
		b.errorf(diag.CodeInvalidExpression, "20.7.1", n.src.Pos(), "%s cannot query variable-size dimension %d after the first dimension", n.Name, dim)
		return true
	}
	return false
}

// arrayElemIndex gives an unpacked array type's element type and the type of
// its indices (an associative array's index type, int for any other), or ok
// false for any other type.
func arrayElemIndex(t Type) (elem, index Type, ok bool) {
	switch t := Resolve(t).(type) {
	case *UnpackedArray:
		return t.Elem, typeInt, true
	case *DynamicArray:
		return t.Elem, typeInt, true
	case *Queue:
		return t.Elem, typeInt, true
	case *AssocArray:
		if t.Index == nil {
			return t.Elem, typeInt, true
		}
		return t.Elem, t.Index, true
	}
	return nil, nil, false
}

// arrayMethodWith binds an array method called with a "with (expr)" clause
// (LRM 7.12.4): the clause sees an iterator, "item" unless the call names it
// ("find(x) with (x > 2)"), of the element type, and "item.index" of the
// index type. It returns nil for any other call.
func (b *binder) arrayMethodWith(e *ast.Call, f *ast.MemberSelect, recv BoundExpr) BoundExpr {
	if e.With == nil {
		return nil
	}
	elem, index, ok := arrayElemIndex(recv.Type())
	if !ok {
		return nil
	}
	// "find(x, i)" names the iterator and the method that gives its index
	// (IEEE 1800-2023 7.12.4).
	if len(e.Args) > 2 {
		return nil
	}
	for _, a := range e.Args {
		if _, isIdent := a.(*ast.Ident); !isIdent {
			return nil
		}
	}
	name := iteratorNames(e)[0]
	m := b.m
	m.iterMu.Lock()
	if m.iterScopes == nil {
		m.iterScopes = map[*ast.Call]*Scope{}
	}
	sc := m.nodes[e] // one that an enum in the clause made (see holderScope)
	if sc == nil {
		sc = m.iterScopes[e]
	}
	if sc == nil {
		sc = m.newScope(ScopeBlock, "", b.scope, nil)
		m.declare(sc, SymLoopVar, name, e, nil)
		m.iterScopes[e] = sc
	}
	iter := sc.syms[key(name)]
	idx := m.iterIndexOf(iter)
	m.iterMu.Unlock()
	tc := b.cache()
	release := b.claim(tc)
	// In the shared cache the first types stand, so that they stay the same
	// objects; an instance's own cache takes each call's.
	if _, ok := cached(b, tc, symTypes, iter); !ok || tc.shared == nil {
		keep(b, tc, symTypes, iter, elem)
		keep(b, tc, symTypes, idx, index)
	}
	release()
	var with BoundExpr
	b.withScope(sc, func() { with = b.bindSelf(e.With) })
	n := &BCall{exprInfo: exprInfo{Invalid, e}, Name: f.Member, Method: f.Member, Recv: recv, With: with, Iter: iter, IterIndex: idx}
	switch f.Member {
	case "sum", "product", "and", "or", "xor":
		if with != nil {
			n.typ = with.Type() // the clause's type (LRM 7.12.3)
		}
	case "find_index", "find_first_index", "find_last_index", "unique_index":
		n.typ = &Queue{Elem: index, Bound: -1}
	case "sort", "rsort":
		n.typ = Void
	case "map":
		if with != nil {
			n.typ = mapped(Resolve(recv.Type()), with.Type()) // IEEE 1800-2023 7.12.5
		}
	default:
		n.typ = builtinMethodType(Resolve(recv.Type()), f.Member)
	}
	return n
}

// mapped is the type map() returns: the shape of the array it is called on,
// with elements of the type of its "with" expression.
//
// An expression over two-state elements is given a two-state type, since the
// literals in it would otherwise make the result unassignable to an array like
// the source, as the standard's own examples do.
func mapped(array, elem Type) Type {
	if src, _, ok := arrayElemIndex(array); ok {
		from, okFrom := Resolve(src).(*Integral)
		to, okTo := Resolve(elem).(*Integral)
		switch {
		case !okFrom || !okTo || from.FourState():
		case from.Width() == to.Width():
			elem = src
		default:
			elem = &Integral{Base: BaseBit, Signed: to.Signed, HasRange: true, Range: Range{Left: to.Width() - 1}}
		}
	}
	switch t := array.(type) {
	case *UnpackedArray:
		c := *t
		c.Elem = elem
		return &c
	case *DynamicArray:
		c := *t
		c.Elem = elem
		return &c
	case *Queue:
		c := *t
		c.Elem = elem
		return &c
	case *AssocArray:
		c := *t
		c.Elem = elem
		return &c
	}
	return Invalid
}

// numericArguments are the system functions of numbers: every argument must be
// one (LRM 20.8). fileDescriptors take the descriptor of an open file first
// (LRM 21.3).
var (
	numericArguments = map[string]bool{
		"$sqrt": true, "$pow": true, "$exp": true, "$ln": true, "$log10": true, "$sin": true, "$cos": true, "$tan": true,
		"$asin": true, "$acos": true, "$atan": true, "$atan2": true, "$sinh": true, "$cosh": true, "$tanh": true,
		"$asinh": true, "$acosh": true, "$atanh": true, "$floor": true, "$ceil": true, "$hypot": true,
		"$itor": true, "$rtoi": true, "$clog2": true, "$signed": true, "$unsigned": true,
	}
	fileDescriptors = map[string]bool{"$fclose": true, "$feof": true, "$fgetc": true, "$ungetc": true, "$fflush": true, "$ferror": true, "$ftell": true, "$rewind": true}
)

// systemArguments reports the arguments of a system function that cannot be
// what it takes: a handle or a string where a number is wanted.
func (b *binder) systemArguments(name string, src []ast.Expr, args []BoundExpr) {
	numeric, file := numericArguments[name], fileDescriptors[name]
	if !numeric && !file {
		return
	}
	for i, a := range args {
		if i >= len(src) || file && i > 0 {
			break
		}
		t := Resolve(a.Type())
		if _, isType := a.(*BTypeRef); isType || IsInvalid(t) || isTypeParam(t) {
			continue
		}
		switch {
		case file && !IsIntegral(t):
			b.errorf(diag.CodeIncompatibleTypes, "21.3", src[i].Pos(), "%s takes an integer file descriptor, not %s", name, a.Type())
		case numeric && !IsNumeric(t):
			b.errorf(diag.CodeIncompatibleTypes, "20.8", src[i].Pos(), "%s takes a number, not %s", name, a.Type())
		}
	}
}

// randModeRules checks "obj.var.rand_mode(on)": it applies to a random
// variable (LRM 18.8) and takes one argument.
func (b *binder) randModeRules(e *ast.Call, recv BoundExpr) {
	if len(e.Args) > 1 {
		b.errorf(diag.CodeArgumentCount, "18.8", e.Pos(), "rand_mode takes at most 1 argument, not %d", len(e.Args))
	}
	var sym *Symbol
	switch r := recv.(type) {
	case *BMember:
		sym = r.Sym
	case *BName:
		sym = r.Sym
	}
	if sym == nil {
		return
	}
	if v, ok := sym.Decl.(*ast.Variable); ok && sym.Scope != nil && sym.Scope.Kind == ScopeClass && !v.IsRand && !v.IsRandC {
		b.errorf(diag.CodeInvalidExpression, "18.8", e.Pos(), "%q is not a random variable, so rand_mode does not apply", v.Name)
	}
}

// scopeRandomizeArgs checks the arguments of "std::randomize(v, w)": each is a
// variable to give a random value (LRM 18.12).
func (b *binder) scopeRandomizeArgs(e *ast.Call) {
	for _, a := range e.Args {
		if !isLvalueExpr(a) {
			b.errorf(diag.CodeInvalidExpression, "18.12", a.Pos(), "std::randomize takes variables, not an expression")
		}
	}
}

// processMethods are the methods of the built-in process class (LRM 9.7).
var processMethods = map[string]bool{
	"self": true, "status": true, "kill": true, "await": true, "suspend": true, "resume": true,
	"srandom": true, "get_randstate": true, "set_randstate": true,
}
