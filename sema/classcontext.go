package sema

import (
	"fmt"
	"slices"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
	"github.com/jfetkotto/svparse/v2/internal/ident"
)

// This file checks where "this", "super" and the members of an instance may
// be named: LRM 8.10 (static methods), 8.11 (this), 8.13 (extends) and 8.15
// (super).

// enclosingClass is the scope of the class around s, or nil.
func enclosingClass(s *Scope) *Scope {
	for i := 0; s != nil && i < 10000; s, i = s.Parent, i+1 {
		if s.Kind == ScopeClass {
			return s
		}
	}
	return nil
}

// extendsRules checks the "extends" clause of a class: what it names is a
// class, other than the class itself, and the chain of bases does not lead
// back to it (LRM 8.13). It also reports "super" in a class with no base
// (LRM 8.15). The class named is compared after typedefs are followed, as
// superScope follows them, so "typedef A T; class A extends T" is the class
// extending itself and not a class without a base.
func (c *checker) extendsRules(cs *Scope, cl *ast.Class) {
	if cs == nil || cs.Parent == nil {
		return
	}
	if cl.Extends == "" {
		if !cl.IsInterfaceClass {
			c.noSuper(cl)
		}
		return
	}
	if cl.IsInterfaceClass || len(cl.ExtendsTypes) == 0 {
		return
	}
	t := cl.ExtendsTypes[0]
	if t.PackageQualifier == "" {
		sym := cs.Parent.Lookup(t.Name).Symbol
		if sym == nil || sym.Kind == SymTypeParam {
			return
		}
		if c.m.classOf(sym, 0) == nil {
			c.errorf(diag.CodeClassRule, "8.13", cl.Pos(), "class %q extends %q, which is not a class", cl.Name, t.Name)
			return
		}
	}
	base := c.m.extendsClass(cs)
	switch {
	case base == nil:
		return
	case base.Child == cs:
		c.errorf(diag.CodeClassRule, "8.13", cl.Pos(), "class %q extends itself", cl.Name)
		return
	}
	if c.m.onBaseCycle(cs) {
		c.errorf(diag.CodeClassRule, "8.13", cl.Pos(), "class %q is its own base class through its chain of bases", cl.Name)
		return
	}
	c.chaining(cs, cl)
}

// constructor is the "new" a class declares, or nil.
func constructor(cl *ast.Class) *ast.Function {
	for _, d := range cl.Body {
		if f, ok := d.(*ast.Function); ok && f.Name == "new" && f.Scope == "" {
			return f
		}
	}
	return nil
}

// chaining reports a class whose base constructor takes arguments that the
// derived constructor does not pass on: neither "extends Base(args)" nor a
// "super.new(args)" call supplies them (LRM 8.17).
func (c *checker) chaining(cs *Scope, cl *ast.Class) {
	sc := c.m.superScope(cs)
	if sc == nil {
		return
	}
	base, ok := sc.Node.(*ast.Class)
	if !ok || len(cl.ExtendsArgExprs) > 0 {
		return
	}
	bnew := constructor(base)
	if bnew == nil || bnew.DefaultArgs {
		return
	}
	need := false
	for _, a := range inheritedArgs(bnew.Args) {
		if a.DefaultExpr == nil {
			need = true
		}
	}
	if !need {
		return
	}
	dnew := constructor(cl)
	if dnew != nil && (dnew.DefaultArgs || dnew.Prototype) {
		return // an extern constructor has its body, and its super.new, elsewhere
	}
	if dnew != nil {
		called := false
		for _, st := range dnew.Stmts {
			ast.Inspect(st, func(x ast.Node) bool {
				if m, ok := x.(*ast.MemberSelect); ok && m.Member == "new" {
					if _, isSuper := m.X.(*ast.Super); isSuper {
						called = true
					}
				}
				return !called
			})
		}
		if called {
			return
		}
	}
	at := cl.Pos()
	if dnew != nil {
		at = dnew.Pos()
	}
	c.errorf(diag.CodeArgumentCount, "8.17", at, "the constructor of base class %q needs arguments that class %q does not pass", base.Name, cl.Name)
}

// noSuper reports each "super" in the methods of a class that has no base.
func (c *checker) noSuper(cl *ast.Class) {
	for _, d := range cl.Body {
		var body []ast.Stmt
		switch n := d.(type) {
		case *ast.Function:
			body = n.Stmts
		case *ast.Task:
			body = n.Stmts
		default:
			continue
		}
		for _, st := range body {
			ast.Inspect(st, func(x ast.Node) bool {
				if _, nested := x.(*ast.Class); nested {
					return false
				}
				if _, ok := x.(*ast.Super); ok {
					c.errorf(diag.CodeClassRule, "8.15", x.Pos(), "\"super\" is used in class %q, which has no base class", cl.Name)
				}
				return true
			})
		}
	}
}

// thisRules reports "this" outside a class method, or in a static one (LRM
// 8.11, 8.10), and an instance property named in a static method.
func (c *checker) thisRules(s *Scope, static bool, body []ast.Stmt) {
	cls := enclosingClass(s)
	if cls == nil || static {
		for _, st := range body {
			ast.Inspect(st, func(x ast.Node) bool {
				if _, ok := x.(*ast.This); ok {
					if cls == nil {
						c.errorf(diag.CodeClassRule, "8.11", x.Pos(), "\"this\" is only available inside a class method")
					} else {
						c.errorf(diag.CodeClassRule, "8.10", x.Pos(), "\"this\" is not available in a static method")
					}
				}
				return true
			})
		}
	}
	if cls == nil || !static {
		return
	}
	// Names declared inside the method hide a property of the same name.
	local := map[string]bool{}
	for _, st := range body {
		ast.Inspect(st, func(x ast.Node) bool {
			switch v := x.(type) {
			case *ast.Variable:
				local[canonName(v.Name)] = true
			case *ast.Foreach:
				for _, name := range v.Vars {
					local[canonName(name)] = true
				}
			}
			return true
		})
	}
	for _, st := range body {
		ast.Inspect(st, func(x ast.Node) bool {
			switch v := x.(type) {
			case *ast.PatternItem:
				if v.Key != nil {
					return false // a member key is a name, not a use
				}
			case *ast.NamedArg:
				return false
			case *ast.Ident:
				if local[canonName(v.Name)] {
					return true
				}
				sym := s.Lookup(v.Name).Symbol
				if sym == nil || sym.Scope != cls || sym.Kind != SymVariable {
					return true
				}
				if d, ok := sym.Decl.(*ast.Variable); ok && !d.IsStatic && d.InitialExpr == nil {
					c.errorf(diag.CodeClassRule, "8.10", v.Pos(), "static method uses the instance property %q", v.Name)
				}
			}
			return true
		})
	}
}

// interfaceTargets reports an "implements" that names a class which is not an
// interface class, and an interface class that extends a class which is not
// one (LRM 8.26).
func (c *checker) interfaceTargets(cs *Scope, cl *ast.Class) {
	if cs == nil || cs.Parent == nil {
		return
	}
	for _, ref := range cl.ImplementsTypes {
		if _, bc := c.classRef(cs.Parent, ref); bc != nil && !bc.IsInterfaceClass {
			c.errorf(diag.CodeClassRule, "8.26", cl.Pos(), "class %q implements %q, which is not an interface class", cl.Name, ref.Name)
		}
	}
	if !cl.IsInterfaceClass {
		return
	}
	for _, ref := range cl.ExtendsTypes {
		if _, bc := c.classRef(cs.Parent, ref); bc != nil && !bc.IsInterfaceClass {
			c.errorf(diag.CodeClassRule, "8.26.2", cl.Pos(), "interface class %q extends %q, which is not an interface class", cl.Name, ref.Name)
		}
	}
}

// checkConstProperty reports an assignment to a "const" class property other
// than the one the constructor makes of a property declared without a value
// (LRM 8.20).
func (c *checker) checkConstProperty(ctx *stmtCtx, a *ast.Assign) {
	s := ctx.scope
	if s == nil || a.LHS == nil {
		return
	}
	var name string
	var owner *Scope
	own := false // the target is a property of the class the code is in
	switch l := a.LHS.(type) {
	case *ast.Ident:
		name = l.Name
		if sym := s.Lookup(name).Symbol; sym != nil && sym.Scope != nil && sym.Scope.Kind == ScopeClass {
			owner, own = sym.Scope, true
		}
	case *ast.MemberSelect:
		name = l.Member
		if _, ok := l.X.(*ast.This); ok {
			owner, own = enclosingClass(s), true
			break
		}
		x, _ := c.m.Query(s, l.X)
		if x == nil {
			return
		}
		cls, ok := Resolve(x.Type()).(*Class)
		if !ok {
			return
		}
		if sym := s.Lookup(cls.Name).Symbol; sym != nil {
			owner = sym.Child
		}
	}
	if owner == nil {
		return
	}
	var prop *ast.Variable
	for sc, i := owner, 0; sc != nil && prop == nil && i < baseChainLimit; sc, i = c.m.superScope(sc), i+1 {
		if cl, ok := sc.Node.(*ast.Class); ok {
			for _, d := range cl.Body {
				if v, ok := d.(*ast.Variable); ok && ident.Same(v.Name, name) {
					prop = v
				}
			}
		}
	}
	if prop == nil || !prop.Const {
		return
	}
	inCtor := ctx.sub != nil && ctx.sub.name == "new" && own && enclosingClass(s) == owner
	if inCtor && prop.InitialExpr == nil {
		return
	}
	c.errorf(diag.CodeAssignToConstant, "8.19", a.Pos(), "%q is a const property and cannot be assigned here", name)
}

// outOfBlockRules checks a method defined outside its class, "function int
// C::f(...)", against the extern prototype in the class: the same return type,
// and the same number of arguments with the same names, directions and types
// (LRM 8.24). Types that are not built in are left to the type check, but
// for an argument type named alike in both, which must name the same
// declaration (see sameTypeDecl). body is the scope the method opens.
func (c *checker) outOfBlockRules(s, body *Scope, name, class string, ret ast.Type, args []ast.Arg, isFunc bool, at ast.Position) {
	sym := s.Lookup(class).Symbol
	if sym == nil {
		return
	}
	csym := c.m.classOf(sym, 0)
	if csym == nil {
		return
	}
	decl, ok := csym.Decl.(*ast.Class)
	if !ok {
		return
	}
	for _, d := range decl.Body {
		var pArgs []ast.Arg
		var pRet ast.Type
		switch p := d.(type) {
		case *ast.Function:
			if !sameName(p.Name, name) || !p.Prototype || p.Scope != "" || !isFunc {
				continue
			}
			pArgs, pRet = p.Args, p.ReturnType
		case *ast.Task:
			if !sameName(p.Name, name) || !p.Prototype || p.Scope != "" || isFunc {
				continue
			}
			pArgs = p.Args
		default:
			continue
		}
		if isFunc && builtinReturn(ret) && builtinReturn(pRet) && typeText(ret) != typeText(pRet) {
			c.errorf(diag.CodeClassRule, "8.24", at, "%s::%s returns %s, not %s as its extern declaration does", class, name, typeText(ret), typeText(pRet))
			return
		}
		pArgs, args = inheritedArgs(pArgs), inheritedArgs(args)
		if len(pArgs) != len(args) {
			c.errorf(diag.CodeClassRule, "8.24", at, "%s::%s has %d arguments, not the %d of its extern declaration", class, name, len(args), len(pArgs))
			return
		}
		for i := range args {
			switch {
			case pArgs[i].Name != "" && !sameName(args[i].Name, pArgs[i].Name):
				// A prototype may leave a name out (LRM A.2.7 footnote 28), and then
				// has none to match.
				c.errorf(diag.CodeClassRule, "8.24", at, "argument %q of %s::%s is %q in its extern declaration", args[i].Name, class, name, pArgs[i].Name)
				return
			case dir(args[i].Direction) != dir(pArgs[i].Direction):
				c.errorf(diag.CodeClassRule, "8.24", at, "argument %q of %s::%s has a different direction from its extern declaration", args[i].Name, class, name)
				return
			case builtinReturn(args[i].Type) && builtinReturn(pArgs[i].Type) && typeText(args[i].Type) != typeText(pArgs[i].Type):
				c.errorf(diag.CodeClassRule, "8.24", at, "argument %q of %s::%s is %s, not %s as in its extern declaration", args[i].Name, class, name, typeText(args[i].Type), typeText(pArgs[i].Type))
				return
			case !sameTypeDecl(csym.Child, &pArgs[i].Type, body, &args[i].Type):
				c.errorf(diag.CodeClassRule, "8.24", args[i].Type.Position, "type %s of argument %q of %s::%s is not the %s its extern declaration names", args[i].Type.Name, args[i].Name, class, name, args[i].Type.Name)
				return
			}
		}
		return
	}
}

// sameTypeDecl reports whether the type proto of a prototype, written in the
// class scope cs, and the type def of the out-of-block declaration, written in
// the scope body it opens, name the same declaration, as LRM 8.24 requires of
// every identifier the prototype refers to. The prototype sees only the class
// types declared above it, the out-of-block declaration all of them: in
// "extern function void f(T x); typedef real T;" with an outer T, the two Ts
// differ, whether the second is written T or C::T. Types of the same last
// name are compared, a qualified one by the declaration its qualifier leads
// to; one with parameter values is left to the type check.
func sameTypeDecl(cs *Scope, proto *ast.Type, body *Scope, def *ast.Type) bool {
	if cs == nil || body == nil || cs == body || !namesUserType(proto) || !namesUserType(def) ||
		proto.InterfacePort != "" || def.InterfacePort != "" || !sameName(proto.Name, def.Name) {
		return true
	}
	p, d := typeDecl(cs, proto), typeDecl(body, def)
	return p == nil || d == nil || p == d
}

// typeDecl is the declaration the type t, written in s, names: a bare name as
// LookupAt finds it, a qualified one through its qualifier. nil if there is
// none or it is a specialisation.
func typeDecl(s *Scope, t *ast.Type) *Symbol {
	if len(t.ParamOverrides) > 0 || len(t.QualifierOverrides) > 0 || len(t.ScopeOverrides) > 0 {
		return nil
	}
	if t.PackageQualifier != "" {
		return s.LookupQualifiedAt(append(splitQual(t.PackageQualifier), t.Name), t.Position).Symbol
	}
	return s.LookupAt(t.Name, t.Position).Symbol
}

// checkSpecialisation reports a class type written with a parameter list that
// makes no specialisation of the class sym (see badParameterList).
func (b *binder) checkSpecialisation(t *ast.Type, sym *Symbol) {
	if b.quiet {
		return
	}
	if d, bad := b.m.badParameterList(b.scope, sym, t.ParamOverrides, t.Pos()); bad {
		b.set.Add(d)
	}
}

// badParameterList is what is wrong with the list ovs, written in scope s at
// at, as the values of the parameters of the class sym (LRM 8.25: the rules
// are those of an instance, 23.10): values given both by order and by name (LRM
// 23.10.2), more values than the class has parameters, one for a parameter it
// does not have or that is local (LRM 6.20.4), two for one parameter (LRM
// 23.10.2.2), a type for a value or a value for a type (LRM 6.20.2, 6.20.3), or
// none for a parameter that has no default. Only the first is reported: what is
// said of the rest follows from it.
//
// Inside the class itself, or one derived from it, the bare name, for which ovs
// is nil, stands for the specialisation being built, so a value that is not
// given is left alone.
func (m *Model) badParameterList(s *Scope, sym *Symbol, ovs []ast.ParamOverride, at ast.Position) (diag.Diagnostic, bool) {
	cl, ok := sym.Decl.(*ast.Class)
	if !ok {
		return diag.Diagnostic{}, false
	}
	bad := func(code, clause string, at ast.Position, format string, args ...any) (diag.Diagnostic, bool) {
		return diag.Diagnostic{Code: code, Clause: clause, Severity: diag.Error, Range: at, Message: fmt.Sprintf(format, args...), Form: format}, true
	}
	var params []*ast.Parameter
	for i := range cl.Params {
		if !cl.Params[i].IsLocal {
			params = append(params, &cl.Params[i])
		}
	}
	for i := range ovs {
		if (ovs[i].Name == "") != (ovs[0].Name == "") {
			return bad(diag.CodeClassRule, "23.10.2", at, "the parameters of class %q are given values both by order and by name", cl.Name)
		}
	}
	given := map[*ast.Parameter]bool{}
	for i := range ovs {
		po := &ovs[i]
		var p *ast.Parameter
		if po.Name == "" {
			if i >= len(params) {
				return bad(diag.CodeClassRule, "8.25", at, "class %q has %d parameters, not %d", cl.Name, len(params), len(ovs))
			}
			p = params[i]
		} else if j := slices.IndexFunc(params, func(p *ast.Parameter) bool { return canonName(p.Name) == canonName(po.Name) }); j >= 0 {
			p = params[j]
		} else if sym.Child != nil && sym.Child.localParam(po.Name) {
			return bad(diag.CodeClassRule, "6.20.4", at, "parameter %q of class %q is local and cannot be given a value", po.Name, cl.Name)
		} else {
			return bad(diag.CodeClassRule, "23.10.2.2", at, "class %q has no parameter %q", cl.Name, po.Name)
		}
		if po.ValueExpr == nil {
			continue // ".p()" leaves the default (LRM 23.10.2.2)
		}
		if given[p] {
			return bad(diag.CodeClassRule, "23.10.2.2", at, "parameter %q of class %q is given a value more than once", p.Name, cl.Name)
		}
		given[p] = true
		if m.namesMayInherit(s, ovs[i:i+1]) {
			continue
		}
		isType := m.IsTypeExpr(s, po.ValueExpr)
		switch {
		case p.Type.Name != "type" && isType:
			return bad(diag.CodeClassRule, "6.20.2", at, "parameter %q of class %q takes a value, not a type", p.Name, cl.Name)
		case p.Type.Name == "type" && !isType && neverType(s, po.ValueExpr):
			return bad(diag.CodeClassRule, "6.20.3", at, "type parameter %q of class %q takes a type, not a value", p.Name, cl.Name)
		}
	}
	for _, p := range params {
		if !given[p] && ovs != nil {
			if d, bad := m.badClassDefault(sym.Child, p); bad {
				return d, true
			}
		}
		if p.DefaultExpr != nil || given[p] {
			continue
		}
		for ; s != nil && ovs == nil; s = s.Parent {
			for k, n := s, 0; k != nil && n < baseChainLimit; k, n = m.superScope(k), n+1 {
				if k.Node == ast.Node(cl) {
					return diag.Diagnostic{}, false
				}
			}
		}
		return bad(diag.CodeClassRule, "8.25", at, "parameter %q of class %q has no default and is not given a value", p.Name, cl.Name)
	}
	return diag.Diagnostic{}, false
}

// badClassDefault checks the selected value default in its declaring scope.
// A static property has an initializer the evaluator may read in a method,
// but even a const property is a variable (LRM 6.20.1, 8.19, 11.2.1).
// A type query need not read its value, but still needs access (LRM 8.23).
func (m *Model) badClassDefault(s *Scope, p *ast.Parameter) (diag.Diagnostic, bool) {
	if s == nil || p.Type.Name == "type" || p.DefaultExpr == nil {
		return diag.Diagnostic{}, false
	}
	var d diag.Diagnostic
	var visit func(ast.Expr, bool)
	visit = func(e ast.Expr, query bool) {
		ast.Inspect(e, func(n ast.Node) bool {
			if d.Code != "" {
				return false
			}
			var sym *Symbol
			switch x := n.(type) {
			case *ast.PatternItem:
				visit(x.Value, query)
				return false
			case *ast.TypeRef:
				visit(x.X, true)
				return false
			case *ast.Call:
				if id, ok := x.Func.(*ast.Ident); ok && typeQueries[id.Name] && len(x.Args) > 0 {
					visit(x.Args[0], true)
					for _, arg := range x.Args[1:] {
						visit(arg, query)
					}
					return false
				}
				return x.With == nil
			case *ast.Ident:
				sym = s.valueAt(x.Name, x.Pos(), x)
				if sym != nil && m.mayInherit(s, x.Name, x.Pos(), sym) {
					return false
				}
			case *ast.ScopedName:
				sym = scopedSymbol(s, x)
			default:
				return true
			}
			if sym == nil || !isProperty(sym) {
				return false
			}
			if !isStaticProperty(sym) && inScope(s.Parent, sym.Scope) {
				d = diag.Diagnostic{Code: diag.CodeClassRule, Clause: "8.23", Severity: diag.Error, Range: n.Pos(),
					Message: fmt.Sprintf("non-static property %q of the enclosing class requires a handle", sym.Name)}
			} else if !query {
				d = diag.Diagnostic{Code: diag.CodeNotConstant, Clause: "11.2.1", Severity: diag.Error, Range: n.Pos(),
					Message: fmt.Sprintf("%q is not a constant", sym.Name)}
			}
			return false
		})
	}
	visit(p.DefaultExpr, false)
	return d, d.Code != ""
}

// localParam reports whether s itself declares name as a parameter.
func (s *Scope) localParam(name string) bool {
	sym, ok := s.Own(name)
	return ok && (sym.Kind == SymParameter || sym.Kind == SymTypeParam)
}

// neverType reports whether e, written in s, is no type: it is written as none
// can be, or is the name of a value.
func neverType(s *Scope, e ast.Expr) bool {
	switch e := e.(type) {
	case *ast.TypeOrExpr:
		return neverType(s, e.X)
	case *ast.Paren:
		return neverType(s, e.X)
	case *ast.Ident:
		sym := s.valueAt(e.Name, e.Pos(), e)
		return sym != nil && isValueKind(sym.Kind)
	case *ast.Literal, *ast.Binary, *ast.Unary, *ast.Conditional, *ast.Concat, *ast.Replicate, *ast.Cast, *ast.Call:
		return true
	}
	return false
}
