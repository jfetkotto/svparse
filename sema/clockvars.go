package sema

import (
	"strings"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/internal/ident"
)

// clockvarWalker checks every "cb.x" of a file: that the clocking block cb
// declares a clockvar x (LRM 14.7), and that a clockvar is driven only by a
// procedural nonblocking assignment to an output (LRM 14.16).
//
// It is a walk of its own over the whole syntax tree, not part of the name
// walker's binding: every expression of the file is reached, whatever kind of
// item holds it (gate terminals and delays, defparams, specify paths and
// timing checks, modports, clocking items), so no position can be missed by a
// construct the name walker does not bind. TestClockvarWalkReachesEverySelect
// holds that every member select of the test suites is reached.
//
// cb is looked up from the scope the expression is in (s), not matched by
// spelling: a variable, argument, class property or block item declared nearer
// hides a clocking block of the same name (LRM 23.9). hide holds the names in
// scope that the scope tables do not have: the items of a checker, whose scope
// is not modelled, the class names in the constraints of randomize() with, an
// array method's iterator, a randsequence production's arguments and the
// values of the productions of a rule, and the variables of a foreach in a
// constraint. A checker item hides a clocking block only after its
// declaration (LRM 6.5).
//
// Only a head spelled like one of the design's clocking blocks is looked up
// (clockingNames): no other name can resolve to one.
type clockvarWalker struct {
	c    *nameChecker
	s    *Scope
	hide *hideFrame
	// valued are the productions that return a value, of the randsequence
	// w is in (LRM 18.17.7).
	valued map[string]bool
}

// framedWalker is a walker and the frame of the names it adds, allocated
// together.
type framedWalker struct {
	w clockvarWalker
	f hideFrame
}

// hideFrame is the names one unit hides, chained to those of the units
// around it, so that entering a unit copies nothing.
type hideFrame struct {
	names []declName
	one   [1]declName // the storage of names when there is one
	up    *hideFrame
}

func (w *clockvarWalker) Visit(n ast.Node) ast.Visitor {
	if n == nil {
		return nil
	}
	if shadowedDefinition(w.c.m, n) {
		return nil // a definition that is not modelled (see nameWalker)
	}
	switch n := n.(type) {
	case *ast.MemberSelect:
		w.seen(n)
		if k, member := w.clockvarOf(n); k != nil {
			if _, found := clockvarDirection(k, member); !found {
				w.c.clockingErr("14.7", n.Pos(), "clocking block "+k.Name+" has no signal "+member+"")
			}
		}
	case *ast.Assign:
		w.drive(n.LHS, n.Op)
	case *ast.ContinuousAssign:
		// Its assignments are not procedural ones: what they drive is
		// checked here, and their sides walked as expressions.
		for _, d := range n.Delay {
			ast.Walk(w, d)
		}
		for i := range n.Assigns {
			a := &n.Assigns[i]
			// A clockvar as the target is reported once, as a continuous
			// drive, whether or not the block declares it.
			if k, _ := w.clockvarOf(a.LHS); k != nil {
				w.seen(unparen(a.LHS).(*ast.MemberSelect))
			} else if a.LHS != nil {
				ast.Walk(w, a.LHS)
			}
			w.drive(a.LHS, "")
			if a.RHS != nil {
				ast.Walk(w, a.RHS)
			}
			if a.Control != nil {
				ast.Walk(w, a.Control)
			}
		}
		return nil
	case *ast.Call:
		if n.Constraints != nil || n.With != nil {
			w.call(n)
			return nil
		}
	case *ast.Class:
		// A class whose base cannot be found inherits members that may hide
		// cb: nothing in it is checked, as for its other names.
		if cs, ok := w.c.m.ScopeOf(n); ok && w.c.m.hasOpenBase(cs) {
			w.skip(n)
			return nil
		}
	case *ast.Function:
		if w.openMethod(n.Scope) {
			w.skip(n)
			return nil
		}
	case *ast.Task:
		if w.openMethod(n.Scope) {
			w.skip(n)
			return nil
		}
	case *ast.Constraint:
		if n.Scope != "" {
			// "constraint C::c { ... }" is resolved in class C (LRM 18.5.1).
			csym := w.c.m.classOf(w.s.Lookup(n.Scope).Symbol, 0)
			if csym == nil || csym.Child == nil || w.c.m.hasOpenBase(csym.Child) {
				w.skip(n)
				return nil
			}
			return w.in(csym.Child, nil)
		}
	case *ast.Bind:
		// The connections of a bound instance are resolved in the target
		// (LRM 23.11).
		if ts := w.bindTarget(n.Target); ts != nil && n.Inst != nil {
			ast.Walk(w.in(ts, nil), n.Inst)
		} else {
			w.skip(n)
		}
		return nil
	case *ast.Checker:
		var names []declName
		names = argNames(names, n.Ports, true)
		names = declNames(names, n.Body, true)
		return w.in(w.s, names)
	case *ast.CoverBin:
		// In the with clause of a bin, item is the candidate value (LRM
		// 19.5.1.1); elsewhere in a covergroup it is what is in scope.
		if n.With == nil {
			break
		}
		with := n.With
		n2 := *n
		n2.With = nil
		ast.Walk(w, &n2)
		ast.Walk(w.inOne("item"), with)
		return nil
	case *ast.ConstraintForeach:
		if n.Array != nil {
			ast.Walk(w, n.Array)
		}
		var names []declName
		for _, v := range n.Vars {
			names = append(names, declName{name: v})
		}
		if n.Body != nil {
			ast.Walk(w.in(w.s, names), n.Body)
		}
		return nil
	case *ast.RandSequence:
		// A production's name is not in scope across the randsequence: only
		// in a rule that generates it, and only if it returns a value
		// (RandRule).
		var valued map[string]bool
		for i := range n.Productions {
			if t := n.Productions[i].ReturnType; t.Name != "void" && (t.Name != "" || len(t.PackedDims) > 0) {
				if valued == nil {
					valued = map[string]bool{}
				}
				valued[canonName(n.Productions[i].Name)] = true
			}
		}
		nw := &clockvarWalker{c: w.c, s: w.s, hide: w.hide, valued: valued}
		return nw
	case *ast.RandProduction:
		// Its arguments are in scope throughout the production (LRM
		// 18.17.7).
		return w.in(w.s, argNames(nil, n.Args, false))
	case *ast.RandRule:
		// Within a rule, a variable is implicitly declared for each
		// production of the rule that returns a value (LRM 18.17.7).
		var names []declName
		for _, el := range n.Elems {
			ast.Inspect(el, func(x ast.Node) bool {
				switch it := x.(type) {
				case *ast.RandCode:
					return false
				case *ast.RandItem:
					if w.valued[canonName(it.Name)] {
						names = append(names, declName{name: it.Name})
					}
				}
				return true
			})
		}
		return w.in(w.s, names)
	case *ast.RandCode:
		return w.in(w.s, declNames(nil, n.Decls, true))
	case *ast.GenerateFor:
		// The header sees the loop's genvar, which lives in the body's scope
		// (LRM 27.4).
		hw := w
		if bs, ok := w.c.m.ScopeOf(n.Body); ok && n.Body != nil {
			hw = w.in(bs, nil)
		} else if n.Genvar {
			hw = w.in(w.s, []declName{{name: n.Var}})
		}
		for _, x := range []ast.Node{n.Init, n.Cond, n.Step} {
			if x != nil {
				ast.Walk(hw, x)
			}
		}
		if n.Body != nil {
			ast.Walk(hw, n.Body)
		}
		return nil
	case *ast.If:
		if n.Pattern == nil {
			break
		}
		// The subject and the else branch are outside the pattern's scope.
		inner := w
		if s, ok := w.c.m.ScopeOf(n); ok {
			inner = w.in(s, nil)
		}
		for _, x := range []ast.Node{n.Cond, n.Else} {
			if x != nil {
				ast.Walk(w, x)
			}
		}
		for _, x := range []ast.Node{n.Pattern, n.Guard, n.Then} {
			if x != nil {
				ast.Walk(inner, x)
			}
		}
		return nil
	case *ast.Conditional:
		// "x matches p ? a : b" (LRM 12.6.3): the pattern's variables are
		// seen by the guards and by a, not by b.
		cs, ok := w.c.m.ScopeOf(n)
		if !ok {
			return w
		}
		inner := w.in(cs, nil)
		ast.Walk(inner, n.Cond)
		ast.Walk(inner, n.Then)
		ast.Walk(w, n.Else)
		return nil
	case *ast.CaseItem:
		s, ok := w.c.m.ScopeOf(n)
		if !ok {
			break
		}
		for _, p := range n.Exprs {
			ast.Walk(w, p)
		}
		inner := w.in(s, nil)
		if n.Guard != nil {
			ast.Walk(inner, n.Guard)
		}
		if n.Body != nil {
			ast.Walk(inner, n.Body)
		}
		return nil
	}
	if _, isExpr := n.(ast.Expr); isExpr {
		return w // no other expression opens a scope
	}
	// A unit that declares names: one the scope tables have opens its scope;
	// one they do not (inside a checker) hides its names within it.
	if s, ok := w.c.m.ScopeOf(n); ok {
		return w.in(s, nil)
	}
	if names := unitNames(n); len(names) > 0 {
		return w.in(w.s, names)
	}
	return w
}

// in is a walker for scope s with names added to what w hides.
func (w *clockvarWalker) in(s *Scope, names []declName) *clockvarWalker {
	if len(names) == 0 {
		if s == w.s {
			return w
		}
		return &clockvarWalker{c: w.c, s: s, hide: w.hide, valued: w.valued}
	}
	fw := &framedWalker{w: clockvarWalker{c: w.c, s: s, valued: w.valued}, f: hideFrame{names: names, up: w.hide}}
	fw.w.hide = &fw.f
	return &fw.w
}

// inOne is in(w.s, name) for one name in scope throughout, without the
// slice.
func (w *clockvarWalker) inOne(name string) *clockvarWalker {
	fw := &framedWalker{w: clockvarWalker{c: w.c, s: w.s, valued: w.valued}, f: hideFrame{one: [1]declName{{name: name}}, up: w.hide}}
	fw.f.names = fw.f.one[:]
	fw.w.hide = &fw.f
	return &fw.w
}

// hidden reports whether w hides the name id is spelled with, where id is.
func (w *clockvarWalker) hidden(id *ast.Ident) bool {
	for f := w.hide; f != nil; f = f.up {
		for _, d := range f.names {
			if ident.Same(d.name, id.Name) && (!d.positioned || before(d.at, id.Pos())) {
				return true
			}
		}
	}
	return false
}

// clockvarOf returns the clocking block whose clockvar e, "cb.x", names and
// the clockvar's name, or nil when e is not such a name where w is.
func (w *clockvarWalker) clockvarOf(e ast.Expr) (*ast.Clocking, string) {
	m, ok := unparen(e).(*ast.MemberSelect)
	if !ok || w.s == nil || m.Member == "" { // "cb." is a syntax error already
		return nil, ""
	}
	var name string
	switch x := m.X.(type) {
	case *ast.Ident:
		if !w.c.clockingNames[canonName(x.Name)] || w.hidden(x) {
			return nil, ""
		}
		name = x.Name
	case *ast.ScopedName:
		// "local::cb" in the constraints of randomize() with is cb of the
		// scope of the call, whatever the object's class declares (LRM
		// 18.7.1).
		path, ok := scopedPath(x)
		if !ok || len(path) != 2 || path[0] != "local" || !w.c.clockingNames[canonName(path[1])] {
			return nil, ""
		}
		name = path[1]
	default:
		return nil, ""
	}
	if sym := w.s.Lookup(name).Symbol; sym != nil && sym.Kind == SymClocking {
		if k, ok := sym.Decl.(*ast.Clocking); ok {
			return k, m.Member
		}
	}
	return nil, ""
}

// drive checks the target of an assignment: a clockvar is driven by a
// procedural nonblocking assignment, and only an output one (LRM 14.16). op
// is the assignment operator, "" for a continuous assignment.
func (w *clockvarWalker) drive(lhs ast.Expr, op string) {
	k, member := w.clockvarOf(lhs)
	if k == nil {
		return
	}
	if op == "" {
		w.c.clockingErr("14.16", lhs.Pos(), "a clocking drive is a procedural nonblocking assignment, not a continuous one")
		return
	}
	dir, found := clockvarDirection(k, member)
	switch {
	case !found: // reported as a missing clockvar
	case op != "<=":
		w.c.clockingErr("14.16", lhs.Pos(), "a clocking drive is a nonblocking assignment")
	case dir == "input":
		w.c.clockingErr("14.16", lhs.Pos(), "clockvar "+member+" is an input and cannot be driven")
	}
}

// call walks a call with a "with" clause. Of an array method, the iterator,
// named by its argument or "item" when it has none, hides what is outside in
// the "with" expression (LRM 7.12). Of randomize, the names of the inline
// constraints are looked up in the object's class first (LRM 18.7): all of
// them, or in a restricted block, "with (a, b) { ... }", those that begin
// with a listed name. "with ()" is read as unrestricted (see
// inlineConstraints).
func (w *clockvarWalker) call(call *ast.Call) {
	ast.Walk(w, call.Func)
	for _, a := range call.Args {
		ast.Walk(w, a)
	}
	for _, a := range call.WithVars {
		ast.Walk(w, a)
	}
	if call.Constraints == nil {
		iter := "item"
		if len(call.Args) > 0 {
			id, ok := call.Args[0].(*ast.Ident)
			if !ok {
				ast.Walk(w, call.With)
				return
			}
			iter = id.Name
		}
		ast.Walk(w.inOne(iter), call.With)
		return
	}
	// Only a method call has an object whose class is searched: in the scope
	// randomize, "randomize(a) with (b) { ... }", every name is the caller's.
	var names []declName
	f, method := call.Func.(*ast.MemberSelect)
	if method && (call.With != nil || len(call.WithVars) > 0) {
		for _, v := range append([]ast.Expr{call.With}, call.WithVars...) {
			if id, ok := unparen(v).(*ast.Ident); ok {
				names = append(names, declName{name: id.Name})
			}
		}
	} else if method {
		var cs *Scope
		if b, _ := w.c.m.Query(w.s, f.X); b != nil {
			if cl, isClass := Resolve(b.Type()).(*Class); isClass {
				cs = w.c.m.newBinder(w.s).scopeOfClass(cl)
			}
		}
		if cs == nil || w.c.m.hasOpenBase(cs) {
			w.skip(call.Constraints)
			return
		}
		for k, i := cs, 0; k != nil && i < baseChainLimit; k, i = w.c.m.superScope(k), i+1 {
			for _, sym := range k.Symbols() {
				names = append(names, declName{name: sym.Name})
			}
		}
	}
	ast.Walk(w.in(w.s, names), call.Constraints)
}

// openMethod reports whether class, the qualifier of an out-of-block method,
// names a class whose base cannot be found.
func (w *clockvarWalker) openMethod(class string) bool {
	if class == "" || w.s == nil {
		return false
	}
	csym := w.c.m.classOf(w.s.Lookup(class).Symbol, 0)
	return csym != nil && csym.Child != nil && w.c.m.hasOpenBase(csym.Child)
}

// bindTarget is the scope the instance of a bind directive is placed in: the
// design element named, or that of the instance a hierarchical name reaches
// (LRM 23.11). It is nil when the target cannot be found.
func (w *clockvarWalker) bindTarget(target string) *Scope {
	path := strings.Split(target, ".")
	def, ok := w.c.m.comp.Lookup(path[0])
	if !ok {
		return nil
	}
	s, ok := w.c.m.DefinitionScope(def)
	for _, name := range path[1:] {
		if !ok || s == nil {
			return nil
		}
		sym := s.Lookup(name).Symbol
		if sym == nil || sym.Kind != SymInstance {
			return nil
		}
		if def, ok = w.c.m.comp.Lookup(sym.Target); !ok {
			return nil
		}
		s, ok = w.c.m.DefinitionScope(def)
	}
	if !ok {
		return nil
	}
	return s
}

// skip passes over n, which is deliberately not checked.
func (w *clockvarWalker) skip(n ast.Node) {
	if w.c.clockvarSeen == nil {
		return
	}
	ast.Inspect(n, func(x ast.Node) bool {
		if m, ok := x.(*ast.MemberSelect); ok {
			w.c.clockvarSeen(m)
		}
		return true
	})
}

func (w *clockvarWalker) seen(m *ast.MemberSelect) {
	if w.c.clockvarSeen != nil {
		w.c.clockvarSeen(m)
	}
}

// declName is a name a unit declares, and, if positioned, where: it is then
// in scope only after that, else throughout the unit.
type declName struct {
	name       string
	at         ast.Position
	positioned bool
}

func argNames(out []declName, args []ast.Arg, positioned bool) []declName {
	for i := range args {
		d := declName{name: args[i].Name, positioned: positioned}
		if positioned {
			d.at = args[i].Pos()
		}
		out = append(out, d)
	}
	return out
}

// declNames adds the names that ds declare. A generate region makes no scope:
// what it declares is the enclosing unit's (LRM 27.3). With positioned, each
// name hides only after its declaration (LRM 6.5).
func declNames(out []declName, ds []ast.Decl, positioned bool) []declName {
	for _, d := range ds {
		at := ast.Position{}
		if positioned {
			at = d.Pos()
		}
		switch k := d.(type) {
		case *ast.Clocking:
			out = append(out, declName{name: k.Name, at: at, positioned: positioned})
		case *ast.GenerateRegion:
			out = declNames(out, k.Body, positioned)
		}
		for _, dn := range declaredNames(d) {
			out = append(out, declName{name: dn.name, at: at, positioned: positioned})
		}
	}
	return out
}

// unitNames are the names a unit the scope tables do not have (one inside a
// checker) declares for its own body: a subroutine's arguments and locals, a
// block's, a generate block's or a loop's declarations, the ports of a
// property, sequence, covergroup or let (LRM 23.9).
func unitNames(n ast.Node) []declName {
	switch u := n.(type) {
	case *ast.Function:
		return declNames(argNames(nil, u.Args, false), u.Decls, false)
	case *ast.Task:
		return declNames(argNames(nil, u.Args, false), u.Decls, false)
	case *ast.Block:
		return declNames(nil, u.Decls, false)
	case *ast.GenerateBlock:
		return declNames(nil, u.Body, false)
	case *ast.For:
		return declNames(nil, u.InitDecls, false)
	case *ast.Foreach:
		var out []declName
		for _, v := range u.Vars {
			out = append(out, declName{name: v})
		}
		return out
	case *ast.PropertyDecl:
		return declNames(argNames(nil, u.Ports, false), u.Decls, false)
	case *ast.SequenceDecl:
		return declNames(argNames(nil, u.Ports, false), u.Decls, false)
	case *ast.Covergroup:
		return argNames(argNames(nil, u.Ports, false), u.SamplePorts, false)
	case *ast.Let:
		var out []declName
		for i := range u.Ports {
			out = append(out, declName{name: u.Ports[i].Name})
		}
		return out
	}
	return nil
}
