package sema

import (
	"math"

	"github.com/jfetkotto/svparse/v2/ast"
)

// dependence is what of the scopes around a declaration its type and value may
// depend on. A specialization is made of a class's own parameters and of those
// values (LRM 8.25: in a module "each instance of the scope containing the
// generic class declaration creates a unique generic class", and a class nested
// in another is one for each specialization of it, LRM 8.23), so they are
// needed wherever the class is used, which may be where they have no name.
//
// It is read from the text, and holds whatever the values are: what is found
// may not matter in the end, and is then only more than was needed.
type dependence struct {
	// params are the parameters and genvars of the scopes around the
	// declaration that it names, directly or by way of what it names. A
	// localparam of a class is not one: what it names is.
	params []*Symbol
	// specs is set if it names a class that has parameters, or something such
	// a class gives it by inheritance.
	specs bool
	// away is set if it names an interface port or an instance, whose values
	// only the environment it is in knows.
	away bool
	// out is set if it names something by a hierarchical name (LRM 23.6), or
	// calls what may be found upward (LRM 23.8.1), or away is.
	out bool
}

// fixed reports whether a declaration means the same whatever values the
// parameters around it have.
func (d *dependence) fixed() bool { return len(d.params) == 0 && !d.specs && !d.away }

// maxDependence is how many declarations outside every class with parameters
// and every design element are followed to see whether one names a class with
// parameters. Past it, it is taken to.
const maxDependence = 256

type dependKey struct {
	sym *Symbol
	// value is set to count what its value depends on and its type does not:
	// the body of a function, the default of a parameter that has a type, the
	// initializer of a variable.
	value bool
}

// dependsOn is what the declaration of sym, a class or a member of one,
// depends on. It is the same for everyone who asks, so it is kept without a
// claim.
func (m *Model) dependsOn(sym *Symbol, value bool) *dependence {
	switch sym.Kind {
	case SymFunction, SymParameter, SymVariable:
	default:
		value = true
	}
	k := dependKey{sym, value}
	if d, ok := m.depends.Load(k); ok {
		return d.(*dependence)
	}
	w := dependWalk{m: m, from: sym.Scope, seen: map[*Symbol]bool{sym: true}}
	if (sym.Kind == SymParameter || sym.Kind == SymTypeParam) && w.given(sym) {
		w.params = append(w.params, sym)
	}
	w.declaration(sym, value)
	w.run()
	d, _ := m.depends.LoadOrStore(k, &w.dependence)
	return d.(*dependence)
}

// around is what the class sym, declared inside another class with parameters
// or in a design element, takes from there. Most classes are in neither.
func (m *Model) around(sym *Symbol) []*Symbol {
	for s := sym.Scope; s != nil; s = s.Parent {
		if givesValues(s) {
			return m.dependsOn(sym, true).params
		}
	}
	return nil
}

// givesValues reports whether what is declared in s may have a value of its own
// for each instance of a design element or specialization of a class.
func givesValues(s *Scope) bool {
	switch s.Kind {
	case ScopeModule, ScopeInterface, ScopeProgram, ScopeGenerate:
		return true
	case ScopeClass:
		cl, ok := s.nodeClass()
		return ok && len(cl.Params) > 0
	}
	return false
}

// exprDependsOn is dependsOn for the values ovs written in scope s.
func (m *Model) exprDependsOn(s *Scope, ovs []ast.ParamOverride) *dependence {
	if d, ok := m.depends.Load(&ovs[0]); ok {
		return d.(*dependence)
	}
	w := dependWalk{m: m, from: s, seen: map[*Symbol]bool{}}
	for i := range ovs {
		if ovs[i].ValueExpr != nil {
			w.walk(s, ovs[i].ValueExpr)
		}
	}
	w.run()
	d, _ := m.depends.LoadOrStore(&ovs[0], &w.dependence)
	return d.(*dependence)
}

// defaultDependsOn is dependsOn for the default of the parameter p of the class
// with scope cs. Its other parameters count as around it.
func (m *Model) defaultDependsOn(cs *Scope, p *ast.Parameter) *dependence {
	if d, ok := m.depends.Load(p); ok {
		return d.(*dependence)
	}
	w := dependWalk{m: m, from: cs, seen: map[*Symbol]bool{}}
	w.walk(cs, p.DefaultExpr)
	w.run()
	d, _ := m.depends.LoadOrStore(p, &w.dependence)
	return d.(*dependence)
}

// restsOnInstance reports whether the value of one of es, constant expressions written in
// scope s, may differ between instances: it takes that of a parameter that an instance may
// override (LRM 23.10) or of a genvar, directly or through a localparam or function.
func (m *Model) restsOnInstance(s *Scope, es []ast.Expr) bool {
	w := dependWalk{m: m, from: s, seen: map[*Symbol]bool{}, final: true}
	for _, e := range es {
		if e != nil {
			w.walk(s, e)
		}
	}
	w.run()
	return !w.fixed() || w.out
}

// dependWalk follows the names of a declaration to what they stand for.
type dependWalk struct {
	dependence
	m    *Model
	from *Scope // where the declaration is, whose parameters count
	seen map[*Symbol]bool
	todo []*Symbol
	far  int // declarations followed that no parameter is around
	// bases holds the classes whose extends clause was walked.
	bases map[*Scope]bool
	// enums holds the enums that were walked.
	enums map[*ast.Enum]bool
	// final is set to follow a localparam to what it is given, and count only
	// what an instance decides: a parameter it may override, or a genvar.
	final bool
}

func (w *dependWalk) run() {
	for len(w.todo) > 0 {
		sym := w.todo[len(w.todo)-1]
		w.todo = w.todo[:len(w.todo)-1]
		w.declaration(sym, true)
	}
}

// declaration walks the text of sym's declaration; see dependKey for value.
func (w *dependWalk) declaration(sym *Symbol, value bool) {
	s := sym.Scope
	switch d := sym.Decl.(type) {
	case *ast.Class:
		if sym.Child != nil {
			w.walk(sym.Child, d)
			for _, body := range w.m.OutOfBlockBodies(sym.Child) {
				in := sym.Child
				if own, ok := w.m.ScopeOf(body); ok {
					in = own
				}
				w.walk(in, body)
			}
		}
	case *ast.Function:
		if sym.Child != nil {
			s = sym.Child
		}
		if value {
			w.walk(s, d)
			return
		}
		w.walk(sym.Scope, &d.ReturnType)
		for _, a := range formalArgs(sym) {
			w.walk(s, &a.Type)
			w.dims(s, a.UnpackedDims)
		}
	case *ast.Parameter:
		w.walk(s, &d.Type)
		w.dims(s, d.UnpackedDims)
		typed := d.Type.Name != "" && d.Type.Name != "type" || len(d.Type.PackedDims) > 0
		if d.DefaultExpr != nil && (value || !typed) && !w.given(sym) {
			w.walk(s, d.DefaultExpr)
		}
	case *ast.Variable:
		w.walk(s, &d.Type)
		w.dims(s, d.UnpackedDims)
		if d.InitialExpr != nil && value {
			w.walk(s, d.InitialExpr)
		}
	case *ast.EnumMember:
		if e, ok := sym.Owner.(*ast.Enum); ok && !w.enums[e] { // once for all its members
			if w.enums == nil {
				w.enums = map[*ast.Enum]bool{}
			}
			w.enums[e] = true
			w.walk(s, e)
		}
	case *ast.PatternBind:
		w.away = true // its type is that of what it is matched against
	case nil:
	default:
		w.walk(s, d)
		if sym.Redeclared != nil {
			w.walk(s, sym.Redeclared)
		}
	}
}

func (w *dependWalk) dims(s *Scope, dims []ast.Dim) {
	for i := range dims {
		for _, x := range []ast.Expr{dims[i].LeftExpr, dims[i].RightExpr} {
			if x != nil {
				w.walk(s, x)
			}
		}
	}
}

// walk notes every name in n, written in scope s, looked up as the binder does
// (LRM 26.3).
func (w *dependWalk) walk(s *Scope, n ast.Node) {
	refs := refWalk{s: s, scopes: true}
	ast.Inspect(n, func(x ast.Node) bool {
		if x == nil {
			return false
		}
		if x != n {
			if in, ok := w.m.ScopeOf(x); ok && in != s {
				w.walk(in, x)
				return false
			}
		}
		if t, ok := x.(*ast.Type); ok && t.InterfacePort != "" {
			w.away = true
		}
		w.out = w.out || w.away || w.leaves(s, x)
		refs.found = refs.found[:0]
		deeper := refs.visit(x)
		for _, sym := range refs.found {
			w.refer(s, sym)
		}
		return deeper
	})
}

// leaves reports whether x, written in s, is a name that may lead out of the
// scopes around s: one that starts at an instance, a port, a block or a module,
// or at nothing declared there.
func (w *dependWalk) leaves(s *Scope, x ast.Node) bool {
	var e ast.Expr
	switch x := x.(type) {
	case *ast.MemberSelect:
		e = x.X
	case *ast.Call:
		e = x.Func
	}
	for {
		switch x := e.(type) {
		case *ast.MemberSelect:
			e = x.X
			continue
		case *ast.Index:
			e = x.X
			continue
		case *ast.Ident:
			sym := s.Lookup(x.Name).Symbol
			return sym == nil || sym.Kind == SymPort || !isValueKind(sym.Kind) && !sym.Kind.IsType() && sym.Kind != SymFunction && sym.Kind != SymTask
		}
		return false
	}
}

// given reports whether the value of the parameter sym is given from outside
// its declaration: by a specialization or an instance, or by an environment
// that has it (see around).
func (w *dependWalk) given(sym *Symbol) bool {
	if w.final && ParamIsLocal(sym) {
		return false
	}
	return !w.inPackage(sym) && (!ParamIsLocal(sym) || sym.Scope.Kind != ScopeClass && givesValues(sym.Scope)) && w.encloses(sym.Scope)
}

// encloses reports whether s is around the declaration.
func (w *dependWalk) encloses(s *Scope) bool {
	for in := w.from; in != nil; in = in.Parent {
		if in == s {
			return true
		}
	}
	return false
}

func (w *dependWalk) inPackage(sym *Symbol) bool {
	return sym.Scope.Kind == ScopePackage || sym.Scope.Kind == ScopeUnit
}

// refer notes that a name written in scope s stands for sym.
func (w *dependWalk) refer(s *Scope, sym *Symbol) {
	if sym.Scope == nil {
		return
	}
	if sym.Scope.Kind == ScopeClass {
		w.inherited(s, sym)
	}
	if w.seen[sym] {
		return
	}
	w.seen[sym] = true
	switch sym.Kind {
	case SymInstance, SymModule, SymProgram:
		w.away = true // in an instance, for the name of a nested module too (LRM 23.4)
		return
	case SymGenvar:
		if w.encloses(sym.Scope) {
			w.params = append(w.params, sym)
		}
		return
	case SymParameter, SymTypeParam:
		if w.given(sym) {
			w.params = append(w.params, sym)
		}
	case SymClass:
		decl, ok := sym.Decl.(*ast.Class)
		if !ok {
			return
		}
		w.specs = w.specs || len(decl.Params) > 0
		if w.m.outside(sym.Scope) {
			return // it is made with nothing from around it
		}
	}
	if w.m.outside(sym.Scope) {
		if w.far++; w.far > maxDependence {
			w.specs = true
			return
		}
	}
	w.todo = append(w.todo, sym)
}

// outside reports whether nothing around s gives values.
func (m *Model) outside(s *Scope) bool {
	for ; s != nil; s = s.Parent {
		if givesValues(s) {
			return false
		}
	}
	return true
}

// inherited notes what the member sym of a class, named in scope s, takes from
// the extends clauses by which s inherits it.
func (w *dependWalk) inherited(s *Scope, sym *Symbol) {
	cs := w.m.heir(s, sym)
	for n := 0; cs != nil && cs != sym.Scope && n < math.MaxInt16; n++ {
		if cl, ok := cs.nodeClass(); ok && len(cl.ExtendsTypes) > 0 {
			if t := &cl.ExtendsTypes[0]; !w.seenBase(cs) {
				w.walk(cs, t)
			}
		}
		cs = w.m.superScope(cs)
	}
}

func (w *dependWalk) seenBase(cs *Scope) bool {
	if w.bases[cs] {
		return true
	}
	if w.bases == nil {
		w.bases = map[*Scope]bool{}
	}
	w.bases[cs] = true
	return false
}

// heir is the scope of the class around s that inherits the class member sym,
// or nil if sym is a member of a class around s itself, or of an unrelated one.
func (m *Model) heir(s *Scope, sym *Symbol) *Scope {
	if sym.Scope == nil || sym.Scope.Kind != ScopeClass {
		return nil
	}
	for ; s != nil; s = s.Parent {
		if s == sym.Scope {
			return nil
		}
		if s.Kind == ScopeClass && m.inherits(s, sym.Scope) {
			return s
		}
	}
	return nil
}

// inherits reports whether the class scope cs derives from the class scope base,
// through a chain of any length (see inheritedMember).
func (m *Model) inherits(cs, base *Scope) bool {
	slow := cs
	for sc, n := m.superScope(cs), 0; sc != nil; sc, n = m.superScope(sc), n+1 {
		if sc == base {
			return true
		}
		if n%2 == 1 {
			if slow = m.superScope(slow); slow == sc {
				return false
			}
		}
	}
	return false
}
