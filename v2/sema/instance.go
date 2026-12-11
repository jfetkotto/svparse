package sema

import (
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
type Instance struct {
	m   *Model
	env *Env
	tc  *typeCache
	// hierarchical records that a name leading into another instance was met.
	hierarchical bool
}

// UsedHierarchy reports whether anything bound so far named something in
// another instance. What such a name is depends on where the instance sits, so
// results are then not those of every instance with the same parameters (see
// elab.Node.SpecializationKey).
func (in *Instance) UsedHierarchy() bool { return in.hierarchical }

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

// Query is Model.Query for the instance.
func (in *Instance) Query(s *Scope, e ast.Expr) (BoundExpr, []diag.Diagnostic) {
	b := in.binder(s)
	b.quiet = true
	defer b.evaluation()()
	r := b.bindSelf(e)
	if r == nil {
		r = &BBad{exprInfo{Invalid, e}}
	}
	return r, b.diags()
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
	if be == nil || IsInvalid(be.Type()) {
		return Const{}, b.diags()
	}
	c, _ := b.eval(be)
	return c, b.diags()
}

// EvalBound evaluates an already bound expression with the instance's values.
func (in *Instance) EvalBound(be BoundExpr) (Const, []diag.Diagnostic) {
	b := in.binder(in.m.rootScope())
	defer b.evaluation()()
	c, _ := b.eval(be)
	return c, b.diags()
}

// MissingName reports whether the hierarchical name path reaches a place of the
// elaborated design that has no such member.
func (in *Instance) MissingName(path []string) bool {
	return in.env != nil && in.env.Missing != nil && in.env.Missing(path)
}

// OpenBase reports whether t is a class with a base class that cannot be found,
// so that what it derives from is not known.
func (in *Instance) OpenBase(t Type) bool { return in.binder(nil).openClass(t) }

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
