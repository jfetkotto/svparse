package sema

import (
	"sort"
	"strings"

	"github.com/jfetkotto/svparse/v2/ast"
)

// Result is the outcome of a name lookup.
type Result struct {
	// Symbol is the declaration found, or nil.
	Symbol *Symbol
	// Via names the package a symbol was imported from, "" for a name found
	// in the scope chain itself.
	Via string
	// Ambiguous lists the candidates when two wildcard imports supply the name
	// (LRM 26.3): Symbol is then nil.
	Ambiguous []*Symbol
}

// Found reports whether the lookup found exactly one symbol.
func (r Result) Found() bool { return r.Symbol != nil }

// maxDepth bounds every chain a lookup follows (imports, base classes,
// typedefs), so a cyclic program cannot loop.
const maxDepth = 64

// Lookup resolves an unqualified name as seen from s, following LRM 23.9: the
// scope's own declarations, then its explicit imports, then its wildcard
// imports, then (for a class) the members its base classes inherit, then the
// enclosing scope, out to $unit. Names a module or package reaches by wildcard
// import are found only if no declaration of the same name is in scope. Of
// $unit only what comes before the design element or other declaration s is in
// is seen, tasks and functions excepted (LRM 3.12.1).
func (s *Scope) Lookup(name string) Result { return s.lookup(name, nil) }

// lookup is Lookup as part of the walk w that resolves base classes, or of
// none for nil: a name looked up to find a base class can be inherited from
// the base of an enclosing class, which w must see to stop a cycle.
func (s *Scope) lookup(name string, w *baseWalk) Result {
	before := 0
	for sc, n := s, 0; sc != nil && n < 10000; sc, n = sc.Parent, n+1 {
		if before == 0 {
			before = sc.ordinal
		}
		upTo := 0
		if sc.Kind == ScopeUnit {
			upTo = before
		}
		if r, ok := sc.lookupIn(name, upTo, w); ok {
			return r
		}
	}
	return Result{}
}

// lookupIn looks name up in s alone. A positive before, for the unit scope,
// is the number of the declaration the reference is in: what the unit
// declares or imports after it is not seen, tasks and functions excepted
// (LRM 3.12.1). Filtering here, not on a copy of the scope, keeps a lookup
// that reaches $unit from allocating. w is as for lookup.
func (s *Scope) lookupIn(name string, before int, w *baseWalk) (Result, bool) {
	k := key(name)
	if sym, ok := s.syms[k]; ok && (before <= 0 || s.nameAt[k] <= before || sym.Kind == SymFunction || sym.Kind == SymTask) {
		return Result{Symbol: sym}, true
	}
	if pkg, ok := s.explicit[k]; ok && (before <= 0 || s.explicitAt[k] <= before) {
		if sym, ok := s.model().packageMember(pkg, name, nil); ok {
			return Result{Symbol: sym, Via: pkg}, true
		}
	}
	var found []*Symbol
	via := ""
	for i, pkg := range s.wildcards {
		if before > 0 && i < len(s.wildcardAt) && s.wildcardAt[i] > before {
			continue
		}
		if sym, ok := s.model().packageMember(pkg, name, nil); ok {
			dup := false
			for _, f := range found {
				dup = dup || f == sym
			}
			if !dup {
				found = append(found, sym)
				via = pkg
			}
		}
	}
	switch len(found) {
	case 1:
		return Result{Symbol: found[0], Via: via}, true
	case 0:
	default:
		return Result{Ambiguous: found}, true
	}
	if s.Kind == ScopeClass {
		if sym, ok := s.model().inheritedMember(s, name, 0, w); ok {
			return Result{Symbol: sym}, true
		}
	}
	return Result{}, false
}

// packageMember finds name as a package user sees it with pkg::name: a
// declaration of the package, or a name it exports from another package (LRM
// 26.6). Names a package merely imports are not visible through it.
func (m *Model) packageMember(pkg, name string, seen map[string]bool) (*Symbol, bool) {
	if seen[pkg] || len(seen) > maxDepth {
		return nil, false
	}
	def, ok := m.comp.Package(pkg)
	if !ok {
		return nil, false
	}
	sc, ok := m.defs[def]
	if !ok {
		return nil, false
	}
	if sym, ok := sc.syms[key(name)]; ok {
		return sym, true
	}
	if seen == nil {
		seen = map[string]bool{}
	}
	seen[pkg] = true
	for _, e := range sc.exports {
		if e.name != "*" && !sameName(e.name, name) {
			continue
		}
		if e.pkg == "*" {
			// "export *::*": anything the package itself imports.
			if sym, ok := sc.importedMember(name, seen); ok {
				return sym, true
			}
			continue
		}
		if sym, ok := m.packageMember(e.pkg, name, seen); ok {
			return sym, true
		}
	}
	return nil, false
}

// importedMember resolves name through the scope's own imports only.
func (s *Scope) importedMember(name string, seen map[string]bool) (*Symbol, bool) {
	if pkg, ok := s.explicit[key(name)]; ok {
		if sym, ok := s.model().packageMember(pkg, name, seen); ok {
			return sym, true
		}
	}
	for _, pkg := range s.wildcards {
		if sym, ok := s.model().packageMember(pkg, name, seen); ok {
			return sym, true
		}
	}
	return nil, false
}

// inheritedMember finds name among the members the class scope inherits from
// its base classes, as part of the walk w (see lookup).
func (m *Model) inheritedMember(cs *Scope, name string, depth int, w *baseWalk) (*Symbol, bool) {
	if depth > maxDepth {
		return nil, false
	}
	super := m.superScopeIn(cs, depth, w)
	if super == nil {
		return nil, false
	}
	if sym, ok := super.syms[key(name)]; ok {
		return sym, true
	}
	return m.inheritedMember(super, name, depth+1, w)
}

// superScope returns the scope of the base class of the class cs opens, or nil
// if there is none or it cannot be resolved (a type parameter, an unknown name).
func (m *Model) superScope(cs *Scope) *Scope { return m.superScopeIn(cs, 0, nil) }

// superScopeIn is superScope within a search depth deep, as part of the walk
// w (see lookup).
func (m *Model) superScopeIn(cs *Scope, depth int, w *baseWalk) *Scope {
	if sym := m.extendsClassIn(cs, depth, w); sym != nil && sym.Child != cs {
		return sym.Child
	}
	return nil
}

// extendsClass is the class symbol the "extends" clause of the class cs opens
// names, following typedefs, or nil. Unlike superScope it may be the class
// itself, which a check needs to see to report it (LRM 8.13).
func (m *Model) extendsClass(cs *Scope, depth int) *Symbol { return m.extendsClassIn(cs, depth, nil) }

// baseWalk is one resolution of the base classes of class scopes. Finding a
// base class can need the members another class inherits, and so its base,
// and in "typedef A T; class A extends T::B" with a class B nested in A that
// extends a name not B's own, the base of A again: open holds the classes
// whose base is being found, and one reached again has none, which ends the
// cycle. memo holds what the walk found, so a class's base is found once.
type baseWalk struct {
	open []*Scope
	memo map[*Scope]*Symbol
}

// extendsClassIn is extendsClass as part of the walk w. The model works out
// the base of every class once it has built their scopes (see findBases), so
// that a lookup reads it and never resolves a base class itself; a scope it
// does not hold, such as one looked up while the model is built, is resolved
// in a walk of its own.
func (m *Model) extendsClassIn(cs *Scope, depth int, w *baseWalk) *Symbol {
	if w == nil {
		if sym, ok := m.bases[cs]; ok {
			return sym
		}
		w = &baseWalk{}
	}
	if sym, ok := w.memo[cs]; ok {
		return sym
	}
	for _, o := range w.open {
		if o == cs {
			return nil
		}
	}
	w.open = append(w.open, cs)
	sym := m.resolveExtends(cs, depth, w)
	w.open = w.open[:len(w.open)-1]
	if w.memo == nil {
		w.memo = map[*Scope]*Symbol{}
	}
	w.memo[cs] = sym
	return sym
}

// findBases works out the base class of every class scope of the model, in
// the order of the files and of the classes in them, so that where a cycle is
// cut does not depend on the order of a map. What it finds is read without a
// lock: it is complete before the model is published and never changed.
func (m *Model) findBases() {
	type placed struct {
		cs                    *Scope
		file, line, character int
	}
	var order []placed
	var file map[string]int
	for _, s := range m.nodes {
		if s.Kind != ScopeClass {
			continue
		}
		if file == nil {
			file = make(map[string]int, len(m.comp.files))
			for i, f := range m.comp.files {
				file[f.Path] = i
			}
		}
		p := s.Node.Pos()
		order = append(order, placed{s, file[s.src], p.Line, p.Character})
	}
	if len(order) == 0 {
		return
	}
	sort.Slice(order, func(i, j int) bool {
		a, b := &order[i], &order[j]
		switch {
		case a.file != b.file:
			return a.file < b.file
		case a.line != b.line:
			return a.line < b.line
		case a.character != b.character:
			return a.character < b.character
		}
		return a.cs.seq < b.cs.seq // two classes one macro use expands to
	})
	classes := make([]*Scope, len(order))
	for i := range order {
		classes[i] = order[i].cs
	}
	w := &baseWalk{memo: make(map[*Scope]*Symbol, len(classes))}
	for _, cs := range classes {
		m.extendsClassIn(cs, 0, w)
	}
	m.bases = w.memo
	// The classes on a cycle of bases ("class A extends B; class B extends
	// A", an error of LRM 8.13), found by following each chain once.
	const (
		onPath = 1
		done   = 2
	)
	state := make(map[*Scope]uint8, len(classes))
	var path []*Scope
	for _, cs := range classes {
		path = path[:0]
		sc := cs
		for sc != nil && state[sc] == 0 {
			state[sc] = onPath
			path = append(path, sc)
			sc = m.superScope(sc)
		}
		if sc != nil && state[sc] == onPath {
			for i := len(path) - 1; i >= 0; i-- {
				if m.cyclic == nil {
					m.cyclic = map[*Scope]bool{}
				}
				m.cyclic[path[i]] = true
				if path[i] == sc {
					break
				}
			}
		}
		for _, p := range path {
			state[p] = done
		}
	}
}

// onBaseCycle reports whether the chain of bases of the class scope cs leads
// back to cs, which LRM 8.13 forbids and extendsRules reports. Such a class
// is given no base Type, so that a walk up Class.Super ends.
func (m *Model) onBaseCycle(cs *Scope) bool {
	if _, ok := m.bases[cs]; ok {
		return m.cyclic[cs]
	}
	// A scope the model does not hold: no cycle through it is longer than
	// the number of scopes, which bounds the walk.
	for sc, n := m.superScope(cs), 0; sc != nil && n <= len(m.nodes); sc, n = m.superScope(sc), n+1 {
		if sc == cs {
			return true
		}
	}
	return false
}

// resolveExtends finds what the "extends" clause of the class cs names, as
// part of the walk w.
func (m *Model) resolveExtends(cs *Scope, depth int, w *baseWalk) *Symbol {
	cl, ok := cs.Node.(*ast.Class)
	if !ok || cl.Extends == "" || cs.Parent == nil {
		return nil
	}
	var path []string
	if len(cl.ExtendsTypes) > 0 {
		t := cl.ExtendsTypes[0]
		if t.PackageQualifier != "" {
			path = append(path, strings.Split(t.PackageQualifier, "::")...)
		}
		path = append(path, t.Name)
	} else {
		path = []string{cl.Extends}
	}
	var res Result
	if len(path) == 1 {
		res = cs.Parent.lookup(path[0], w)
	} else {
		res = cs.Parent.lookupQualified(path, depth+1, w)
	}
	return m.classOfIn(res.Symbol, 0, w)
}

// classOf follows typedefs to the class symbol a symbol stands for, or nil.
func (m *Model) classOf(sym *Symbol, depth int) *Symbol { return m.classOfIn(sym, depth, nil) }

// classOfIn is classOf as part of the walk w (see lookup).
func (m *Model) classOfIn(sym *Symbol, depth int, w *baseWalk) *Symbol {
	if sym == nil || depth > maxDepth {
		return nil
	}
	switch sym.Kind {
	case SymClass:
		return sym
	case SymTypedef:
		td, ok := sym.Decl.(*ast.Typedef)
		if !ok || len(td.UnpackedDims) > 0 {
			return nil // an array of class handles is not a class
		}
		alias, ok := td.Underlying.(*ast.TypeAlias)
		if !ok {
			return nil
		}
		t := alias.Type
		var res Result
		if t.PackageQualifier != "" {
			res = sym.Scope.lookupQualified(append(strings.Split(t.PackageQualifier, "::"), t.Name), depth+1, w)
		} else if namesUserType(&t) {
			res = sym.Scope.lookup(t.Name, w)
		}
		return m.classOfIn(res.Symbol, depth+1, w)
	}
	return nil
}

// LookupQualified resolves a scope-qualified name "a::b::name", given as
// []string{"a", "b", "name"} (LRM 26.3, 8.23). The first qualifier is searched
// as an ordinary name, so a class or typedef in scope hides a package of the
// same name; failing that it is a package, and "$unit" means the compilation
// unit. Each later qualifier, and the final name, is looked up among the members
// of the class before it, inherited ones included.
func (s *Scope) LookupQualified(path []string) Result {
	return s.lookupQualified(path, 0, nil)
}

// lookupQualified is LookupQualified within a typedef chain depth deep, so a
// chain that leads back to itself ("typedef A::B A;") ends, as part of the
// walk w (see lookup).
func (s *Scope) lookupQualified(path []string, depth int, w *baseWalk) Result {
	if len(path) < 2 || s == nil || depth > maxDepth {
		return Result{}
	}
	m := s.model()
	first := path[0]
	var cur *Scope // the class scope or package qualifying the next name
	pkg := ""
	switch {
	case first == "$unit":
		cur = s.unit()
	default:
		res := s.lookup(first, w)
		if cs := m.classOfIn(res.Symbol, depth, w); cs != nil {
			cur = cs.Child
		} else if _, ok := m.comp.Package(first); ok && len(path) >= 2 {
			pkg = first
		} else {
			return Result{}
		}
	}
	rest := path[1:]
	if pkg != "" {
		if len(rest) == 1 {
			if sym, ok := m.packageMember(pkg, rest[0], nil); ok {
				return Result{Symbol: sym, Via: pkg}
			}
			return Result{}
		}
		// "pkg::C::x": the next qualifier must be a class declared in pkg.
		sym, ok := m.packageMember(pkg, rest[0], nil)
		cs := m.classOfIn(sym, depth, w)
		if !ok || cs == nil {
			return Result{}
		}
		cur, rest = cs.Child, rest[1:]
	}
	for i, name := range rest {
		if cur == nil {
			return Result{}
		}
		sym, ok := cur.syms[key(name)]
		if !ok && cur.Kind == ScopeClass {
			sym, ok = m.inheritedMember(cur, name, depth, w)
		}
		if !ok {
			return Result{}
		}
		if i == len(rest)-1 {
			return Result{Symbol: sym}
		}
		cs := m.classOfIn(sym, depth, w)
		if cs == nil {
			return Result{}
		}
		cur = cs.Child
	}
	return Result{}
}

// unit returns the enclosing $unit scope.
func (s *Scope) unit() *Scope {
	for sc, n := s, 0; sc != nil && n < 10000; sc, n = sc.Parent, n+1 {
		if sc.Kind == ScopeUnit {
			return sc
		}
	}
	return nil
}

// LookupPath resolves a hierarchical name "a.b.c" (LRM 23.6, 23.8), given as
// []string{"a", "b", "c"}. The first component is found by the usual upward
// search, or as a top-level module ("top.x"); "$root" starts at the top.
// Following components are looked up in the scope the previous one opens: a
// module instance opens the scope of the module it instantiates, a named
// block or generate block its own. It returns the last symbol it could resolve
// and the components that remain: those after a variable or other symbol with
// no scope of its own, such as the field names of "s.a.b".
func (s *Scope) LookupPath(path []string) (*Symbol, []string) {
	if s == nil || len(path) == 0 {
		return nil, path
	}
	m := s.model()
	var sym *Symbol
	i := 0
	if path[0] == "$root" {
		if len(path) < 2 {
			return nil, path
		}
		i = 1
	}
	if path[0] != "$root" {
		sym = s.Lookup(path[0]).Symbol
	}
	if sym == nil {
		def, ok := m.comp.Lookup(path[i])
		if !ok {
			return nil, path[i:]
		}
		sc, ok := m.defs[def]
		if !ok {
			return nil, path[i:]
		}
		sym = &Symbol{Name: def.Name, Kind: SymModule, Decl: def.Decl, Scope: sc.Parent, Child: sc}
		switch def.Kind {
		case DefInterface:
			sym.Kind = SymInterface
		case DefProgram:
			sym.Kind = SymProgram
		}
	}
	i++
	for ; i < len(path); i++ {
		child := m.scopeOfSymbol(sym)
		if child == nil {
			return sym, path[i:]
		}
		next, ok := child.syms[key(path[i])]
		if !ok {
			return sym, path[i:]
		}
		sym = next
	}
	return sym, nil
}

// scopeOfSymbol is the scope a symbol opens. An instance opens the scope of
// the design element it instantiates.
func (m *Model) scopeOfSymbol(sym *Symbol) *Scope {
	if sym.Child != nil {
		return sym.Child
	}
	if sym.Kind == SymInstance {
		if def, ok := m.comp.Lookup(sym.Target); ok {
			return m.defs[def]
		}
	}
	return nil
}

// NameClass says what an identifier that could be a type or a value turned out
// to be.
type NameClass uint8

const (
	// NameUnknown: the name is not declared.
	NameUnknown NameClass = iota
	// NameType: it names a data type.
	NameType
	// NameValue: it names a variable, net, parameter, function or other value.
	NameValue
)

// ClassifyName resolves the parser's type-or-expression ambiguity (the
// *ast.TypeOrExpr of "$bits(T)", "#(T)" and "T'(x)"): a name is a type if it
// resolves to a typedef, class, type parameter or nettype, and a value
// otherwise. It accepts a plain or package/class-qualified name; any other
// expression is a value.
func (s *Scope) ClassifyName(e ast.Expr) NameClass {
	var res Result
	switch e := e.(type) {
	case *ast.TypeOrExpr:
		return s.ClassifyName(e.X)
	case *ast.TypeExpr:
		return NameType
	case *ast.Ident:
		res = s.Lookup(e.Name)
		if _, builtin := builtinClasses[canonName(e.Name)]; builtin && res.Symbol == nil {
			return NameType // process, mailbox and semaphore (LRM 9.7, 15.3, 15.4)
		}
	case *ast.ScopedName:
		path, ok := scopedPath(e)
		if !ok {
			return NameValue
		}
		res = s.LookupQualified(path)
	case *ast.ParameterizedName:
		if e.Scope == nil {
			res = s.Lookup(e.Name)
			break
		}
		path, ok := scopedPath(&ast.ScopedName{Scope: e.Scope, Name: e.Name})
		if !ok {
			return NameValue
		}
		res = s.LookupQualified(path)
	default:
		return NameValue
	}
	switch {
	case res.Symbol == nil:
		return NameUnknown
	case res.Symbol.Kind.IsType():
		return NameType
	}
	return NameValue
}

// scopedOverrides returns, for each name of the path scopedPath gives, the
// "#( ... )" written after it (nil for none), or nil when no name has any.
func scopedOverrides(e *ast.ScopedName) [][]ast.ParamOverride {
	var out [][]ast.ParamOverride
	any := false
	var walk func(ast.Expr)
	walk = func(x ast.Expr) {
		switch x := x.(type) {
		case *ast.Ident:
			out = append(out, nil)
		case *ast.ParameterizedName:
			if x.Scope != nil {
				walk(x.Scope)
			}
			out = append(out, x.Overrides)
			any = any || len(x.Overrides) > 0
		case *ast.ScopedName:
			walk(x.Scope)
			out = append(out, nil)
		}
	}
	walk(e)
	if !any {
		return nil
	}
	return out
}

// scopedPath flattens "a::b::c" into its names.
func scopedPath(e *ast.ScopedName) ([]string, bool) {
	var path []string
	var walk func(ast.Expr) bool
	walk = func(x ast.Expr) bool {
		switch x := x.(type) {
		case *ast.Ident:
			path = append(path, x.Name)
			return true
		case *ast.ParameterizedName:
			if x.Scope != nil && !walk(x.Scope) {
				return false
			}
			path = append(path, x.Name)
			return true
		case *ast.ScopedName:
			return walk(x.Scope) && func() bool { path = append(path, x.Name); return true }()
		}
		return false
	}
	if !walk(e) {
		return nil, false
	}
	return path, true
}
