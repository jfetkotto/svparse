package elab

import (
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
	"github.com/jfetkotto/svparse/v2/internal/ident"
	"github.com/jfetkotto/svparse/v2/sema"
)

// override is a value given to a parameter from outside: by an instantiation's
// "#(...)" list or by a defparam. It is evaluated where it was written (scope,
// env), not in the instance it applies to.
type override struct {
	name  string   // the parameter's name as written, for a message
	expr  ast.Expr // nil for ".P()", which leaves the default
	scope *sema.Scope
	env   *sema.Env
	at    ast.Position
}

// defparam is a pending "defparam a.b.P = value" (LRM 23.10.1), with the path
// relative to the node it applies below.
type defparam struct {
	path  []string
	expr  ast.Expr
	scope *sema.Scope
	env   *sema.Env
	at    ast.Position
}

// instance elaborates one instance of def. decl is the *ast.Instance it comes
// from (nil for a top), ov the overrides of its instantiation and forwarded
// the defparams that reach it from above, each with the path starting at the
// instance's own parameters. It returns nil only if elaboration was stopped.
func (e *elaborator) instance(def *sema.Definition, name string, parent *Node, decl ast.Node, ov map[string]override, forwarded []defparam, connScope *sema.Scope, connect func(*Node)) *Node {
	if e.cancelled() {
		return nil
	}
	at := def.Pos()
	if decl != nil {
		at = decl.Pos()
	}
	if !e.reserve(at) {
		return nil
	}
	n := &Node{Kind: KindInstance, Name: name, Parent: parent, Def: def, Decl: decl, connScope: connScope}
	if parent != nil {
		parent.Children = append(parent.Children, n)
	}
	if e.prevD != nil {
		if parent == nil {
			n.old = e.prevTop[name]
		} else if parent.old != nil {
			n.old = e.oldChild(parent.old, KindInstance, name)
		}
		if n.old != nil {
			e.matched = append(e.matched, n)
		}
	}
	base := e.count
	scope, ok := e.model.DefinitionScope(def)
	if !ok {
		return n
	}
	n.Scope = scope

	depth := 0
	for p := parent; p != nil; p = p.Parent {
		depth++
	}
	if depth >= e.opts.MaxDepth {
		e.events++
		e.errorf(diag.CodeInstantiationDepth, "", at, "the hierarchy is nested more than %d deep at %s", e.opts.MaxDepth, n.Path())
		e.stopAt(n)
		return n
	}

	overrides := map[string]override{}
	for k, v := range ov {
		overrides[k] = v
	}
	applyDefparamOverrides(n, overrides, forwarded)
	// What the instance's parameters are given from outside. Everything the body
	// builds below follows from it and the definition (see share.go), so an
	// instance given the same has the same body.
	hits, outerOn, outer := e.hierHits, e.inParams, e.paramRefs
	e.inParams, e.paramRefs = true, nil
	in := e.paramInputs(n, scope, overrides)
	startEvents := e.events
	var tmpl *template
	if len(forwarded) == 0 && !e.ifaceDefs[def] {
		tmpl = e.templateFor(def, in, n, depth)
	}
	if tmpl != nil {
		e.useTemplate(n, tmpl)
		e.missingOverrides(n, in)
	} else {
		e.finishParams(n, scope, in)
	}
	paramHier := e.hierHits != hits
	paramRefs := e.paramRefs
	e.inParams, e.paramRefs = outerOn, outer

	if e.recursive(n) {
		e.events++
		e.errorf(diag.CodeRecursiveInstantiation, "23.3", at, "module %q instantiates itself with the same parameters at %s", def.Name, n.Path())
		e.stopAt(n)
		return n
	}
	// The ports are bound in n's environment while the parent's frame is
	// current; a hierarchical name in a port's type, default or interface is
	// n's own (buildNamed), and n is not taken over (LRM 23.3.2, 23.6).
	connHier := false
	if connect != nil {
		outerEnv, outerHier := e.connEnv, e.connHier
		e.connEnv, e.connHier = n.Env, false
		connect(n) // before the body, so interface ports are known to the children
		connHier = e.connHier
		e.connEnv, e.connHier = outerEnv, outerHier
	}
	if tmpl != nil && hasInterfacePort(n) {
		// Not reached for a definition kept as a template, which has none; do it
		// the long way if it happens.
		e.markInterfaceDef(def)
		e.dropTemplate(tmpl)
		n.Env.Types = maps.Clone(n.Env.Types)
		n.Params = nil
		hits := e.hierHits
		e.inParams, e.paramRefs = true, paramRefs
		e.evalParams(n, scope, in.syms, in.overridden, in.typeOverrides)
		paramRefs = e.paramRefs
		e.inParams, e.paramRefs = outerOn, outer
		paramHier = paramHier || e.hierHits != hits
		n.sig = signature(n)
		tmpl = nil
	}
	if !connHier && e.tryTakeOver(n, in, forwarded) {
		return n
	}
	if tmpl != nil {
		e.cloneBelow(n, tmpl, nil)
		n.ri = tmpl.root.ri
		e.adoptFrom(n.ri)
		return n
	}
	var uses *ifaceUses
	if len(forwarded) == 0 && e.ifaceDefs[def] {
		var t *template
		if t, uses = e.templateForInterfaces(def, in, n, depth); t != nil {
			e.cloneBelow(n, t, uses)
			if ri := t.root.ri; ri != nil {
				cp := *ri
				cp.uses = uses
				cp.holders = &holderList{} // of this copy's children, not the template's
				n.ri = &cp
				e.adoptFrom(n.ri)
			}
			return n
		}
	}
	parentFrame := e.fr
	fr := &frame{params: paramHier, hier: connHier}
	if len(paramRefs) > 0 {
		fr.refs = paramRefs
	}
	e.fr = fr
	if definitionOf(scope.Parent) == nil {
		e.note(def.Name, def)
	} else {
		// No compilation finds a nested module by its name, so a body that
		// holds an instance of one is built again rather than taken over. The
		// name is marked so that a module of the same name does not hide that.
		e.note("\x00"+def.Name, def)
	}
	if cont, ok := def.Decl.(*ast.Container); ok {
		e.collectDefparams(n, scope, cont.Body)
		e.implicitNets(n, scope, cont.Body)
		e.items(n, scope, cont.Body)
	}
	e.fr = parentFrame
	if parentFrame != nil {
		parentFrame.subs = append(parentFrame.subs, fr)
	}
	if len(forwarded) == 0 && e.events == startEvents && !e.stop && n.Env != nil {
		if uses == nil && hasInterfacePort(n) {
			e.markInterfaceDef(def)
			uses = interfaceUsesOf(n)
		}
		if uses != nil || !hasInterfacePort(n) {
			n.ri = &reuseInfo{inputs: inputsOf(in), uses: uses, frame: fr, size: e.count - base}
			if uses != nil {
				n.ri.holders = &holderList{}
			}
		}
	}
	if len(forwarded) == 0 {
		e.keepTemplate(n, in, startEvents, uses)
	}
	return n
}

// adoptFrom makes the frame of a copied instance part of what is being built, and
// reports again what it reported.
func (e *elaborator) adoptFrom(ri *reuseInfo) {
	if ri != nil {
		e.adopt(ri.frame)
		e.replayFrame(ri.frame)
	}
}

// signature identifies an instance by definition and parameter values. The
// values of the instance around a nested module are among what it reads (LRM
// 23.4), so "o #(N)" that holds an i that holds an "o #(N - 1)" ends.
func signature(n *Node) string {
	var sb strings.Builder
	sb.WriteString(n.Def.Name)
	for _, p := range n.Params {
		sb.WriteString("|" + p.Name + "=")
		if p.IsType {
			if p.TypeValue != nil {
				sb.WriteString(p.TypeValue.String())
			}
		} else if p.Valid {
			sb.WriteString(p.Value.String())
		} else {
			sb.WriteString("?")
		}
	}
	if out := outerNode(n); out != nil {
		sb.WriteString("|in ")
		sb.WriteString(owningInstance(out).sig)
	}
	return sb.String()
}

// recursive reports whether an ancestor is an instance of the same definition
// with the same parameter values: instantiating it again would never end. What is
// around an instance that a bind made does not count: that instance is not in the
// text of its target, and nothing is bound underneath it (LRM 23.11), so a module
// that contains its target ends there.
func (e *elaborator) recursive(n *Node) bool {
	for p := n.Parent; p != nil && p != e.binding; p = p.Parent {
		if p.Kind == KindInstance && p.Def == n.Def && p.sig == n.sig {
			return true
		}
		if e.boundBy[p] != nil {
			return false
		}
	}
	return false
}

// paramSymbols lists the parameters declared directly in a scope, in order.
func paramSymbols(s *sema.Scope) []*sema.Symbol {
	var out []*sema.Symbol
	for _, sym := range s.Symbols() {
		if sym.Kind == sema.SymParameter || sym.Kind == sema.SymTypeParam {
			out = append(out, sym)
		}
	}
	return out
}

// overridable lists the parameter names a positional override list maps to.
func overridable(scope *sema.Scope) []string {
	var out []string
	for _, sym := range paramSymbols(scope) {
		if !sema.ParamIsLocal(sym) {
			out = append(out, sym.Name)
		}
	}
	return out
}

// paramInputs is what an instance is given for its parameters, worked out where
// the instantiation is written, before any default is computed.
type paramInputs struct {
	syms          []*sema.Symbol
	params        map[*sema.Symbol]sema.Const // overrides that evaluated, converted to the parameter's type
	typeOverrides map[*sema.Symbol]sema.Type  // overriding types, and the types of untyped parameters' overrides
	valueTypes    map[*sema.Symbol]sema.Type  // typeOverrides of value parameters
	overridden    map[*sema.Symbol]bool       // parameters an override was written for
	// failed are the value parameters whose override was written but did
	// not evaluate, which was reported where it is written: the parameter
	// has no value, but is not missing one (LRM 6.20.1), and its default is
	// not used in place of what was given.
	failed map[*sema.Symbol]bool
}

// paramInputs evaluates the overrides of an instance, where they were written,
// and reports what is wrong with them. The defaults are not evaluated yet, so
// that an instance whose inputs match one already elaborated need not.
func (e *elaborator) paramInputs(n *Node, scope *sema.Scope, overrides map[string]override) *paramInputs {
	params := map[*sema.Symbol]sema.Const{}
	typeOverrides := map[*sema.Symbol]sema.Type{}
	bySym := map[string]*sema.Symbol{}
	syms := paramSymbols(scope)
	for _, sym := range syms {
		bySym[ident.Canon(sym.Name)] = sym
	}
	// Deterministic order: the declaration order of the parameters overridden.
	overridden := map[*sema.Symbol]bool{}
	var failed map[*sema.Symbol]bool
	for _, sym := range syms {
		ov, ok := overrides[ident.Canon(sym.Name)]
		if !ok {
			continue
		}
		if sema.ParamIsLocal(sym) {
			e.errorf(diag.CodeLocalParameterOverride, "6.20.4", ov.at, "parameter %q of %s cannot be overridden", sym.Name, n.Def.Name)
			continue
		}
		if ov.expr == nil {
			continue
		}
		overridden[sym] = true
		isType := e.model.IsTypeExpr(ov.scope, ov.expr)
		switch {
		case sym.Kind != sema.SymTypeParam && isType:
			e.errorf(diag.CodeInvalidExpression, "6.20.3", ov.at, "parameter %q takes a value, not a type", sym.Name)
			continue
		case sym.Kind == sema.SymTypeParam && !isType && valueShaped(ov.expr):
			e.errorf(diag.CodeInvalidExpression, "6.20.3", ov.at, "type parameter %q takes a type, not an expression", sym.Name)
			continue
		}
		if sym.Kind == sema.SymTypeParam || isType {
			// In the instantiating scope's instance, so a type there that
			// depends on its parameters has their values.
			t, ds := e.model.NewInstance(ov.env).ResolveTypeExpr(ov.scope, ov.expr)
			e.addAll(ds)
			typeOverrides[sym] = t
			continue
		}
		var c sema.Const
		var ds []diag.Diagnostic
		if p, ok := sym.Decl.(*ast.Parameter); ok && (p.Type.Name != "" || len(p.Type.PackedDims) > 0) {
			// The type in this instance, not the default one: its
			// dimensions can depend on parameters overridden before it
			// ("parameter int N, parameter int P [N-1:0]").
			env := e.newEnv(params, nil, typeOverrides)
			if env.Outer = outerEnv(n); env.Outer != nil {
				env.Definition = n.Def // which says what is read in Outer
			}
			t, tds := e.model.TypeOfIn(sym, env)
			e.addAll(tds)
			c, ds = e.model.EvalAssign(ov.scope, t, ov.expr, ov.env)
		} else if lit, ok := unparen(ov.expr).(*ast.Literal); ok && lit.Kind == ast.LitUnbasedUnsized {
			// As in sema.bindInferredParameter, fill the implied range before
			// evaluating the override (LRM 6.20.2, 5.7.1).
			t := sema.Vector(sema.BaseLogic, false, sema.Range{Left: 31})
			typeOverrides[sym] = t
			c, ds = e.model.EvalAssign(ov.scope, t, ov.expr, ov.env)
		} else {
			c, ds = e.model.Eval(ov.scope, ov.expr, ov.env)
			// An untyped parameter takes the override's type too.
			if be, _ := e.model.BindIn(ov.scope, ov.expr, ov.env); be != nil && !sema.IsInvalid(be.Type()) {
				typeOverrides[sym] = be.Type()
			}
		}
		e.addAll(ds)
		// Only an error, or no value, fails the override: a warning says
		// something about a value that is still good.
		if errs := hasErrors(ds); !errs && !c.Invalid() {
			params[sym] = c
		} else if errs || len(ds) != 0 {
			if failed == nil {
				failed = map[*sema.Symbol]bool{}
			}
			failed[sym] = true
		}
	}
	for name, ov := range overrides {
		if _, ok := bySym[name]; !ok {
			e.errorf(diag.CodeUnknownParameter, "23.10", ov.at, "module %q has no parameter %q", n.Def.Name, ov.name)
		}
	}

	// The types of untyped parameters' overrides are wanted from the start;
	// type parameters join them in evalParams, in declaration order.
	var valueTypes map[*sema.Symbol]sema.Type
	for sym, t := range typeOverrides {
		if sym.Kind != sema.SymTypeParam {
			if valueTypes == nil {
				valueTypes = map[*sema.Symbol]sema.Type{}
			}
			valueTypes[sym] = t
		}
	}
	return &paramInputs{syms: syms, params: params, typeOverrides: typeOverrides, valueTypes: valueTypes, overridden: overridden, failed: failed}
}

// resolveParams evaluates the overrides and then every parameter of n.
func (e *elaborator) resolveParams(n *Node, scope *sema.Scope, overrides map[string]override) {
	e.finishParams(n, scope, e.paramInputs(n, scope, overrides))
}

// finishParams gives n its environment and evaluates every parameter of n,
// recording it in n.Params. The overrides are in the environment before any
// default is computed, so a default that depends on an overridden parameter sees
// the override.
func (e *elaborator) finishParams(n *Node, scope *sema.Scope, in *paramInputs) {
	n.Env = e.newEnv(in.params, nil, in.valueTypes)
	for sym := range in.failed {
		if n.Env.Unset == nil {
			n.Env.Unset = map[*sema.Symbol]bool{}
		}
		n.Env.Unset[sym] = true
	}
	n.Env.Interface, n.Env.Block, n.Env.Definition = e.interfaceLookup(n), blockLookup(n), n.Def
	n.Env.Named = e.namedFn
	n.Env.BitsChild = e.bitsChildLookup(n)
	n.Env.Outer = outerEnv(n)
	if n.Parent != nil {
		n.Env.Genvars = inheritedVars(n.Parent.Env, n.Def)
	}
	e.evalParams(n, scope, in.syms, in.overridden, in.typeOverrides)
	n.sig = signature(n)
}

// inheritedVars is the genvars an instance of def takes from the loops around
// it, in env: those of loops in def itself, which a recursive definition has
// around its own instances. The loops of other definitions are left out: an
// instance's body cannot name them (LRM 27.4), its specialization key already
// ignores them, and copying every enclosing loop's genvar into every instance
// and block below was most of what cloning a body allocated.
//
// When every genvar around is def's own, the chain is shared as it is.
func inheritedVars(env *sema.Env, def *sema.Definition) *sema.Genvars {
	if env == nil || env.Genvars == nil || def == nil {
		return nil
	}
	all := true
	for k := range env.Genvars.All() {
		if definitionOf(k.Scope) != def {
			all = false
			break
		}
	}
	if all {
		return env.Genvars
	}
	var out *sema.Genvars
	for k, v := range env.Genvars.All() {
		if definitionOf(k.Scope) == def {
			out = out.With(k, v)
		}
	}
	return out
}

// evalParams fills n.Params from the symbols, evaluating each in n.Env.
func (e *elaborator) evalParams(n *Node, scope *sema.Scope, syms []*sema.Symbol, overridden map[*sema.Symbol]bool, typeOverrides map[*sema.Symbol]sema.Type) {
	for _, sym := range syms {
		p := Param{Name: sym.Name, Sym: sym, Local: sema.ParamIsLocal(sym), Overridden: overridden[sym]}
		if sym.Kind == sema.SymTypeParam {
			p.IsType = true
			if t, ok := typeOverrides[sym]; ok {
				p.TypeValue, p.Valid = t, !sema.IsInvalid(t)
			} else if e.missingOverride(n, sym, p.Local, overridden) {
				// reported at the instance
			} else if decl, ok := sym.Decl.(*ast.Parameter); ok && p.Local && decl.DefaultExpr == nil && !decl.Assigned && noOverrideScope(sym, decl) {
				// Nothing can override a local parameter, so a missing type is
				// an error here, as a missing value is for a value parameter
				// (LRM 6.20.1 footnote 22: not legal to omit the data_type of
				// a localparam in a parameter_port_list). "parameter" in the
				// body of an element with a parameter port list is a synonym
				// for "localparam" (LRM 6.20.1). A default that was written but
				// is malformed is a syntax error already, not a missing one.
				e.errorf(diag.CodeNotConstant, "6.20.1", sym.Pos(), "local type parameter %q has no type", sym.Name)
			} else if decl, ok := sym.Decl.(*ast.Parameter); ok && decl.DefaultExpr != nil {
				// With the instance's values: "type T = logic [W-1:0]"
				// follows an override of W.
				t, ds := e.model.NewInstance(n.Env).ResolveTypeExpr(sym.Scope, decl.DefaultExpr)
				e.addAll(ds)
				p.TypeValue, p.Valid = t, !sema.IsInvalid(t)
			}
			if p.Valid || sema.GivenUp(p.TypeValue) {
				if n.Env.Types == nil {
					n.Env.Types = map[*sema.Symbol]sema.Type{}
				}
				n.Env.Types[sym] = p.TypeValue
			}
		} else if n.Env.Unset[sym] && overridden[sym] {
			// its override failed, which was reported where it is written
		} else if e.missingOverride(n, sym, p.Local, overridden) || e.unrootedWithoutValue(sym, p.Local, overridden) {
			// reported at the instance, or not at all
			if e.standalone {
				if n.Env.Unset == nil {
					n.Env.Unset = map[*sema.Symbol]bool{}
				}
				n.Env.Unset[sym] = true
			}
		} else {
			c, ds := e.model.ParamValue(sym, n.Env)
			e.addAll(ds)
			p.Value, p.Valid = c, len(ds) == 0 && !c.Invalid()
			if d, _ := sym.Decl.(*ast.Parameter); len(ds) == 0 && c.Invalid() && !e.standalone && !n.Env.GaveUp() && !e.defaultFails(n, sym) && (d == nil || d.DefaultExpr != nil || !d.Assigned) {
				e.errorf(diag.CodeNotConstant, "6.20.1", sym.Pos(), "parameter %q has no value", sym.Name)
			}
		}
		n.Params = append(n.Params, p)
	}
}

// missingOverride reports, at the instance, a parameter with no default that
// the instance does not give a value: every instantiation of such an element
// shall override it (LRM 6.20.1). A parameter that cannot be overridden (local,
// or declared in the body of an element with a parameter port list) is not one.
// It reports whether it did, in which case the
// parameter stays without a value and the declaration is not blamed too. A top
// has no instantiation to blame, so its parameter is reported where it is
// declared, as before.
//
// The message names the instance as declared, without the index of an
// element of an instance array: the array is one instantiation, so it is
// reported once, as is an instantiation in a generate loop.
func (e *elaborator) missingOverride(n *Node, sym *sema.Symbol, local bool, overridden map[*sema.Symbol]bool) bool {
	decl, ok := sym.Decl.(*ast.Parameter)
	if !ok || n.Kind != KindInstance || n.Decl == nil || local || decl.IsLocal || decl.DefaultExpr != nil || overridden[sym] {
		return false
	}
	name := n.Name
	if in, ok := n.Decl.(*ast.Instance); ok {
		name = in.Name
	}
	e.errorf(diag.CodeNotConstant, "6.20.1", n.Decl.Pos(), "instance %q gives no value to parameter %q, which has no default", name, sym.Name)
	return true
}

// missingOverrides is the part of evalParams that depends on the instance and
// not only on its inputs, for an instance whose parameters are copied from a
// template: each instantiation that gives no value to a parameter with no
// default is reported (LRM 6.20.1), not only the one the template was built
// from.
func (e *elaborator) missingOverrides(n *Node, in *paramInputs) {
	for _, sym := range in.syms {
		e.missingOverride(n, sym, sema.ParamIsLocal(sym), in.overridden)
	}
}

// unrootedWithoutValue reports whether sym is a parameter with no default, in
// an element elaborated without a top above it: nothing gives it a value and
// nothing is wrong, so it stays without one.
func (e *elaborator) unrootedWithoutValue(sym *sema.Symbol, local bool, overridden map[*sema.Symbol]bool) bool {
	decl, ok := sym.Decl.(*ast.Parameter)
	return e.standalone && ok && !local && !decl.IsLocal && decl.DefaultExpr == nil && !overridden[sym]
}

// defaultFails reports whether the default of parameter sym is wrong in a way
// already reported: it has an error of its own, which may have reached only
// whichever caller evaluated the parameter first, or it has no type at all,
// as "localparam W = ifc_array.W" (an element must be selected, LRM 25.10),
// which the member check reports. A parameter left without a value because
// of it is not reported again. Query keeps the asking from recording
// anything.
func (e *elaborator) defaultFails(n *Node, sym *sema.Symbol) bool {
	decl, ok := sym.Decl.(*ast.Parameter)
	if !ok || decl.DefaultExpr == nil || sym.Scope == nil {
		return false
	}
	be, ds := e.model.NewInstance(n.Env).Query(sym.Scope, decl.DefaultExpr)
	return sema.IsInvalid(be.Type()) || slices.ContainsFunc(ds, func(d diag.Diagnostic) bool { return d.Severity == diag.Error }) || e.namesFailedParam(n, sym.Scope, decl.DefaultExpr) ||
		e.model.NamesNoSpecialization(sym.Scope, decl.DefaultExpr)
}

// namesFailedParam reports whether x names a parameter of n that has no
// value for a reason already reported (an override or default that did not
// evaluate, a type over a limit of this tool): a default computed from it
// has none either, and saying so again would be a second report of one
// fault.
func (e *elaborator) namesFailedParam(n *Node, s *sema.Scope, x ast.Expr) bool {
	failed := false
	ast.Inspect(x, func(c ast.Node) bool {
		id, ok := c.(*ast.Ident)
		if !ok || failed {
			return !failed
		}
		target := s.Lookup(id.Name).Symbol
		for i := range n.Params {
			if p := &n.Params[i]; p.Sym == target && !p.IsType && !p.Valid {
				failed = true
			}
		}
		return true
	})
	return failed
}

// collectDefparams records the defparams written directly in a body (or in its
// generate regions), to apply to the instances below n.
func (e *elaborator) collectDefparams(n *Node, scope *sema.Scope, decls []ast.Decl) {
	for _, d := range decls {
		switch d := d.(type) {
		case *ast.Defparam:
			for i := range d.Assigns {
				a := &d.Assigns[i]
				path, ok := dotted(a.LHS)
				if !ok || len(path) < 2 {
					continue
				}
				if n.Parent == nil && ident.SamePath(path[0], n.Name) && len(path) > 2 {
					path = path[1:] // "top.u.P" written inside top
				}
				n.defparams = append(n.defparams, defparam{path: path, expr: a.RHS, scope: scope, env: n.Env, at: a.Pos()})
			}
		case *ast.GenerateRegion:
			e.collectDefparams(n, scope, d.Body)
		}
	}
}

func dotted(x ast.Expr) ([]string, bool) {
	switch x := x.(type) {
	case *ast.Ident:
		return []string{x.Name}, true
	case *ast.MemberSelect:
		p, ok := dotted(x.X)
		return append(p, x.Member), ok
	}
	return nil, false
}

// forwardedFor returns the defparams of n (and its ancestors', already
// forwarded) that apply to the child with the given base name, with the path
// starting below it.
func forwardedFor(n *Node, child string) []defparam {
	var out []defparam
	for _, dp := range n.defparams {
		if ident.SamePath(dp.path[0], child) {
			out = append(out, defparam{path: dp.path[1:], expr: dp.expr, scope: dp.scope, env: dp.env, at: dp.at})
		}
	}
	return out
}

// applyDefparamOverrides applies the same precedence to built instances and
// instances whose types are needed before they are built (LRM 23.10.1).
func applyDefparamOverrides(n *Node, overrides map[string]override, forwarded []defparam) {
	for _, dp := range forwarded {
		if len(dp.path) == 1 {
			overrides[ident.Canon(dp.path[0])] = override{name: dp.path[0], expr: dp.expr, scope: dp.scope, env: dp.env, at: dp.at}
		} else {
			n.defparams = append(n.defparams, dp)
		}
	}
}

// instantiate elaborates the instances of one instantiation statement.
func (e *elaborator) instantiate(n *Node, sc *sema.Scope, inst *ast.Instantiation) {
	if e.standalone {
		return
	}
	def, ok := e.model.NestedDefinition(sc, inst.ModuleType)
	if !ok {
		def, ok = e.lookup(inst.ModuleType)
	}
	if !ok && e.comp.IsChecker(inst.ModuleType) {
		return
	}
	if !ok {
		e.errorf(diag.CodeUnknownModule, "23.3.2", inst.Pos(), "module, interface or program %q is not defined", inst.ModuleType)
		if e.opts.KeepUnresolved {
			e.unresolved(n, sc, inst)
		}
		return
	}
	if def.Kind == sema.DefUDP {
		e.checkUDPInstance(def, inst)
		return // a primitive instance has no hierarchy below it
	}
	// Only a primitive instance may lack a name or have a strength or delay
	// (LRM 23.3.2, 29.8).
	if inst.Strength != nil || inst.Delay != nil {
		e.errorf(diag.CodeInvalidInstance, "23.3.2, 29.8", inst.Pos(), "%q is not a primitive: its instances take no strength or delay", inst.ModuleType)
	}
	for i := range inst.Instances {
		if in := &inst.Instances[i]; in.Name == "" {
			e.errorf(diag.CodeInvalidInstance, "23.3.2", in.Pos(), "an instance of %q needs a name", inst.ModuleType)
			return
		}
	}
	defScope, ok := e.model.DefinitionScope(def)
	if !ok {
		return
	}
	ov := e.overridesOf(n, sc, def, defScope, inst)
	for i := range inst.Instances {
		if e.cancelled() {
			return
		}
		in := &inst.Instances[i]
		els, dims := e.elements(n, sc, in)
		for _, el := range els {
			var place *arrayPlace
			if len(dims) > 0 {
				place = &arrayPlace{name: in.Name, dims: dims, pos: el.pos}
			}
			e.instance(def, el.name, n, in, ov, forwardedFor(n, in.Name), sc, func(child *Node) {
				if hasPortExpressions(def) {
					// Connections are not matched to port expressions;
					// unresolvedPorts declares the implicit nets they make.
					e.unresolvedPorts(n, sc, in)
					return
				}
				e.bindPorts(n, sc, child, in, len(els), place)
			})
		}
	}
}

// overridesOf is the parameter overrides an instantiation written in sc, in n,
// gives each of its instances.
func (e *elaborator) overridesOf(n *Node, sc *sema.Scope, def *sema.Definition, defScope *sema.Scope, inst *ast.Instantiation) map[string]override {
	names := overridable(defScope)
	ov := map[string]override{}
	for i := range inst.ParamOverrides {
		po := &inst.ParamOverrides[i]
		name := po.Name
		if name == "" {
			if i >= len(names) {
				e.errorf(diag.CodeTooManyParameters, "23.10.2.1", po.Pos(), "%q has %d overridable parameters, not %d", def.Name, len(names), len(inst.ParamOverrides))
				break
			}
			name = names[i]
		}
		if _, dup := ov[ident.Canon(name)]; dup {
			e.errorf(diag.CodeDuplicatePortConnection, "23.10", po.Pos(), "parameter %q of %q is overridden more than once", name, def.Name)
		}
		ov[ident.Canon(name)] = override{name: name, expr: po.ValueExpr, scope: sc, env: n.Env, at: po.Pos()}
	}
	return ov
}

type element struct {
	name string
	// pos is the element's position in each dimension of its instance
	// array, counted from the left of the declared range.
	pos []int
}

// arrayPlace is where one instance of an instance array sits in it.
type arrayPlace struct {
	name string  // the array's name, "u"
	dims [][]int // the indices of each dimension, in declaration order
	pos  []int   // this instance's position in each dimension
}

// elements expands an instance array "u[3:0][1:0]" into its elements, named
// "u[3][1]", ..., and returns the indices of each of its dimensions; a plain
// instance is one element and no dimensions.
func (e *elaborator) elements(n *Node, sc *sema.Scope, in *ast.Instance) ([]element, [][]int) {
	if len(in.UnpackedDims) == 0 {
		return []element{{name: in.Name}}, nil
	}
	els := []element{{name: in.Name}}
	var dims [][]int
	for i := range in.UnpackedDims {
		d := &in.UnpackedDims[i]
		idx, ok := e.indexes(sc, n.Env, d, in.Pos())
		if !ok {
			return nil, nil
		}
		dims = append(dims, idx)
		var next []element
		for _, base := range els {
			for j, k := range idx {
				next = append(next, element{name: ident.Elem(base.name, "["+strconv.Itoa(k)+"]"), pos: append(append([]int{}, base.pos...), j)})
				if len(next) > e.opts.MaxInstances {
					e.errorf(diag.CodeInstanceLimit, "", in.Pos(), "instance array %q is larger than the instance limit", in.Name)
					return nil, nil
				}
			}
		}
		els = next
	}
	return els, dims
}

// indexes lists the indices of one array dimension, in declaration order.
func (e *elaborator) indexes(sc *sema.Scope, env *sema.Env, d *ast.Dim, at ast.Position) ([]int, bool) {
	if d.LeftExpr == nil {
		e.errorf(diag.CodeNotConstant, "23.3.2", at, "an instance array needs a size")
		return nil, false
	}
	evalInt := func(x ast.Expr) (int64, bool) {
		c, ds := e.model.Eval(sc, x, env)
		e.addAll(ds)
		v, ok := c.Int64()
		if !ok && len(ds) == 0 {
			e.errorf(diag.CodeNotConstant, "23.3.2", x.Pos(), "an array bound must be a constant integer")
		}
		return v, ok
	}
	l, ok := evalInt(d.LeftExpr)
	if !ok {
		return nil, false
	}
	r, size := int64(0), int64(0)
	if d.RightExpr == nil {
		r, l, size = l-1, 0, l // "[N]" is [0:N-1]
	} else {
		if r, ok = evalInt(d.RightExpr); !ok {
			return nil, false
		}
		size = abs(l-r) + 1
	}
	if size < 0 || size > int64(e.opts.MaxInstances) {
		e.errorf(diag.CodeInstanceLimit, "", at, "instance array of %d elements exceeds the limit", size)
		return nil, false
	}
	out := make([]int, 0, size)
	step := int64(1)
	if l > r {
		step = -1
	}
	for k := l; ; k += step {
		out = append(out, int(k))
		if k == r {
			break
		}
	}
	return out, true
}

func abs(n int64) int64 {
	if n < 0 {
		return -n
	}
	return n
}

// hasPortExpressions reports whether def's port list has an entry that is not
// simply a signal of the module (LRM 23.2.2.1).
func hasPortExpressions(def *sema.Definition) bool {
	c, ok := def.Decl.(*ast.Container)
	return ok && slices.ContainsFunc(c.Ports, func(p ast.Port) bool { return p.Explicit || p.Ref != nil })
}

// valueShaped reports an expression that is plainly a value and cannot name a
// type: a literal or an operator applied to operands.
func valueShaped(e ast.Expr) bool {
	switch e.(type) {
	case *ast.Literal, *ast.Binary, *ast.Unary, *ast.Concat:
		return true
	}
	return false
}

// checkUDPInstance checks an instance of a primitive: a terminal for each of
// its ports, and at most two delays (LRM 29.8).
func (e *elaborator) checkUDPInstance(def *sema.Definition, inst *ast.Instantiation) {
	u, ok := def.Decl.(*ast.UDP)
	if !ok {
		return
	}
	if d := max(len(inst.Delay), len(inst.ParamOverrides)); d > 2 {
		e.errorf(diag.CodeInvalidInstance, "29.8", inst.Pos(), "a primitive instance takes at most two delays, not %d", d)
	}
	ports := e.comp.UDPPorts(u)
	for i := range inst.Instances {
		in := &inst.Instances[i]
		if len(in.Connections) != len(ports) {
			e.errorf(diag.CodeTooManyPorts, "29.8", in.Pos(), "primitive %q has %d terminals, not %d", def.Name, len(ports), len(in.Connections))
		}
	}
}

// noOverrideScope reports whether a local type parameter with no default is one
// that LRM 6.20.1 footnote 22 rules out: a localparam, or a parameter in the
// body of a module, interface or program that has a parameter port list. Those
// of packages, classes, blocks and the compilation unit are not judged here.
func noOverrideScope(sym *sema.Symbol, decl *ast.Parameter) bool {
	if decl.IsLocal {
		return true
	}
	if sym.Scope == nil {
		return false
	}
	switch sym.Scope.Kind {
	case sema.ScopeModule, sema.ScopeInterface, sema.ScopeProgram:
		return true
	}
	return false
}

// hasErrors reports whether any of ds is an error, not a warning or a note.
func hasErrors(ds []diag.Diagnostic) bool {
	for _, d := range ds {
		if d.Severity == diag.Error {
			return true
		}
	}
	return false
}
