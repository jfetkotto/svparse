package sema

import (
	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
	"github.com/jfetkotto/svparse/v2/internal/ident"
)

// What the name check reports of class members that need themselves through a
// specialization (see specChain): from the declarations, whatever is asked of
// them, and at each reference for what only its values show.

// specializationRules reports the typedef or class parameter sym, declared at
// at in a class, if it is defined in terms of itself through a specialization
// in a way the declarations of the typedefs alone do not show
// (selfReferenceRules): through a parameter the specialization leaves at its
// default, or the type of a variable or function. A type is declared before it
// is referred to (LRM 6.18), so one that needs itself is none. In "class C
// #(int i, int W = $bits(C#(i+1)::A)); typedef logic [W:0] A;" that is said of
// W, whose default no reference can use, and not of A, which is a type where W
// is given. Whether a default is needed depends on what each reference gives a
// value, so once the declarations show that there may be a cycle, the type is
// worked out to see.
func (c *nameChecker) specializationRules(sym *Symbol, at ast.Position) {
	if sym.Scope == nil || sym.Scope.Kind != ScopeClass || !c.mayLoop(sym) {
		return
	}
	what := "type " + sym.Name
	if _, ok := sym.Decl.(*ast.Parameter); ok {
		what = "parameter " + sym.Name
	}
	if c.m.loopsItself(sym, false) {
		c.set.Add(diag.Diagnostic{Code: diag.CodeInvalidType, Clause: "6.18", Severity: diag.Error, Range: at,
			Message: what + " is defined in terms of itself"})
	}
}

// probeParam works out the type of the class parameter sym, declared as p, or
// its default if it is a type parameter, and the types that the default
// of a value parameter names.
func (b *binder) probeParam(sym *Symbol, p *ast.Parameter) {
	if !b.env.chain.probe.follow(probeRef{sym: sym}, true) {
		return
	}
	defer b.env.chain.probe.done()
	if p.Type.Name != "type" {
		b.varType(&p.Type, p.UnpackedDims)
		if p.DefaultExpr != nil && !ParamIsLocal(sym) {
			b.bindSelf(p.DefaultExpr)
		}
	} else if p.DefaultExpr != nil {
		b.typeFromName(p.DefaultExpr)
	}
}

// classParamLoops is specializationRules for the parameter p of the class of
// scope s, whose type, or default as a type parameter, a specialization needs:
// "class C #(int i, type T = C#(i+1)::A);".
func (c *nameChecker) classParamLoops(s *Scope, p *ast.Parameter) {
	if s == nil || s.Kind != ScopeClass || c.suppress > 0 || p.Type.Name == "type" && p.DefaultExpr == nil {
		return
	}
	if sym, ok := s.Own(p.Name); ok && sym.Decl == ast.Decl(p) {
		c.specializationRules(sym, p.Pos())
	}
}

// mayLoop reports whether the declaration of sym leads to a cycle through
// types, parameters, variables or functions, whatever the parameters are
// given. Each declaration is looked at once.
func (c *nameChecker) mayLoop(sym *Symbol) bool {
	if r, ok := c.loops[sym]; ok {
		return r
	}
	if c.loops == nil {
		c.loops = map[*Symbol]bool{}
	}
	c.loops[sym] = true // what it says to a walk that comes back to it
	r := false
	for _, ref := range references(sym.Scope, sym.Decl) {
		r = c.mayLoop(ref) || r
	}
	c.loops[sym] = r
	return r
}

// typedefValues reports, for the type t written in s, "C#(8)::A", what working
// it out with these values runs into and the declaration of A does not show
// (binder.answered). Whoever asks for the type first is told too, but only
// they are.
func (c *nameChecker) typedefValues(s *Scope, t *ast.Type) {
	if len(t.QualifierOverrides) == 0 && len(t.ScopeOverrides) == 0 || c.suppress > 0 || inGenericClass(s) {
		return
	}
	sym := s.LookupQualifiedAt(append(splitQual(t.PackageQualifier), t.Name), t.Position).Symbol
	if sym == nil || sym.Kind != SymTypedef || !c.mayLoop(sym) {
		return
	}
	b := &binder{m: c.m, scope: s, quiet: true}
	b.overriddenTypedef(t, sym)
	for _, d := range b.diags() {
		if d.Range == t.Position && (d.Code == diag.CodeConstantLimit || d.Code == diag.CodeInvalidType) {
			c.set.Add(d)
		}
	}
}

// valueLoop reports the localparam p of the class of scope s if its value
// needs itself whatever the parameters are, "localparam int V = C#(i+1)::V;":
// its value is a constant expression (LRM 6.20.1), which that is not. Only
// operands that are always evaluated are followed, so not the arms of a
// conditional, which may end it, or a function's body.
func (c *nameChecker) valueLoop(s *Scope, p *ast.Parameter) {
	if s == nil || s.Kind != ScopeClass || c.suppress > 0 || p.Type.Name == "type" || p.DefaultExpr == nil {
		return
	}
	sym, ok := s.Own(p.Name)
	if !ok || sym.Decl != ast.Decl(p) || !ParamIsLocal(sym) || !c.mayLoop(sym) {
		return
	}
	seen := map[*Symbol]bool{}
	var leads func(of *Symbol) bool
	leads = func(of *Symbol) bool {
		for _, ref := range operandParams(of) {
			if ref == sym {
				return true
			}
			if !seen[ref] {
				seen[ref] = true
				if leads(ref) {
					return true
				}
			}
		}
		return false
	}
	if leads(sym) {
		b := &binder{m: c.m, scope: s}
		b.dependsOnItself(sym)
		c.set.AddAll(b.diags())
	}
}

// operandParams are the local value parameters whose values that of the
// parameter of always needs. Every operand is evaluated but those that "&&", "||",
// "->" and "?:" may leave out (LRM 11.3.5) and the argument of a type query
// such as $bits (LRM 20.6.2). What the body of a function needs depends on its
// arguments, and what is done with a value in a method or a "with" clause on
// the array, so they are not looked at.
func operandParams(of *Symbol) []*Symbol {
	s := of.Scope
	var out []*Symbol
	add := func(sym *Symbol) {
		if sym != nil && sym.Kind == SymParameter && ParamIsLocal(sym) && sym.Scope != nil {
			if p, ok := sym.Decl.(*ast.Parameter); ok && p.DefaultExpr != nil {
				out = append(out, sym)
			}
		}
	}
	var visit func(depth int, list ...ast.Expr)
	visit = func(depth int, list ...ast.Expr) {
		if depth > maxBindDepth {
			return
		}
		for _, e := range list {
			switch x := e.(type) {
			case *ast.Paren:
				visit(depth+1, x.X)
			case *ast.Unary:
				visit(depth+1, x.X)
			case *ast.Binary:
				visit(depth+1, x.X)
				if x.Op != "&&" && x.Op != "||" && x.Op != "->" {
					visit(depth+1, x.Y)
				}
			case *ast.Conditional:
				visit(depth+1, x.Cond)
			case *ast.Inside:
				visit(depth+1, x.X)
				visit(depth+1, x.Ranges...)
			case *ast.ValueRange:
				visit(depth+1, x.Lo, x.Hi)
			case *ast.Concat:
				visit(depth+1, x.Elems...)
			case *ast.Streaming:
				visit(depth+1, x.Elems...)
			case *ast.Replicate:
				visit(depth+1, x.Count)
				visit(depth+1, x.Elems...)
			case *ast.AssignPattern:
				visit(depth+1, x.Items...)
			case *ast.PatternItem:
				visit(depth+1, x.Value)
			case *ast.Cast:
				visit(depth+1, x.X)
			case *ast.Index:
				visit(depth+1, x.X, x.Index)
			case *ast.RangeSelect:
				visit(depth+1, x.X, x.Left, x.Right)
			case *ast.MemberSelect:
				visit(depth+1, x.X)
			case *ast.Call:
				switch f := x.Func.(type) {
				case *ast.Ident:
					if typeQueries[f.Name] {
						continue
					}
				case *ast.ScopedName:
				default:
					continue
				}
				visit(depth+1, x.Args...)
			case *ast.NamedArg:
				visit(depth+1, x.Value)
			case *ast.Ident:
				if sym := s.LookupAt(x.Name, x.Pos()).Symbol; !mayMeanOuter(sym, of, x) {
					add(sym)
				}
			case *ast.ScopedName:
				if path, ok := scopedPath(x); ok {
					add(s.LookupQualified(path).Symbol)
				}
			}
		}
	}
	visit(0, of.Decl.(*ast.Parameter).DefaultExpr)
	return out
}

// mayMeanOuter reports whether the name x, written in the value of the
// parameter of and found to be sym, is written before sym's declaration ends
// and is declared further out too, or imported or inherited. Only what is declared before a reference is visible
// to it (LRM 26.3), so x is then that other declaration: in "localparam int W
// = 3; class C; localparam int W = W + 1; endclass" the W of C is 4.
func mayMeanOuter(sym, of *Symbol, x *ast.Ident) bool {
	if sym == nil || sym.Scope == nil {
		return false
	}
	at, p := x.Pos(), sym.Decl.Pos()
	if sym != of && at.File == p.File && at.Expansion == nil && p.Expansion == nil && (p.EndLine < at.Line || p.EndLine == at.Line && p.EndCharacter <= at.Character) {
		return false
	}
	k := key(x.Name)
	for sc, n := sym.Scope, 0; sc != nil && n < 10000; sc, n = sc.Parent, n+1 {
		if other, ok := sc.syms[k]; ok && other != sym {
			return true
		}
		if r, ok := sc.imported(x.Name, 0, nil); ok && r.Symbol != sym {
			return true
		}
		if sc.Kind == ScopeClass {
			if other, ok := sc.model().inheritedMember(sc, x.Name, nil); ok && other != sym {
				return true
			}
		}
	}
	return false
}

// baseLoop reports a value or type that the class cl, declared in s, gives its
// base class and that needs itself through a type: in "class C #(int i) extends
// B#(C#(i+1)::A);", with "typedef T A;" in B, the A of any C is the A of
// another (LRM 6.18, 8.25). An A that needs nothing cl gives its base is one
// whatever the base is specialized with.
func (c *nameChecker) baseLoop(cl *ast.Class) {
	cs, ok := c.m.ScopeOf(cl)
	if !ok || c.suppress > 0 {
		return
	}
	for param, e := range c.m.baseValues(cs) {
		if !c.mayLoopThroughBase(baseParam{cs, param}) {
			continue
		}
		seen := map[baseParam]bool{}
		var leads func(of baseParam) bool
		leads = func(of baseParam) bool {
			for _, ref := range c.m.baseParamsIn(of.class, c.m.baseValues(of.class)[of.param], nil) {
				if ref == (baseParam{cs, param}) {
					return true
				}
				if !seen[ref] {
					seen[ref] = true
					if leads(ref) {
						return true
					}
				}
			}
			return false
		}
		c.m.baseParamsIn(cs, e, func(name string, at ast.Position, refs []baseParam) {
			for _, ref := range refs {
				if ref == (baseParam{cs, param}) || leads(ref) {
					c.set.Add(diag.Diagnostic{Code: diag.CodeInvalidType, Clause: "6.18", Severity: diag.Error, Range: at,
						Message: "type " + name + " is defined in terms of itself"})
					return
				}
			}
		})
	}
}

// mayLoopThroughBase reports whether the value that p stands for leads to a
// cycle, its own or another. Each value is looked at once, so that a long line
// of classes that end is not followed again from every one of them.
func (c *nameChecker) mayLoopThroughBase(p baseParam) bool {
	if r, ok := c.baseLoops[p]; ok {
		return r
	}
	if c.baseLoops == nil {
		c.baseLoops = map[baseParam]bool{}
	}
	c.baseLoops[p] = true // what it says to a walk that comes back to it
	r := false
	for _, ref := range c.m.baseParamsIn(p.class, c.m.baseValues(p.class)[p.param], nil) {
		r = c.mayLoopThroughBase(ref) || r
	}
	c.baseLoops[p] = r
	return r
}

// baseParam is the parameter param of the base class of the class with scope
// class, which the extends clause of that gives a value.
type baseParam struct {
	class *Scope
	param *Symbol
}

// baseValues are the values the extends clause of the class with scope cs
// gives the parameters of its base class.
func (m *Model) baseValues(cs *Scope) map[*Symbol]ast.Expr {
	cl, ok := cs.nodeClass()
	if !ok || cl.IsInterfaceClass || len(cl.ExtendsTypes) == 0 || len(cl.ExtendsTypes[0].ParamOverrides) == 0 || cs.Parent == nil {
		return nil
	}
	base := m.superScope(cs)
	if base == nil {
		return nil
	}
	bc, ok := base.nodeClass()
	if !ok {
		return nil
	}
	out := map[*Symbol]ast.Expr{}
	for i, ov := range cl.ExtendsTypes[0].ParamOverrides {
		for j := range bc.Params {
			if ov.Name == "" && i == j || ov.Name != "" && ident.Same(ov.Name, bc.Params[j].Name) {
				if p, ok := base.Own(bc.Params[j].Name); ok && ov.ValueExpr != nil {
					out[p] = ov.ValueExpr
				}
			}
		}
	}
	return out
}

// baseParamsIn are the parameters of base classes that e, a value the extends
// clause of the class with scope s gives, needs: for each type of a class it
// names, "C#(2)::A", those that the type is made of. A value it names may be
// one that a conditional leaves out. found, if set, is
// called with each such member and where it is named.
func (m *Model) baseParamsIn(s *Scope, e ast.Expr, found func(name string, at ast.Position, refs []baseParam)) []baseParam {
	if e == nil {
		return nil
	}
	var out []baseParam
	member := func(path []string, at ast.Position) {
		class, sym := lookupPath(s, path[:len(path)-1]), lookupPath(s, path)
		if class == nil || class.Kind != SymClass || class.Child == nil || sym == nil || !sym.Kind.IsType() {
			return
		}
		given := m.baseValues(class.Child)
		if len(given) == 0 {
			return
		}
		var refs []baseParam
		seen := map[*Symbol]bool{}
		var walk func(sym *Symbol)
		walk = func(sym *Symbol) {
			if seen[sym] {
				return
			}
			seen[sym] = true
			if given[sym] != nil {
				refs = append(refs, baseParam{class.Child, sym})
			}
			if sym.Kind == SymTypedef {
				for _, ref := range refsIn(sym.Scope, definition(sym)) {
					walk(ref)
				}
			}
		}
		walk(sym)
		if found != nil {
			found(sym.Name, at, refs)
		}
		out = append(out, refs...)
	}
	ast.Inspect(e, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.Type:
			if x.PackageQualifier != "" {
				segs := splitQual(x.PackageQualifier)
				member(append(segs[:len(segs):len(segs)], x.Name), x.Position)
			}
		case *ast.ScopedName:
			if path, ok := scopedPath(x); ok && len(path) > 1 {
				member(path, x.Pos())
			}
		}
		return true
	})
	return out
}
