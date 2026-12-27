package sema

import (
	"reflect"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
)

// Instance binds and evaluates expressions for one instance of a design
// element: names that depend on a parameter (a vector's width, an array's
// bounds) take the instance's values from its Env, and the types resolved on
// the way are kept in the Env's cache (a fresh one for a nil Env; LRM 23.10: each
// instance has its own parameter values, so its types may differ from another
// instance's of the same module).
//
// The cache is the point of the type. Binding one assignment resolves the
// declared type of every signal it names; with one Instance, the next
// assignment finds those types already resolved instead of resolving them
// again, which made a pass over a design with many instances do the same work
// many times over. An Instance is for sequential use by one caller; it is not
// safe for concurrent use.
//
// Query and EvalBound also remember their answers, so passes that look at the
// same body through one Instance (the lint rules) bind each expression once,
// as slang binds each once and lets its analyses visit the result. Only those
// two entry points read the memo: binding never takes a remembered tree as
// part of a larger one, which applying an assignment's context would change
// (propagate). The memo lives as long as the Instance.
type Instance struct {
	m   *Model
	env *Env
	tc  *typeCache
	// hierarchical records that a name leading into another instance was met.
	hierarchical bool
	queries      map[queryKey]queryResult
	evals        map[BoundExpr]evalResult
}

type queryKey struct {
	s *Scope
	e ast.Expr
}

type queryResult struct {
	be BoundExpr
	ds []diag.Diagnostic
}

type evalResult struct {
	c  Const
	ds []diag.Diagnostic
}

// memoizable reports whether x, an expression or bound expression, can key a
// memo: a pointer, as every node the parser and binder make is. Anything else
// is worked out each time.
func memoizable(x any) bool {
	return x != nil && reflect.TypeOf(x).Kind() == reflect.Pointer
}

// UsedHierarchy reports whether anything bound so far named something in
// another instance. What such a name is depends on where the instance sits, so
// results are then not those of every instance with the same parameters (see
// elab.Node.SpecializationKey).
func (in *Instance) UsedHierarchy() bool { return in.hierarchical }

// Recursion says how many times what was bound so far led from a member of a
// class to the same member of another specialization (see specChain), and
// whether that ran into the limit there is on it.
func (in *Instance) Recursion() (n int, limited bool) {
	if in.env == nil {
		return 0, false
	}
	return int(in.env.specRecursion), in.env.specLimited
}

// NewInstance returns an Instance for env, which may be nil for a module's
// default parameter values.
func (m *Model) NewInstance(env *Env) *Instance {
	tc := env.types()
	if tc == nil {
		tc = newTypeCache()
	}
	return &Instance{m: m, env: env, tc: tc}
}

func (in *Instance) binder(s *Scope) *binder {
	b := in.m.newBinder(s)
	b.env, b.tc, b.hierarchical = in.env, in.tc, &in.hierarchical
	return b
}

// Bind is Model.Bind for the instance.
func (in *Instance) Bind(s *Scope, e ast.Expr) (BoundExpr, []diag.Diagnostic) {
	b := in.binder(s)
	defer b.evaluation()()
	r := b.bindSelf(e)
	if r == nil {
		r = &BBad{exprInfo{Invalid, e}}
	}
	return r, b.diags()
}

// Query is Model.Query for the instance. Asked again for the same expression
// in the same scope, it returns the same answer without binding again; the
// tree returned must not be changed.
func (in *Instance) Query(s *Scope, e ast.Expr) (BoundExpr, []diag.Diagnostic) {
	memo := memoizable(e)
	if memo {
		if r, ok := in.queries[queryKey{s, e}]; ok {
			return r.be, r.ds
		}
	}
	b := in.binder(s)
	b.quiet = true
	defer b.evaluation()()
	r := b.bindSelf(e)
	if r == nil {
		r = &BBad{exprInfo{Invalid, e}}
	}
	ds := b.diags()
	if memo {
		if in.queries == nil {
			in.queries = map[queryKey]queryResult{}
		}
		in.queries[queryKey{s, e}] = queryResult{r, ds}
	}
	return r, ds
}

// TypeOf is Model.TypeOf for the instance.
func (in *Instance) TypeOf(sym *Symbol) (Type, []diag.Diagnostic) {
	b := in.binder(sym.Scope)
	defer b.evaluation()()
	r := b.typeOfSymbol(sym)
	return r, b.diags()
}

// ResolveTypeExpr is Model.ResolveTypeExpr for the instance.
func (in *Instance) ResolveTypeExpr(s *Scope, e ast.Expr) (Type, []diag.Diagnostic) {
	b := in.binder(s)
	defer b.evaluation()()
	t := b.typeFromName(e)
	return t, b.diags()
}

// Eval is Model.Eval for the instance.
func (in *Instance) Eval(s *Scope, e ast.Expr) (Const, []diag.Diagnostic) {
	b := in.binder(s)
	defer b.evaluation()()
	be := b.bindSelf(e)
	if be == nil || IsInvalid(be.Type()) && !tooManyBits(be) {
		return Const{}, b.diags()
	}
	c, _ := b.evalText(be)
	return c, b.diags()
}

// ClassParamValue evaluates e, written in scope s of the instance, as the
// value given to the value parameter psym of a class in a specialization
// "C #(...)" (LRM 8.25): in the context of the parameter's type if it has one
// (LRM 10.8), converted to it. earlier holds the values of the parameters
// before psym, for a type that names them; nil for none. typ is the type the
// parameter takes from the value when it declares none (LRM 6.20.2), else
// nil. ok is false if the value could not be worked out.
//
// Deprecated: it gives one parameter, and none of what the class takes from
// around it. Resolve the type that names the specialization
// (Instance.ResolveTypeExpr) and read Class.Specialization, which has every
// value.
func (in *Instance) ClassParamValue(s *Scope, psym *Symbol, e ast.Expr, earlier *Env) (c Const, typ Type, ok bool, ds []diag.Diagnostic) {
	p, isParam := psym.Decl.(*ast.Parameter)
	if !isParam || psym.Scope == nil || e == nil {
		return Const{}, nil, false, nil
	}
	if earlier == nil {
		earlier = &Env{}
	}
	b := in.binder(s)
	defer b.evaluation()()
	inside := &binder{m: in.m, scope: psym.Scope, quiet: true, building: b.building, outer: b.around()}
	c, typ, ok, _ = b.classValueOverride(inside, psym, p, e, earlier)
	return c, typ, ok, b.diags()
}

// EvalBound evaluates an already bound expression with the instance's values.
func (in *Instance) EvalBound(be BoundExpr) (Const, []diag.Diagnostic) {
	memo := memoizable(be)
	if memo {
		if r, ok := in.evals[be]; ok {
			return r.c, r.ds
		}
	}
	b := in.binder(in.m.rootScope())
	defer b.evaluation()()
	c, _ := b.evalText(be)
	ds := b.diags()
	if memo {
		if in.evals == nil {
			in.evals = map[BoundExpr]evalResult{}
		}
		in.evals[be] = evalResult{c, ds}
	}
	return c, ds
}

// MissingName reports whether the hierarchical name path reaches a place of the
// elaborated design that has no such member.
func (in *Instance) MissingName(path []string) bool {
	return in.env != nil && in.env.Missing != nil && in.env.Missing(path)
}

// OpenBase reports whether t is a class with a base class that cannot be found,
// so that what it derives from is not known.
func (in *Instance) OpenBase(t Type) bool { return in.binder(nil).openClass(t) }

// QualifierClass is the class that the type t, written in s, is a member of, "C
// #(3)" of "C #(3)::t", or nil if it is a member of none.
func (in *Instance) QualifierClass(s *Scope, t *ast.Type) Type {
	b := in.binder(s)
	defer b.evaluation()()
	if cl := b.typeScope(t); cl != nil {
		return cl
	}
	return nil
}

// Within is what Env.Within is for a specialization, named in this instance, of
// the class with scope cs: nil if the class is declared in no design element, or
// names nothing by a hierarchical name.
func (in *Instance) Within(cs *Scope) *Env {
	if in.env == nil || cs.element() == nil {
		return nil
	}
	class, ok := cs.Parent.Own(cs.Name)
	if !ok || class.Child != cs || !in.m.dependsOn(class, true).out {
		return nil
	}
	at := in.env
	if at.Within != nil {
		at = at.Within
	}
	for at != nil && !at.of(cs) {
		at = at.instance().Outer
	}
	return at
}

// ClassScope is the scope of the class t is a handle of, or nil if t is not
// one.
func (in *Instance) ClassScope(t Type) *Scope {
	cl, ok := Resolve(t).(*Class)
	if !ok {
		return nil
	}
	return in.binder(nil).scopeOfClass(cl)
}

func (b *binder) openClass(t Type) bool {
	cl, ok := Resolve(t).(*Class)
	if !ok {
		return false
	}
	cs := b.scopeOfClass(cl)
	return cs != nil && b.m.hasOpenBase(cs)
}

// IsValueSymbol reports whether sym is a variable, net, port or other thing
// that has a value, rather than a place in the hierarchy.
func IsValueSymbol(sym *Symbol) bool { return isValueKind(sym.Kind) }
