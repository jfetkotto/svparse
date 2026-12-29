package sema

import (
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

// maxDepth bounds the chains a walk follows (imports, typedefs, nested types),
// so a cyclic program cannot loop. A lookup through the chain of base classes
// is not bounded by it (see inheritedMember and baseWalk).
const maxDepth = 64

// baseChainLimit is how many classes of a chain of bases the checks that walk
// it follow (see hasOpenBase).
const baseChainLimit = 64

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

// LookupAt is Lookup for a name written at the position at, as a type name
// is looked up: a typedef declared below the reference, in the scope of the
// reference or in an enclosing one, is not yet visible there, and the search
// goes on outward past it. Only what is declared before a reference is locally
// visible to it (LRM 26.3), and a user-defined type is declared before any
// reference to it (LRM 6.18), so with "typedef int a_t;" outside, "typedef a_t
// a_t;" in a class names the outer a_t, as T does in the prototype of LRM
// 8.24's example. A forward typedef written before the reference makes the
// name visible from there. Where nothing before the reference declares the
// name, the typedef below it is the result, as Lookup's is, so that the use
// is reported as one before its declaration and still has a type. Positions
// in different files, or written by a macro, are not ordered, and the typedef
// is then visible. A type parameter and a class are passed over in the same
// way, as declarations of a type. A wildcard import written after the
// reference in a scope it is written in does not supply the name either (LRM
// 26.3). Only the order within a scope the reference is written in counts: a
// reference resolved in another scope, as a bind's actuals are in its target
// (LRM 23.11) or an upward name in an enclosing instance (LRM 23.8), sees all
// that scope declares.
func (s *Scope) LookupAt(name string, at ast.Position) Result {
	return s.refine(name, at, s.lookup(name, nil))
}

// refine is LookupAt for a name Lookup has found res for. The hot paths ask
// mayHide first, so that the position is worked out only for a name it may
// change; refine returns res at the cost of a few comparisons unless it must
// walk again, and allocates nothing until then.
func (s *Scope) refine(name string, at ast.Position, res Result) Result {
	if !mayHide(res) || !hiddenAt(res.Symbol, at) && !s.importsBelow(at) {
		return res
	}
	r, _ := s.passOver(name, at, res)
	return r
}

// mayHide reports whether r, what Lookup found, is a declaration of a type,
// or a name a wildcard import supplies, that a reference above it could not
// see: only then can LookupAt find anything else.
func mayHide(r Result) bool {
	if r.Symbol == nil {
		return len(r.Ambiguous) > 0
	}
	switch r.Symbol.Kind {
	case SymTypedef, SymTypeParam, SymClass:
		return true
	}
	return r.Via != ""
}

// lookupAt is LookupAt, and the first typedef it passed over as declared below
// the reference, nil if none.
func (s *Scope) lookupAt(name string, at ast.Position) (Result, *Symbol) {
	res := s.lookup(name, nil)
	if !mayHide(res) || !hiddenAt(res.Symbol, at) && !s.importsBelow(at) {
		return res, nil
	}
	return s.passOver(name, at, res)
}

// passOver is lookupAt once Lookup has found res, declared below at or
// possibly supplied by a wildcard import written below at: the walk is made
// again, passing over each declaration and import written below.
func (s *Scope) passOver(name string, at ast.Position, res Result) (Result, *Symbol) {
	var skipped *Symbol
	k := key(name)
	before := 0
	for sc, n := s, 0; sc != nil && n < 10000; sc, n = sc.Parent, n+1 {
		if before == 0 {
			before = sc.ordinal
		}
		upTo := 0
		if sc.Kind == ScopeUnit {
			upTo = before
		}
		if sym, ok := sc.syms[k]; ok && skipped == nil && hiddenAt(sym, at) {
			skipped = sym
		}
		if r, ok := sc.lookupInAt(name, upTo, nil, &at); ok {
			return r, skipped
		}
	}
	return res, skipped
}

// valueAt is the symbol LookupAt finds for name, which the node n writes at at,
// except that a value declared below n is passed over too, for what is declared before
// it (LRM 26.3). Where nothing is, or only a task, function or instance, the
// value below is the result, whose use is reported as one before its
// declaration (LRM 6.5).
func (s *Scope) valueAt(name string, at ast.Position, n ast.Node) *Symbol {
	sym, _ := s.valueOver(name, at, n)
	return sym
}

// valueOver is valueAt, and the value declared below n in the scope whose
// wildcard import supplies the result, nil if none.
func (s *Scope) valueOver(name string, at ast.Position, n ast.Node) (sym, below *Symbol) {
	res := s.LookupAt(name, at).Symbol
	if !valueBelow(res, at, n) {
		return res, nil
	}
	k := key(name)
	before := 0
	for sc, i := s, 0; sc != nil && i < 10000; sc, i = sc.Parent, i+1 {
		if before == 0 {
			before = sc.ordinal
		}
		upTo := 0
		if sc.Kind == ScopeUnit {
			upTo = before
		}
		var r Result
		ok := false
		var below *Symbol
		if own := sc.syms[k]; valueBelow(own, at, n) {
			below = own
			r, ok = sc.imported(name, upTo, &at)
		} else {
			r, ok = sc.lookupInAt(name, upTo, nil, &at)
		}
		if ok {
			if r.Symbol == nil || !isValueKind(r.Symbol.Kind) && !r.Symbol.Kind.IsType() {
				break
			}
			return r.Symbol, below
		}
	}
	return res, nil
}

// valueBelow reports whether sym is a value declared below the name n, at at, in
// a scope n is written in, or a member of an enum that n is in, not yet declared
// there.
func valueBelow(sym *Symbol, at ast.Position, n ast.Node) bool {
	if sym == nil || sym.Decl == nil || !isValueKind(sym.Kind) {
		return false
	}
	if beforeMember(sym, n) {
		return true
	}
	if at.Expansion != nil {
		return false
	}
	p := sym.Decl.Pos()
	return p.File == at.File && p.Expansion == nil && before(at, p) && writtenIn(sym.Scope, at)
}

// beforeMember reports whether the name n is in the enum that declares the
// member sym, in its base type or in the value of a member, and comes before sym
// is declared. A member is declared with its value (LRM A.2.2.1) and is visible
// only from there on (LRM 26.3), and a value may be made of "other enum named
// constants" (LRM 6.19), not of itself: in "enum {A = A + 1, B}" an A further
// out is meant. The members after it see it.
//
// The order is that of the list, never that of the positions: names a macro
// makes with a double backtick all have the position of its use (LRM 22.5.1).
func beforeMember(sym *Symbol, n ast.Node) bool {
	e, ok := sym.Owner.(*ast.Enum)
	if !ok || sym.Kind != SymEnumMember {
		return false
	}
	places := sym.Scope.model().placesIn(e)
	at, ok := places[n]
	return ok && at <= places[sym.Decl]
}

// placesIn is where each name in the text of e is: in the value of the member of
// that index, or in the base type, which counts as in the first. The members are
// in it too. It is nil if e has no names in it, as most have none.
func (m *Model) placesIn(e *ast.Enum) map[ast.Node]int {
	if v, ok := m.enumPlaces.Load(e); ok {
		return v.(map[ast.Node]int)
	}
	var places map[ast.Node]int
	if !literalEnum(e) {
		places = make(map[ast.Node]int, 2*len(e.Members))
		note := func(i int, n ast.Node) {
			ast.Inspect(n, func(x ast.Node) bool {
				switch x.(type) {
				case *ast.Ident, *ast.Type, *ast.ParameterizedName:
					places[x] = i
				}
				return true
			})
		}
		note(0, &e.BaseType)
		for i := range e.Members {
			places[&e.Members[i]] = i
			if x := e.Members[i].ValueExpr; x != nil {
				note(i, x)
			}
		}
	}
	v, _ := m.enumPlaces.LoadOrStore(e, places)
	return v.(map[ast.Node]int)
}

// hiddenAt reports whether sym is a typedef that a reference at the position
// at does not yet see: the reference is written above the typedef's name or
// inside its declaration, its unpacked dimensions included ("typedef a_t a_t
// [$bits(a_t)];"), and no forward typedef of the name comes before it (LRM
// 6.18). A member of a struct or union the typedef declares still sees it, so
// "typedef struct { a_t f; } a_t;" holds itself, as slang has it. A type
// parameter or a class is hidden from a reference above its name. Only a
// reference written inside the text of sym's scope is ordered against it (see
// writtenIn).
func hiddenAt(sym *Symbol, at ast.Position) bool {
	if sym == nil || at.Expansion != nil {
		return false
	}
	switch sym.Kind {
	case SymTypeParam, SymClass:
		// Declared from its name on, or from a forward typedef of the name
		// before it (LRM 6.18): a reference above both does not see it.
		p := sym.Decl.Pos()
		return p.File == at.File && p.Expansion == nil && before(at, p) && writtenIn(sym.Scope, at) && !forwardBefore(sym, at)
	case SymTypedef:
	default:
		return false
	}
	td, ok := sym.Decl.(*ast.Typedef)
	if !ok || td.Expansion != nil || at.File != td.File || !writtenIn(sym.Scope, at) {
		return false
	}
	line, char := typedefEnd(td)
	if at.Line > line || at.Line == line && at.Character >= char {
		return false
	}
	if inAggregateBody(td, at) {
		return false
	}
	return !forwardBefore(sym, at)
}

// forwardBefore reports whether a forward typedef of sym's name in its scope
// is written before at, declaring the name from there (LRM 6.18).
func forwardBefore(sym *Symbol, at ast.Position) bool {
	if sym.Scope == nil {
		return false
	}
	f, ok := sym.Scope.forwardAt[key(sym.Name)]
	return ok && f.File == at.File && before(f, at)
}

// writtenIn reports whether at is written inside the text of s, so that the
// order of what s declares counts for it. The unit scope holds all of its file.
// A reference resolved in a scope it is not written in, as a bind's actuals are
// in its target (LRM 23.11), sees everything the scope declares or imports.
func writtenIn(s *Scope, at ast.Position) bool {
	for s != nil && s.held {
		s = s.Parent // its node may span a name only, as a typedef's struct does
	}
	if s == nil || s.Node == nil {
		return true
	}
	p := s.Node.Pos()
	if p.File != at.File || p.Expansion != nil {
		return false
	}
	return !before(at, p) && (at.Line < p.EndLine || at.Line == p.EndLine && at.Character <= p.EndCharacter)
}

// importsBelow reports whether a scope s is in, and at is written in, has a
// wildcard import written after at, which then supplies nothing to it.
func (s *Scope) importsBelow(at ast.Position) bool {
	for sc, n := s, 0; sc != nil && n < 10000; sc, n = sc.Parent, n+1 {
		for _, p := range sc.wildcardPos {
			if writtenBefore(at, p) && writtenIn(sc, at) {
				return true
			}
		}
	}
	return false
}

// typedefEnd is where the declaration td ends: the end of its name, or of the
// last expression in its unpacked dimensions.
func typedefEnd(td *ast.Typedef) (line, char int) {
	line, char = td.Line, td.Character
	later := func(p ast.Position) {
		if p.File != td.File || p.Expansion != nil {
			return
		}
		if p.EndLine > line || p.EndLine == line && p.EndCharacter > char {
			line, char = p.EndLine, p.EndCharacter
		}
	}
	later(td.Position)
	for i := range td.UnpackedDims {
		for _, x := range []ast.Expr{td.UnpackedDims[i].LeftExpr, td.UnpackedDims[i].RightExpr} {
			if x != nil {
				later(x.Pos())
			}
		}
	}
	return line, char
}

// inAggregateBody reports whether at is inside the members of the struct or
// union td declares, which are written before its name.
func inAggregateBody(td *ast.Typedef, at ast.Position) bool {
	var members []ast.Variable
	switch u := td.Underlying.(type) {
	case *ast.Struct:
		members = u.Members
	case *ast.Union:
		members = u.Members
	}
	if len(members) == 0 {
		return false
	}
	start := members[0].Pos()
	if t := members[0].Type.Position; t.File == start.File && t.Expansion == nil && (t.Line != 0 || t.Character != 0) && before(t, start) {
		start = t
	}
	return start.File == at.File && start.Expansion == nil && !before(at, start) && before(at, td.Position)
}

// lookupIn looks name up in s alone. A positive before, for the unit scope,
// is the number of the declaration the reference is in: what the unit
// declares or imports after it is not seen, tasks and functions excepted
// (LRM 3.12.1). Filtering here, not on a copy of the scope, keeps a lookup
// that reaches $unit from allocating. w is as for lookup.
func (s *Scope) lookupIn(name string, before int, w *baseWalk) (Result, bool) {
	return s.lookupInAt(name, before, w, nil)
}

// lookupInAt is lookupIn for a reference at *at, nil for one whose place does
// not matter: a typedef of s declared below it is passed over (see LookupAt).
func (s *Scope) lookupInAt(name string, before int, w *baseWalk, at *ast.Position) (Result, bool) {
	k := key(name)
	if sym, ok := s.syms[k]; ok && (before <= 0 || s.nameAt[k] <= before || sym.Kind == SymFunction || sym.Kind == SymTask) && (at == nil || !hiddenAt(sym, *at)) {
		return Result{Symbol: sym}, true
	}
	if r, ok := s.imported(name, before, at); ok {
		return r, true
	}
	// A class that declares the name itself replaces the inherited member
	// (LRM 8.15, 23.9), so a reference above its declaration, which passed
	// over it here, does not see the inherited one either: the search goes on
	// outward, as slang has it.
	if s.Kind == ScopeClass && (at == nil || s.syms[k] == nil) {
		if sym, ok := s.model().inheritedMember(s, name, w); ok {
			return Result{Symbol: sym}, true
		}
	}
	return Result{}, false
}

// OwnBefore is what name means among the declarations and imports of s alone
// that come before from, an *ast.Instance or *ast.GenerateBlock declared in s:
// what a name written there finds in s if only names already declared count
// (LRM 6.10, 23.7, 26.3). A block's own name comes before what is in the block.
// The order is that of the items, not of their positions, which a macro or an
// include file puts elsewhere. Nothing is found if from has no place in s, as
// the second of two instances of one name and an instance added by a bind.
func (s *Scope) OwnBefore(name string, from ast.Node) (Result, bool) {
	place := 0
	switch n := from.(type) {
	case *ast.Instance:
		if sym := s.syms[key(n.Name)]; sym != nil && sym.Decl == from {
			place = sym.place
		}
	case *ast.GenerateBlock:
		if sc, ok := s.model().ScopeOf(n); ok && sc.Parent == s {
			place = sc.place
		}
	}
	if place == 0 {
		return Result{}, false
	}
	if sym, ok := s.syms[key(name)]; ok {
		_, block := from.(*ast.GenerateBlock)
		if sym.place < place || block && sym.Decl == from {
			return Result{Symbol: sym}, true
		}
	}
	return s.imported(name, place, nil)
}

// imported looks name up in the imports of s alone; before and at are as for
// lookupInAt.
func (s *Scope) imported(name string, before int, at *ast.Position) (Result, bool) {
	k := key(name)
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
		// A wildcard import makes a name potentially visible only from the
		// import on (LRM 26.3).
		if at != nil && i < len(s.wildcardPos) && writtenBefore(*at, s.wildcardPos[i]) && writtenIn(s, *at) {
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
// its base classes, nearest first, as part of the walk w (see lookup). The
// chain of bases has no limit on its length; one that leads back to itself (an
// error, LRM 8.13) is found by a second pointer that follows it at half the
// speed and meets the first on the cycle, and the cycle is then walked once
// more in full, so every class on it has been searched.
func (m *Model) inheritedMember(cs *Scope, name string, w *baseWalk) (*Symbol, bool) {
	k := key(name)
	slow := cs
	for sc, n := m.superScopeIn(cs, w), 0; sc != nil; sc, n = m.superScopeIn(sc, w), n+1 {
		if sym, ok := sc.syms[k]; ok {
			return sym, true
		}
		if n%2 == 1 {
			if slow = m.superScopeIn(slow, w); slow == sc {
				for c := m.superScopeIn(sc, w); c != nil && c != sc; c = m.superScopeIn(c, w) {
					if sym, ok := c.syms[k]; ok {
						return sym, true
					}
				}
				return nil, false
			}
		}
	}
	return nil, false
}

// superScope returns the scope of the base class of the class cs opens, or nil
// if there is none or it cannot be resolved (a type parameter, an unknown name).
func (m *Model) superScope(cs *Scope) *Scope { return m.superScopeIn(cs, nil) }

// superScopeIn is superScope as part of the walk w (see lookup).
func (m *Model) superScopeIn(cs *Scope, w *baseWalk) *Scope {
	if sym := m.extendsClassIn(cs, w); sym != nil && sym.Child != cs {
		return sym.Child
	}
	return nil
}

// extendsClass is the class symbol the "extends" clause of the class cs opens
// names, following typedefs, or nil. Unlike superScope it may be the class
// itself, which a check needs to see to report it (LRM 8.13).
func (m *Model) extendsClass(cs *Scope) *Symbol { return m.extendsClassIn(cs, nil) }

// baseWalk is one resolution of the base classes of class scopes. Finding a
// base class can need the members another class inherits, and so its base,
// and in "typedef A T; class A extends T::B" with a class B nested in A that
// extends a name not B's own, the base of A again: a cycle, in which the
// class whose base is asked for has none (open holds the classes being
// resolved).
//
// A class whose resolution meets such a cycle, or asks for the base of a
// class that did, is tangled; every other one is resolved exactly as it would
// be alone, its answers coming from classes that are not tangled either, so
// in any order. A tangled class asking for the base of a tangled class, or of
// itself, is answered that there is none, which is again the same in any
// order: what makes a class tangled is a cycle among the classes it reaches,
// whichever of them the walk enters first. Each class is resolved once, so the
// work grows with the number of classes, never exponentially.
type baseWalk struct {
	open    []*Scope
	touched []bool // for each class in open: its resolution met a cycle
	opened  map[*Scope]bool
	memo    map[*Scope]*Symbol // the classes not tangled, with their bases
	tangled map[*Scope]*Symbol // the tangled ones, with theirs
	work    int                // how many extends clauses were resolved
}

// extendsClassIn is extendsClass as part of the walk w. The model works out
// the base of every class once it has built their scopes (see findBases), so
// that a lookup reads it and never resolves a base class itself; a scope it
// does not hold, such as one looked up while the model is built, is resolved
// in a walk of its own.
//
// Each class is resolved afresh, with no depth carried in from the walk that
// needed it, so where it stands in a chain cannot change what it resolves to.
func (m *Model) extendsClassIn(cs *Scope, w *baseWalk) *Symbol {
	if w == nil {
		if sym, ok := m.bases[cs]; ok {
			return sym
		}
		w = &baseWalk{}
		w.resolve(m, cs)
		if sym, ok := w.memo[cs]; ok {
			return sym
		}
		return w.tangled[cs]
	}
	if sym, ok := w.memo[cs]; ok {
		return sym
	}
	if _, ok := w.tangled[cs]; !ok && !w.opened[cs] {
		w.resolve(m, cs)
		if sym, ok := w.memo[cs]; ok {
			return sym
		}
	}
	// A tangled class, or one being resolved: a cycle.
	if n := len(w.touched); n > 0 {
		w.touched[n-1] = true
	}
	return nil
}

// resolve resolves the extends clause of the class cs, which is neither
// resolved nor being resolved, and keeps what it names in memo or tangled.
func (w *baseWalk) resolve(m *Model, cs *Scope) {
	w.work++
	if w.opened == nil {
		w.opened = map[*Scope]bool{}
		w.memo = map[*Scope]*Symbol{}
		w.tangled = map[*Scope]*Symbol{}
	}
	w.open = append(w.open, cs)
	w.touched = append(w.touched, false)
	w.opened[cs] = true
	sym := m.resolveExtends(cs, w)
	n := len(w.open) - 1
	touched := w.touched[n]
	w.open, w.touched = w.open[:n], w.touched[:n]
	delete(w.opened, cs)
	if touched {
		w.tangled[cs] = sym
	} else {
		w.memo[cs] = sym
	}
}

// findBases works out the base class of every class scope of the model. Each
// is resolved as it would be alone (see baseWalk), so the table does not
// depend on the order of the files, of the declarations or of a map. What it
// finds is read without a lock: it is complete before the model is published
// and never changed.
func (m *Model) findBases() {
	var classes []*Scope
	for _, s := range m.nodes {
		if s.Kind == ScopeClass {
			classes = append(classes, s)
		}
	}
	if len(classes) == 0 {
		return
	}
	w := &baseWalk{}
	for _, cs := range classes {
		if _, ok := w.memo[cs]; !ok {
			if _, ok := w.tangled[cs]; !ok {
				w.resolve(m, cs)
			}
		}
	}
	m.baseWork = w.work
	m.bases = w.memo
	for cs, sym := range w.tangled {
		m.bases[cs] = sym
	}
	// The classes on a cycle of bases ("class A extends B; class B extends
	// A", an error of LRM 8.13), found by following each chain once. Which
	// classes are on a cycle does not depend on where the chains start.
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
	// The classes whose chain of bases is open (see hasOpenBase), each chain
	// followed once: one that ends in something not a class, reaches a
	// cycle, or has baseChainLimit bases or more.
	type end struct {
		bases int  // how many bases the chain has before its end
		open  bool // the end is open, or the chain reaches a cycle
	}
	known := make(map[*Scope]end, len(classes))
	for _, cs := range classes {
		path = path[:0]
		var last end
		for sc := cs; ; sc = m.superScope(sc) {
			if v, ok := known[sc]; ok {
				last = v
				break
			}
			if m.cyclic[sc] {
				last = end{open: true}
				known[sc] = last
				break
			}
			if o, stop := m.openStep(sc); stop {
				last = end{open: o}
				known[sc] = last
				break
			}
			path = append(path, sc)
		}
		for i := len(path) - 1; i >= 0; i-- {
			last.bases++
			known[path[i]] = last
		}
	}
	for cs, e := range known {
		if e.open || e.bases >= baseChainLimit {
			if m.openBase == nil {
				m.openBase = map[*Scope]bool{}
			}
			m.openBase[cs] = true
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
// part of the walk w. The typedefs it follows start a count of their own
// (see classOf), not one carried from another class.
func (m *Model) resolveExtends(cs *Scope, w *baseWalk) *Symbol {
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
		res = cs.Parent.lookupQualified(path, 1, w, nil)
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
			res = sym.Scope.lookupQualified(append(strings.Split(t.PackageQualifier, "::"), t.Name), depth+1, w, nil)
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
	return s.lookupQualified(path, 0, nil, nil)
}

// LookupQualifiedAt is LookupQualified for a name written at the position at:
// its first qualifier is looked up as LookupAt looks a name up, so a typedef,
// class or type parameter declared below the reference is passed over for one
// of the same name further out (LRM 26.3), and a reference written outside the
// scope it is resolved in sees all of that scope. A package name is not ordered.
func (s *Scope) LookupQualifiedAt(path []string, at ast.Position) Result {
	return s.lookupQualified(path, 0, nil, &at)
}

// lookupQualified is LookupQualified within a typedef chain depth deep, so a
// chain that leads back to itself ("typedef A::B A;") ends, as part of the
// walk w (see lookup); at is the reference's position for LookupQualifiedAt,
// nil for none.
func (s *Scope) lookupQualified(path []string, depth int, w *baseWalk, at *ast.Position) Result {
	if len(path) < 2 || s == nil || depth > maxDepth {
		return Result{}
	}
	m := s.model()
	first := path[0]
	var cur *Scope // the class scope or package qualifying the next name
	pkg := ""
	switch {
	case first == unitScope:
		cur = s.unit()
	default:
		res := s.lookup(first, w)
		if at != nil && mayHide(res) {
			res = s.refine(first, *at, res)
		}
		if cs := m.classOfIn(res.Symbol, depth, w); cs != nil {
			cur = cs.Child
		} else if m.packageScope(first) {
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
			sym, ok = m.inheritedMember(cur, name, w)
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

// packageScope reports whether name before a "::" is a package_scope (LRM
// A.9.3), which is no class and only says where the next name is declared:
// "$unit" (LRM 3.12.1) or a package. A class of the name comes first.
func (m *Model) packageScope(name string) bool {
	_, ok := m.comp.Package(name)
	return ok || name == unitScope
}

// unitScope is the name of the compilation unit in front of "::".
const unitScope = "$unit"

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

// HasLabel reports whether a statement in s has the label name (LRM 9.3.5), which is
// then the name of a scope.
func (s *Scope) HasLabel(name string) bool { return s != nil && s.labels[key(name)] }

// InLabel is HasLabel for s and all scopes around it.
func (s *Scope) InLabel(name string) bool {
	for ; s != nil; s = s.Parent {
		if s.HasLabel(name) {
			return true
		}
	}
	return false
}

// StartsLocally looks for the first name of a hierarchical name used in s in the
// blocks, subroutines and classes that s is and is in, up to the design element or
// generate block: these are the first scopes that LRM 23.8 step a has searched, and
// no instance is among them. found says that one declares the name, and lacks that
// none of those that do has what the path goes on to. A function used inside itself
// may have it in its return value (LRM 13.4.1), which its type decides.
func (s *Scope) StartsLocally(path []string) (found, lacks bool) {
	for ; s != nil; s = s.Parent {
		switch s.Kind {
		case ScopeUnit, ScopePackage, ScopeModule, ScopeInterface, ScopeProgram, ScopeGenerate:
			return lacks, lacks
		}
		if s.HasLabel(path[0]) {
			return true, false
		}
		if sym, ok := s.Own(path[0]); ok {
			if !sym.Lacks(path[1:]) {
				return true, false
			}
			lacks = true
		} else if s.Names(path[0]) {
			return true, false // imported
		}
		if s.Kind == ScopeSubroutine {
			if sym := s.Lookup(path[0]).Symbol; sym != nil && sym.Kind == SymFunction && sym.Child == s {
				return true, false
			}
		}
	}
	return lacks, lacks
}

// Lacks reports whether sym is a block or subroutine that does not declare what path,
// the rest of a hierarchical name that begins with sym, names in it (LRM 23.6).
func (sym *Symbol) Lacks(path []string) bool {
	for _, name := range path {
		if sym.Child == nil || sym.Child.Kind != ScopeBlock && sym.Child.Kind != ScopeSubroutine {
			return false
		}
		if sym.Child.HasLabel(name) {
			return false
		}
		next, ok := sym.Child.Own(name)
		if !ok {
			return !sym.Child.Names(name) && len(sym.Child.wildcards) == 0
		}
		sym = next
	}
	return false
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
		// A typedef below the name is not yet visible to it (see LookupAt):
		// with "int a_t;" outside, "$bits(a_t)" above "typedef byte a_t;"
		// reads the variable.
		if res = s.Lookup(e.Name); mayHide(res) {
			res = s.refine(e.Name, e.Pos(), res)
		}
		if valueBelow(res.Symbol, e.Pos(), e) {
			res = Result{Symbol: s.valueAt(e.Name, e.Pos(), e)}
		}
		if _, builtin := builtinClasses[canonName(e.Name)]; builtin && res.Symbol == nil {
			return NameType // process, mailbox and semaphore (LRM 9.7, 15.3, 15.4)
		}
	case *ast.ScopedName:
		path, ok := scopedPath(e)
		if !ok {
			return NameValue
		}
		res = s.LookupQualifiedAt(path, e.Pos())
	case *ast.ParameterizedName:
		if e.Scope == nil {
			if res = s.Lookup(e.Name); mayHide(res) {
				res = s.refine(e.Name, e.Pos(), res)
			}
			break
		}
		path, ok := scopedPath(&ast.ScopedName{Scope: e.Scope, Name: e.Name})
		if !ok {
			return NameValue
		}
		res = s.LookupQualifiedAt(path, e.Pos())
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
			ovs := x.Overrides // itself: its first value tells references apart
			if ovs == nil {
				ovs = []ast.ParamOverride{} // "C#()" is not what "C" is (LRM 8.25.1)
			}
			out = append(out, ovs)
			any = true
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
