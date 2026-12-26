package sema

import (
	"slices"
	"strings"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
)

// The value given to a class parameter with an explicit type must be
// assignment compatible with that type (LRM 6.20.2, 6.22.3), as for a module
// parameter. Making the specialization finds a value that is not, and gives no
// type then (specialize); but that runs for whoever first asks for the type,
// so the finding is made here, by a walk of every override written in the
// source: of a handle's type, a typedef, an extends or implements, a scope
// "C#(...)::", or a type argument of another class. So is that of a list that
// does not fit its class (LRM 8.25). Each is checked once, wherever it is
// written, whether or not the module it is in is instantiated.

// overrideWalker visits the class parameter overrides of a file.
type overrideWalker struct {
	c     *nameChecker
	scope *Scope
	// outOfBlock is the return type of the out-of-block method being walked.
	outOfBlock *ast.Type
	// elsewhere tells the names that do not mean what scope has under them:
	// those of the object in its inline constraints (LRM 18.7), and the formals
	// of a let (LRM 11.12). It is nil where there are none.
	elsewhere func(name string) bool
}

func (w *overrideWalker) Visit(n ast.Node) ast.Visitor {
	if n == nil || shadowedDefinition(w.c.m, n) {
		return nil
	}
	w.c.elsewhere = w.elsewhere
	elsewhere := w.elsewhere
	switch n := n.(type) {
	case *ast.Call:
		if n.Constraints != nil && w.scope != nil {
			own, open := w.c.objectNames(w.scope, n)
			elsewhere = func(name string) bool { return open || own[canonName(name)] }
		}
	case *ast.Let:
		elsewhere = func(name string) bool {
			return slices.ContainsFunc(n.Ports, func(p ast.Port) bool { return sameName(p.Name, name) })
		}
	case *ast.Class:
		// Looked up from outside the class, inside which the bare name of its
		// base is that of the specialization it extends.
		for i := range n.ExtendsTypes {
			w.c.baseList(w.scope, &n.ExtendsTypes[i])
		}
		for i := range n.ImplementsTypes {
			w.c.baseList(w.scope, &n.ImplementsTypes[i])
		}
	case *ast.Function:
		if n.Scope != "" {
			// In "function C::t C::f();" the bare name is right (LRM 8.25.1),
			// though what is around it is not the class.
			w.outOfBlock = &n.ReturnType
		} else if len(n.ReturnType.ParamOverrides) == 0 {
			w.c.baseList(w.scope, &n.ReturnType)
		}
	case *ast.Type:
		w.c.typeOverrides(w.scope, n, n != w.outOfBlock)
	case *ast.ScopedName:
		// "D::t" as a type, of a D that has no default specialization.
		if id, ok := n.Scope.(*ast.Ident); ok && w.scope != nil && w.scope.ClassifyName(n) == NameType {
			w.c.classOverrides(w.scope, lookupPath(w.scope, []string{id.Name}, n.Pos()), nil, n.Pos())
		}
	case *ast.ParameterizedName:
		path := []string{n.Name}
		if n.Scope != nil {
			var ok bool
			if path, ok = exprPath(n.Scope); !ok {
				break
			}
			path = append(path, n.Name)
		}
		ovs := n.Overrides
		if ovs == nil {
			ovs = []ast.ParamOverride{} // "C#()" is not what "C" is (LRM 8.25.1)
		}
		w.c.classOverrides(w.scope, lookupPath(w.scope, path, n.Pos()), ovs, n.Pos())
	}
	if s, ok := w.c.m.ScopeOf(n); ok && s != w.scope {
		return &overrideWalker{c: w.c, scope: s, elsewhere: elsewhere}
	}
	switch n := n.(type) {
	case *ast.Call:
		if n.Constraints != nil {
			return &overrideWalker{c: w.c, scope: w.scope, elsewhere: elsewhere}
		}
	case *ast.Let:
		return &overrideWalker{c: w.c, scope: w.scope, elsewhere: elsewhere}
	}
	return w
}

// lookupPath finds the symbol path, a name or "a::b" written at at, names from
// s, as the binder does (LRM 26.3): a class declared below is passed over for
// one of the same name further out.
func lookupPath(s *Scope, path []string, at ast.Position) *Symbol {
	if s == nil || len(path) == 0 {
		return nil
	}
	if len(path) == 1 {
		return s.LookupAt(path[0], at).Symbol
	}
	return s.LookupQualifiedAt(path, at).Symbol
}

// exprPath is the names of "a::b" or "a", the scope of a ParameterizedName.
func exprPath(e ast.Expr) ([]string, bool) {
	switch x := e.(type) {
	case *ast.Ident:
		return []string{x.Name}, true
	case *ast.ScopedName:
		return scopedPath(x)
	case *ast.ParameterizedName:
		if x.Scope == nil {
			return []string{x.Name}, true
		}
		return scopedPath(&ast.ScopedName{Scope: x.Scope, Name: x.Name})
	}
	return nil, false
}

// typeOverrides checks the overrides a type written in scope s carries: of
// the class it names, and of the classes of its qualifier, "A #(1)::B #(2)::t".
// With bare set, a class of the qualifier written with no list is checked to
// have a default for every parameter: "D::t" is wrong of any class with
// parameters (LRM 8.25.1), but only of one without a specialization to take it
// from is it reported.
func (c *nameChecker) typeOverrides(s *Scope, t *ast.Type, bare bool) {
	if s == nil {
		return
	}
	segs := splitQual(t.PackageQualifier)
	if t.PackageQualifier == "" {
		segs = nil
	}
	if len(t.ParamOverrides) > 0 {
		c.classOverrides(s, lookupPath(s, append(segs[:len(segs):len(segs)], t.Name), t.Position), t.ParamOverrides, t.Pos())
	}
	for i := range segs {
		var ov []ast.ParamOverride
		switch {
		case i == t.QualifierSegment:
			ov = t.QualifierOverrides
		case i < len(t.ScopeOverrides):
			ov = t.ScopeOverrides[i]
		}
		if ov != nil || bare { // "C#()::t" has an empty list, not none
			c.classOverrides(s, lookupPath(s, segs[:i+1], t.Position), ov, t.Pos())
		}
	}
}

// baseList reports a class t, written in scope s as one to extend or
// implement, that is no specialization of it (LRM 8.13, 8.25).
func (c *nameChecker) baseList(s *Scope, t *ast.Type) {
	if s == nil || c.suppress > 0 {
		return
	}
	var path []string
	if t.PackageQualifier != "" {
		path = splitQual(t.PackageQualifier)
	}
	sym := lookupPath(s, append(path, t.Name), t.Position)
	if sym == nil || sym.Kind != SymClass {
		return
	}
	if d, bad := c.m.badParameterList(s, sym, t.ParamOverrides, t.Pos()); bad {
		c.set.Add(d)
	}
}

// classOverrides reports what is wrong with the list ovs, written in scope s
// for the class sym by the reference at at: the list itself (see
// badParameterList), or a value in it that cannot be assigned to its
// parameter. A value whose type or whose parameter's type is not known here is
// left alone.
func (c *nameChecker) classOverrides(s *Scope, sym *Symbol, ovs []ast.ParamOverride, at ast.Position) {
	if s == nil || sym == nil || sym.Kind != SymClass || sym.Child == nil || c.suppress > 0 {
		return
	}
	if d, bad := c.m.badParameterList(s, sym, ovs, at); bad {
		c.set.Add(d)
		return
	}
	decl, ok := sym.Decl.(*ast.Class)
	if !ok || len(decl.Params) == 0 || len(ovs) == 0 {
		return
	}
	if c.elsewhere != nil && namesAny(ovs, c.elsewhere) {
		return // what it names is not what s has under that name
	}
	inherits := c.m.namesMayInherit(s, ovs)
	b := &binder{m: c.m, scope: s, quiet: true}
	cl, ok := b.classType(sym).(*Class)
	if !ok || cl.Generic != nil {
		return
	}
	if _, _, bad := b.specializeArgs(sym, cl, decl, ovs, sym.Pos(), b); len(bad) > 0 && !inherits {
		c.set.AddAll(bad)
		return
	}
	for i := range ovs {
		// A value parameter is set to an expression of constants (LRM 6.20.2).
		if v := ovs[i].ValueExpr; v != nil && !c.m.IsTypeExpr(s, v) {
			c.constantNames(s, v)
			c.varyingCalls(v)
		}
	}
}

// namesMayInherit reports whether a value in ovs, written in scope s, has a name
// that may mean a member of a base class not known here (see mayInherit).
func (m *Model) namesMayInherit(s *Scope, ovs []ast.ParamOverride) bool {
	k := enclosingClass(s)
	for k != nil && !m.hasOpenBase(k) {
		k = enclosingClass(k.Parent)
	}
	if k == nil {
		return false
	}
	found := false
	for i := range ovs {
		if ovs[i].ValueExpr == nil {
			continue
		}
		ast.Inspect(ovs[i].ValueExpr, func(n ast.Node) bool {
			if id, ok := n.(*ast.Ident); ok && !found && !strings.HasPrefix(id.Name, "$") {
				sym := s.valueAt(id.Name, id.Pos(), id)
				found = sym != nil && m.mayInherit(s, id.Name, id.Pos(), sym)
			}
			return !found
		})
	}
	return found
}

// namesAny reports whether a value in ovs has a name that is reports.
func namesAny(ovs []ast.ParamOverride, is func(name string) bool) bool {
	found := false
	for i := range ovs {
		if ovs[i].ValueExpr != nil {
			ast.Inspect(ovs[i].ValueExpr, func(n ast.Node) bool {
				if id, ok := n.(*ast.Ident); ok && is(id.Name) {
					found = true
				}
				return !found
			})
		}
	}
	return found
}

// varyingFunctions are system functions that give the time, a random number or
// an argument of the run, and so are none of the constant ones (LRM 11.2.1).
var varyingFunctions = map[string]bool{
	"$time": true, "$stime": true, "$realtime": true, "$random": true, "$urandom": true,
	"$urandom_range": true, "$test$plusargs": true, "$value$plusargs": true,
}

// varyingCalls reports the calls of varyingFunctions in the value e of a class
// parameter. Making the specialization finds them too, but in the body of
// another class with parameters that may never happen.
func (c *nameChecker) varyingCalls(e ast.Expr) {
	inspectRead(e, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.Call:
			id, ok := n.Func.(*ast.Ident)
			return !ok || !typeQueries[id.Name] // which ask only for the type of their argument
		case *ast.Ident:
			if varyingFunctions[n.Name] {
				c.notConstant("11.2.1", n, "%s is not a constant function", n.Name)
			}
		}
		return true
	})
}

// NamesNoSpecialization reports whether e, written in scope s, names a class
// with a parameter list that makes no specialization of it, "C #(1, 2)::t" of
// a C with one parameter. CheckNames reports the list (LRM 8.25), and what e
// has no value or type for is not another error.
func (m *Model) NamesNoSpecialization(s *Scope, e ast.Expr) bool {
	c := &nameChecker{m: m}
	ast.Walk(&overrideWalker{c: c, scope: s}, e)
	found := c.set.Len() > 0
	values := func(ovs []ast.ParamOverride) {
		for i := range ovs {
			if v := ovs[i].ValueExpr; v != nil && !found && !m.IsTypeExpr(s, v) {
				_, ds := m.Query(s, v)
				found = slices.ContainsFunc(ds, func(d diag.Diagnostic) bool {
					switch d.Code { // those that nameChecker.bind reports
					case diag.CodeUndeclared, diag.CodeClassRule, diag.CodeArgumentCount, diag.CodeInvalidExpression:
						return d.Severity == diag.Error
					}
					return false
				})
			}
		}
	}
	ast.Inspect(e, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.ParameterizedName:
			values(n.Overrides)
		case *ast.Type:
			values(n.ParamOverrides)
			values(n.QualifierOverrides)
			for _, ovs := range n.ScopeOverrides {
				values(ovs)
			}
		}
		return !found
	})
	return found
}
