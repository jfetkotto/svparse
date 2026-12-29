package sema

import (
	"fmt"
	"slices"
	"sort"
	"sync"
	"sync/atomic"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
	"github.com/jfetkotto/svparse/v2/internal/ident"
)

// SymKind says what a Symbol names.
type SymKind uint8

const (
	SymModule SymKind = iota
	SymInterface
	SymProgram
	SymUDP
	SymClass
	SymTypedef
	SymTypeParam
	SymVariable
	SymNet
	SymGenvar
	SymParameter
	SymPort
	SymArg
	SymFunction
	SymTask
	SymInstance
	SymEnumMember
	SymGenerateBlock
	SymBlock
	SymLoopVar
	SymModport
	SymCovergroup
	SymCoverpoint
	SymProperty
	SymSequence
	SymLet
	SymNettype
	SymClocking
	SymClockingSignal
	SymConstraint
)

var symKindNames = [...]string{"module", "interface", "program", "primitive", "class", "typedef", "type parameter",
	"variable", "net", "genvar", "parameter", "port", "argument", "function", "task", "instance", "enum member",
	"generate block", "block", "loop variable", "modport", "covergroup", "coverpoint", "property", "sequence",
	"let", "nettype", "clocking block", "clocking signal", "constraint"}

func (k SymKind) String() string {
	if int(k) >= len(symKindNames) {
		return "?"
	}
	return symKindNames[k]
}

// IsType reports whether a symbol of this kind names a data type.
func (k SymKind) IsType() bool {
	switch k {
	case SymClass, SymTypedef, SymTypeParam, SymNettype:
		return true
	}
	return false
}

// Symbol is a named declaration in a scope.
type Symbol struct {
	Name string
	Kind SymKind
	// Decl is the declaring node: an ast.Decl, an *ast.Instance, or an
	// *ast.Arg. For a symbol that merges a port with its variable declaration
	// it is the port.
	Decl ast.Node
	// Scope is the scope the symbol is declared in.
	Scope *Scope
	// Child is the scope the symbol opens (a module, class, function, named
	// block, ...), or nil.
	Child *Scope
	// Owner is the *ast.Enum that declares an enum member.
	Owner ast.Node
	// Target is the module, interface or program type an instance symbol
	// instantiates.
	Target string
	// Redeclared is the variable or net that re-declares a port by the same
	// name ("output q; reg q;"), or nil.
	Redeclared ast.Node
	// Port is a port's declaration as it applies: a port written with no
	// direction, port kind or data type after another in an ANSI list has
	// that port's direction and data type (LRM 23.2.2.3), and keeps its own
	// name, position and unpacked dimensions. It is Decl for any other port,
	// and nil for a symbol that is not a port.
	Port *ast.Port
	// place is the symbol's number in its scope's sequence (see Scope.seq).
	place int
}

// Pos is the position of the declaration's name.
func (s *Symbol) Pos() ast.Position { return s.Decl.Pos() }

// ScopeKind says what opens a Scope.
type ScopeKind uint8

const (
	ScopeUnit ScopeKind = iota
	ScopePackage
	ScopeModule
	ScopeInterface
	ScopeProgram
	ScopeClass
	ScopeSubroutine
	ScopeBlock
	ScopeGenerate
	ScopeCovergroup
	ScopeProperty
	ScopeClocking
	// ScopeAggregate is the inside of a struct or union that an enum is written
	// in, whose members are names there (see enumHolders).
	ScopeAggregate
)

// Scope is a region of source in which names are declared (LRM 3.13). Scopes
// nest; looking a name up walks outward through Parent.
type Scope struct {
	Kind ScopeKind
	// held is set on a scope that is one only for the enums written in it (see
	// holderKind). A reference is never resolved in one it is not written in.
	held   bool
	Name   string // "" for an unnamed scope
	Parent *Scope
	Node   ast.Node // the declaration or statement that opens it; nil for $unit
	Def    *Definition

	// ref finds the Model the scope is looked up through: the newest of the
	// models that share this scope (see modelRef).
	ref *modelRef
	// src is the path of the file whose tree the scope is in, so that what a
	// rebuild keeps can be told from what it replaces.
	src       string
	syms      map[nameKey]*Symbol
	order     []*Symbol
	wildcards []string // packages imported with "import pkg::*"
	// labels are the statement labels in it (LRM 9.3.5), which name scopes that the
	// model does not have, so what is in them is not known.
	labels   map[nameKey]bool
	explicit map[nameKey]string // name -> package, from "import pkg::name"
	exports  []exportItem
	anon     int // unnamed generate blocks seen so far, for genblkN names
	// nestedDef is the Definition of a module, interface or program declared
	// inside another design element, which this scope opens.
	nestedDef *Definition
	// formals is a subroutine's argument list with LRM 13.3 inheritance
	// applied (see inheritedArgs).
	formals []ast.Arg
	// A name in the compilation-unit scope is seen only after it is declared
	// (LRM 3.12.1). ordinal numbers a scope written directly in a unit by its
	// place there, 0 for any other; the rest, in the unit's own scope, say
	// where each name, wildcard import and explicit import comes. In any other
	// scope nameAt is nil, and wildcardAt and explicitAt hold the numbers of
	// the imports in the scope's sequence.
	ordinal    int
	nameAt     map[nameKey]int
	wildcardAt []int
	explicitAt map[nameKey]int
	// forwardAt is where the first forward typedef of each name the scope
	// declares one for is written: the name is visible to a type reference
	// from there (LRM 6.18, see LookupAt). nil in a scope that has none.
	forwardAt map[nameKey]ast.Position
	// wildcardPos is where each of wildcards is written, for a lookup that
	// passes over a typedef below the reference (see LookupAt): an import
	// after the reference supplies nothing to it (LRM 26.3).
	wildcardPos []ast.Position
	// seq is the last number given out in the scope's sequence: its symbols,
	// its imports and its generate blocks, numbered from 1 in the order they
	// are declared, whatever file or macro each comes from (see OwnBefore).
	// place is a generate block's own number in Parent, given before that of
	// its symbol.
	seq, place int
}

type exportItem struct{ pkg, name string }

// model is the Model the scope is looked up through.
func (s *Scope) model() *Model { return s.ref.p.Load() }

// modelRef is shared by the scopes of a line of models, each built from the one
// before (see NewCompilationFrom): a scope kept from an earlier model is looked
// up through the newest, so that it sees the packages and the compilation the
// newest has. Nothing a scope is looked up through differs between the models
// of a line, because a model reuses scopes only when no file that declares
// anything another file can see besides its design elements has changed.
type modelRef struct{ p atomic.Pointer[Model] }

// Symbols returns the scope's own symbols in declaration order.
func (s *Scope) Symbols() []*Symbol { return append([]*Symbol(nil), s.order...) }

// Own returns the symbol declared directly in the scope under name, ignoring
// imports and enclosing scopes.
func (s *Scope) Own(name string) (*Symbol, bool) {
	if s == nil {
		return nil, false
	}
	sym, ok := s.syms[key(name)]
	return sym, ok
}

// Names reports whether name is taken in the scope: declared there, or imported by
// its own name, "import p::c;", which makes it a name of the scope as a
// declaration does (LRM 26.3). A wildcard import takes none until it is used.
func (s *Scope) Names(name string) bool {
	if s == nil {
		return false
	}
	if _, ok := s.syms[key(name)]; ok {
		return true
	}
	pkg, ok := s.explicit[key(name)]
	if ok {
		_, ok = s.model().packageMember(pkg, name, nil)
	}
	return ok
}

// Path is the hierarchical name of the scope, such as "top.g[0].u" without
// indices: names joined by dots, skipping $unit and unnamed scopes.
func (s *Scope) Path() string {
	if s == nil {
		return ""
	}
	p := s.Parent.Path()
	if s.Name == "" || s.Kind == ScopeUnit {
		return p
	}
	if p == "" {
		return s.Name
	}
	return p + "." + s.Name
}

// Model is the scope tree of a Compilation, built from its syntax trees.
type Model struct {
	comp *Compilation
	// ref is shared with the models this one was built from, if it reuses
	// their scopes; cur is the file being declared while it is built.
	ref *modelRef
	cur string
	// reused is how many files' scopes were kept from the model before.
	reused int
	// ordinal is the place in its unit of the declaration being opened.
	ordinal int
	// inline is whether the file being declared has enums that are not the type
	// of a typedef or a variable, and holders the nodes that are scopes for them
	// (see enumscope.go); both are of use only while the model is built.
	inline  bool
	holders map[ast.Node]bool
	// enumsIn is where the names in an enum of such a file are looked up, so that
	// its values are the same whoever asks for them first.
	enumsIn map[*ast.Enum]*Scope
	// ownEnums is the enums in each design element, generate block and class
	// with parameters, but for those of literals only (see OpenEnums).
	ownEnums map[*Scope][]EnumDecl
	// noted is the enums ownEnums is made of, while the model is built.
	noted []notedEnum
	// pkgParams holds the values of parameters declared in a package or
	// $unit, which no instance can override; see paramValue.
	pkgParams sync.Map // *Symbol to Const
	// defaultParams holds the default values of parameters declared in a
	// module, interface or program, as an environment that sets nothing
	// evaluates them; see paramValue and Env.plain.
	defaultParams sync.Map // *Symbol to Const
	// texts bounds the long strings in the two.
	texts ParamTexts
	// literals holds the bound form of each integer literal with a size or a
	// base, which depends on its text alone and is bound again for every
	// instance and query that reads it; see bindLiteral.
	literals sync.Map // *ast.Literal to *BLiteral
	// enumOwners holds, per scope, the typedef that declares each enum
	// written in it; see typedefOwning.
	enumOwners sync.Map // *Scope to map[*ast.Enum]*Symbol
	// modportPorts holds the symbol that stands for each ".name(expr)" of a
	// modport (see Model.modportPort).
	modportPorts sync.Map // *ast.ModportItem to *Symbol
	// iterMu guards iterScopes and iterIndex, madeMu the synthetic expressions
	// and upMu upward (see sharing).
	iterMu, madeMu, upMu sync.Mutex
	units                map[*Unit]*Scope
	defs                 map[*Definition]*Scope
	nodes                map[ast.Node]*Scope
	diagsBy              map[string][]diag.Diagnostic // by the file they come from
	pending              []pendingMethod
	tc                   *typeCache
	// bases holds the class each class scope's "extends" clause names, or
	// nil; see findBases.
	bases map[*Scope]*Symbol
	// cyclic holds the class scopes on a cycle of bases; see onBaseCycle.
	cyclic map[*Scope]bool
	// baseWork is how many extends clauses findBases resolved: one for each
	// class, which a test holds it to.
	baseWork int
	// openBase holds the class scopes whose chain of bases is open; see
	// hasOpenBase.
	openBase map[*Scope]bool
	// construct numbers the generate construct a generate block symbol belongs to.
	construct map[*Symbol]int
	// upward holds the hierarchical names whose first component is not
	// visible where they are written; see UpwardRefs.
	upward map[ast.Expr]UpwardRef

	// conditional holds the scopes of generate blocks that are a branch of a
	// generate if or case: whether they exist depends on the parameters.
	conditional map[*Scope]bool
	// nestedScopes holds those of the modules, interfaces and programs declared
	// inside another (LRM 23.4).
	nestedScopes map[*Scope]bool

	// synthetic and the maps after it cache what the constant function
	// interpreter makes, so loops make it once.
	synthetic    map[ast.Node]ast.Expr // the 1 of ++ and --, by statement
	syntheticOps map[ast.Node]ast.Expr // "lhs op rhs" of a compound assignment, by statement
	defaultPats  map[ast.Expr]ast.Expr // "'{default: v}" for a default that descends, by v
	iterScopes   map[*ast.Call]*Scope  // the scope of an array method's with clause, by call
	iterIndex    map[*Symbol]*Symbol   // the "item.index" of an iterator symbol
	patternVars  map[*ast.PatternBind]patternVar

	// givenUp and probed are what questions about members of
	// specializations ran into (see specchain.go).
	givenUpMu sync.RWMutex
	givenUp   map[specKey][]givenUp
	// specSteps counts the members of specializations worked out so far, for
	// tests of what is worked out again.
	specSteps atomic.Int64
	probed    sync.Map // *Symbol to probeResult
	// depends holds what of the scopes around them classes, their members and
	// the values given to classes depend on (see dependsOn).
	// openEnums holds what openEnum found, and enumPlaces what placesIn did, by
	// *ast.Enum.
	openEnums, enumPlaces sync.Map
	depends               sync.Map // dependKey, *ast.ParamOverride or *ast.Parameter to *dependence
	bodies                sync.Map // *Scope to what OutOfBlockBodies found in it, by class
}

// pendingMethod is an out-of-block method definition "function C::m", whose
// scope nests in class C's scope once every class has been declared.
type pendingMethod struct {
	scope *Scope
	class string
}

// Model returns the scope tree of the compilation, building it on first use
// and again after files change.
func (c *Compilation) Model() *Model {
	if c.model == nil {
		c.model = buildModel(c)
	}
	return c.model
}

// ReusedFiles is how many files' scopes the model kept from the compilation
// it continues (see NewCompilationFrom); 0 for one built from nothing.
func (m *Model) ReusedFiles() int { return m.reused }

// UnitScope returns the $unit scope for the file with the given path.
func (m *Model) UnitScope(path string) (*Scope, bool) {
	u, ok := m.comp.Unit(path)
	if !ok {
		return nil, false
	}
	s, ok := m.units[u]
	return s, ok
}

// DefinitionScope returns the scope a module, interface, program or package
// opens.
func (m *Model) DefinitionScope(d *Definition) (*Scope, bool) {
	if d.nested != nil {
		return d.nested, true
	}
	s, ok := m.defs[d]
	return s, ok
}

// NestedDefinition finds the module, interface or program name that scope from
// can see declared inside an enclosing design element. A nested definition is
// visible only within the element that declares it (LRM 23.4), and hides a
// top-level one of the same name there. An instance called as its module, "c c();",
// is passed over: it is not what its own module name means.
func (m *Model) NestedDefinition(from *Scope, name string) (*Definition, bool) {
	sym := from.Lookup(name).Symbol
	for sym != nil && sym.Kind == SymInstance && ident.Same(sym.Target, name) && sym.Scope != nil {
		sym = sym.Scope.Parent.Lookup(name).Symbol
	}
	if sym == nil || sym.Child == nil || sym.Child.nestedDef == nil {
		return nil, false
	}
	return sym.Child.nestedDef, true
}

// BindTarget is the module or interface that the target of n, written in scope s,
// names, if it names one rather than an instance (LRM 23.11). It is looked for as
// the name of any other: a nested one is seen only within the element that declares
// it (LRM 3.13, 23.4).
func (m *Model) BindTarget(s *Scope, n *ast.Bind) (*Definition, bool) {
	if def, ok := m.NestedDefinition(s, n.Target); ok {
		return def, true
	}
	return m.comp.Lookup(n.Target)
}

// ScopeOf returns the scope opened by a declaration or statement node: a
// container, package, class, function, task, named block, generate block,
// covergroup, property, sequence or clocking block.
func (m *Model) ScopeOf(n ast.Node) (*Scope, bool) {
	s, ok := m.nodes[n]
	return s, ok
}

// HeaderScope returns the scope the initial value, the condition and the step
// of the loop n are read in: s, which n is written in, with the genvar n
// declares, if any. What the block of n declares is not seen there (LRM 27.4).
func (m *Model) HeaderScope(s *Scope, n *ast.GenerateFor) *Scope {
	if hs, ok := m.nodes[n]; ok {
		return hs
	}
	return s
}

// Diagnostics returns the duplicate-declaration problems found inside design
// elements, packages, classes and subroutines. Those among top-level names are
// reported by the Compilation.
func (m *Model) Diagnostics() []diag.Diagnostic {
	var set diag.Set
	for _, ds := range m.diagsBy {
		set.AddAll(ds)
	}
	return set.Sorted()
}

// reusableModel is the model before this one and the paths of the files that
// are not what that model was built from, if what it built can be kept: no
// file that changed, appeared or went away declares anything another file can
// see besides its design elements (see localOnly). A file is what it was if it is the same tree.
func (c *Compilation) reusableModel() (*Model, map[string]bool) {
	prev := c.prev
	if prev == nil || prev.model == nil || c.opts.SingleUnit || prev.opts.SingleUnit {
		return nil, nil
	}
	old := make(map[string]*ast.File, len(prev.files))
	for _, f := range prev.files {
		old[f.Path] = f
	}
	changed := map[string]bool{}
	for _, f := range c.files {
		o := old[f.Path]
		delete(old, f.Path)
		if o == f {
			continue
		}
		changed[f.Path] = true
		if !localOnly(f) || o != nil && !localOnly(o) {
			return nil, nil
		}
	}
	for path, o := range old {
		changed[path] = true // gone
		if !localOnly(o) {
			return nil, nil
		}
	}
	return prev.model, changed
}

func buildModel(c *Compilation) *Model {
	idx := c.index()
	pm, changed := c.reusableModel()
	if pm != nil {
		// A definition of a file that did not change, that had no scope before
		// (it was shadowed by one that is gone) would be numbered afresh among
		// the declarations of its unit, which were numbered before.
		for _, def := range idx.defs {
			if idx.design[key(def.Name)] != def && idx.packages[key(def.Name)] != def && idx.configs[key(def.Name)] != def || def.Kind == DefConfig || def.Kind == DefUDP {
				continue
			}
			if _, ok := pm.defs[def]; !ok && !changed[def.File] {
				pm, changed = nil, nil
				break
			}
		}
	}
	c.prev = nil // what is kept is kept; the rest can be freed
	m := &Model{tc: newSharedCache(),
		comp:  c,
		units: map[*Unit]*Scope{},
		defs:  map[*Definition]*Scope{},
		nodes: map[ast.Node]*Scope{},
	}
	if pm != nil {
		m.ref = pm.ref
	} else {
		m.ref = &modelRef{}
		m.ref.p.Store(m) // scopes are looked up while the model is built
	}
	if pm != nil {
		// Keep what the files that did not change declared.
		keep := func(s *Scope) bool { return s == nil || !changed[s.src] }
		for n, s := range pm.nodes {
			if keep(s) {
				m.nodes[n] = s
			}
		}
		for sym, k := range pm.construct {
			if keep(sym.Scope) {
				if m.construct == nil {
					m.construct = map[*Symbol]int{}
				}
				m.construct[sym] = k
			}
		}
		for s := range pm.conditional {
			if keep(s) {
				if m.conditional == nil {
					m.conditional = map[*Scope]bool{}
				}
				m.conditional[s] = true
			}
		}
		for s := range pm.nestedScopes {
			if keep(s) {
				m.noteNested(s)
			}
		}
		for s, enums := range pm.ownEnums {
			if keep(s) {
				if m.ownEnums == nil {
					m.ownEnums = map[*Scope][]EnumDecl{}
				}
				m.ownEnums[s] = enums
			}
		}
		for e, s := range pm.enumsIn {
			if keep(s) {
				m.noteEnum(e, s)
			}
		}
		for p, v := range pm.patternVars {
			if keep(v.outer) {
				if m.patternVars == nil {
					m.patternVars = map[*ast.PatternBind]patternVar{}
				}
				m.patternVars[p] = v
			}
		}
		// A hierarchical name whose first component is not visible where it is
		// written is so from the scope alone, so one noted in a file that did not
		// change is still one. It is noted again when something binds it, but
		// elaboration may not, having kept what it found (see elab.passcache).
		pm.upMu.Lock()
		for e, r := range pm.upward {
			if keep(r.Scope) {
				if m.upward == nil {
					m.upward = map[ast.Expr]UpwardRef{}
				}
				m.upward[e] = r
			}
		}
		pm.upMu.Unlock()
		for path, ds := range pm.diagsBy {
			if !changed[path] {
				if m.diagsBy == nil {
					m.diagsBy = map[string][]diag.Diagnostic{}
				}
				m.diagsBy[path] = ds
			}
		}
	}
	// $unit scopes hold the unit-level declarations, which Compilation already
	// de-duplicated; each file's classes and subroutines open their own scopes.
	unitScopes := map[string]*Scope{}
	for _, u := range idx.units {
		var us *Scope
		if pm != nil && !changed[u.Files[0]] {
			if old, ok := pm.comp.index().unitOf[u.Files[0]]; ok {
				us = pm.units[old]
			}
		}
		if us == nil {
			us = &Scope{Kind: ScopeUnit, Name: "", ref: m.ref, src: u.Files[0], syms: map[nameKey]*Symbol{}}
		} else {
			m.reused++
		}
		m.units[u] = us
		for _, p := range u.Files {
			unitScopes[p] = us
		}
	}
	ordinals := map[ast.Decl]int{}
	n := 0
	for _, f := range c.files {
		us := unitScopes[f.Path]
		fresh := pm == nil || changed[f.Path]
		if fresh && idx.inlineEnums[f.Path] {
			m.holdersIn(f)
		}
		for _, d := range f.Decls {
			n++
			if definitionOf(d, f.Path) != nil {
				ordinals[d] = n
				continue
			}
			if fresh {
				m.cur, m.ordinal, m.inline = f.Path, n, idx.inlineEnums[f.Path]
				m.declareInUnit(us, d)
			}
		}
	}
	for _, def := range idx.defs {
		if idx.design[key(def.Name)] != def && idx.packages[key(def.Name)] != def && idx.configs[key(def.Name)] != def {
			continue // a shadowed duplicate has no scope of its own
		}
		if def.Kind == DefConfig || def.Kind == DefUDP {
			continue
		}
		if pm != nil && !changed[def.File] {
			if s, ok := pm.defs[def]; ok {
				m.defs[def] = s
				continue
			}
		}
		m.cur, m.ordinal, m.inline = def.File, ordinals[def.Decl], idx.inlineEnums[def.File]
		m.defs[def] = m.openDefinition(def, unitScopes[def.File])
	}
	m.holders = nil
	m.resolvePending()
	m.ownNotedEnums()
	m.findBases()
	m.ref.p.Store(m)
	return m
}

// declareInUnit declares d in the unit scope us, noting where in the unit the
// names it adds come.
func (m *Model) declareInUnit(us *Scope, d ast.Decl) {
	symbols, wildcards := len(us.order), len(us.wildcards)
	m.declareIn(us, d)
	if us.nameAt == nil {
		us.nameAt, us.explicitAt = map[nameKey]int{}, map[nameKey]int{}
	}
	// A forward typedef declares nothing yet, but its name may be used from
	// here (LRM 6.18).
	if t, ok := d.(*ast.Typedef); ok && (t.ForwardKind != "" || t.Underlying == nil) {
		if k := key(t.Name); us.nameAt[k] == 0 {
			us.nameAt[k] = m.ordinal
		}
	}
	for _, sym := range us.order[symbols:] {
		if k := key(sym.Name); us.nameAt[k] == 0 {
			us.nameAt[k] = m.ordinal
		}
	}
	for range us.wildcards[wildcards:] {
		us.wildcardAt = append(us.wildcardAt, m.ordinal)
	}
	if imp, ok := d.(*ast.Import); ok && us.explicit[key(imp.Member)] != "" && us.explicitAt[key(imp.Member)] == 0 {
		us.explicitAt[key(imp.Member)] = m.ordinal
	}
}

// shadowedDefinition reports whether n is a module, interface, program or
// package declared again under a name already taken: the clash is reported,
// and its body, having no scope, is not checked against another's.
func shadowedDefinition(m *Model, n ast.Node) bool {
	switch n.(type) {
	case *ast.Container, *ast.Package:
		_, ok := m.ScopeOf(n)
		return !ok
	}
	return false
}

func (m *Model) openDefinition(def *Definition, unit *Scope) *Scope {
	switch n := def.Decl.(type) {
	case *ast.Container:
		kind := ScopeModule
		switch n.ContainerKind {
		case ast.KindInterface:
			kind = ScopeInterface
		case ast.KindProgram:
			kind = ScopeProgram
		}
		s := m.newScope(kind, n.Name, unit, n)
		s.Def = def
		m.fillContainer(s, n)
		return s
	case *ast.Package:
		s := m.newScope(ScopePackage, n.Name, unit, n)
		s.Def = def
		m.declareAll(s, n.Body)
		return s
	}
	return nil
}

func (m *Model) noteNested(s *Scope) {
	if m.nestedScopes == nil {
		m.nestedScopes = map[*Scope]bool{}
	}
	m.nestedScopes[s] = true
}

func (m *Model) newScope(kind ScopeKind, name string, parent *Scope, node ast.Node) *Scope {
	s := &Scope{Kind: kind, Name: name, Parent: parent, Node: node, ref: m.ref, src: m.cur, syms: map[nameKey]*Symbol{}}
	if parent != nil && parent.Kind == ScopeUnit {
		s.ordinal = m.ordinal
	}
	if node != nil {
		m.nodes[node] = s
	}
	return s
}

// next gives out the next number of the scope's sequence.
func (s *Scope) next() int {
	s.seq++
	return s.seq
}

func (m *Model) fillContainer(s *Scope, n *ast.Container) {
	params, ports := n.Params, n.Ports
	if n.WildcardPorts {
		// "module m(.*);" has the extern declaration's (LRM 23.5).
		if ext := m.externOf(s, n); ext != nil {
			params, ports = ext.Params, ext.Ports
			// Its package imports come with them: the parameters and the port
			// types are written against them.
			m.declareAll(s, ext.Imports)
			// They may be in a file other than the one m.inline is of.
			inline := m.inline
			defer func() { m.inline = inline }()
			m.inline = true
			m.holdersIn(ext)
		}
	}
	for i := range params {
		m.declare(s, paramKind(&params[i]), params[i].Name, &params[i], nil)
		m.declareEnums(s, &params[i])
	}
	// A body that declares a port itself, as the non-ANSI style does, takes
	// the place of the extern declaration's entry for it (LRM 23.5).
	inBody := map[string]bool{}
	if n.WildcardPorts {
		for _, d := range n.Body {
			if pd, ok := d.(*ast.PortDecl); ok {
				inBody[canonName(pd.Name)] = true
			}
		}
	}
	var prev *ast.Port
	var fromBody []*ast.Port
	for i := range ports {
		p := m.inheritedPort(&ports[i], prev)
		prev = p
		if inBody[canonName(ports[i].Name)] {
			continue
		}
		if !ports[i].Explicit && !ports[i].Repeated { // ".a(x)" names the port outside only
			if sym := m.declare(s, SymPort, ports[i].Name, &ports[i], nil); sym != nil {
				sym.Port = p
			}
		}
		if m.inline && ports[i].FromBody {
			fromBody = append(fromBody, &ports[i])
		} else {
			m.declareEnums(s, &ports[i])
		}
	}
	if len(fromBody) == 0 {
		m.declareAll(s, n.Body)
		return
	}
	// The declaration of a non-ANSI port is among the items of the body (LRM
	// 23.2.2.1), though the tree has it with the header's: its enums are declared
	// where it is written, so that the later of two declarations of a name is
	// the one reported.
	slices.SortStableFunc(fromBody, func(a, b *ast.Port) int {
		switch {
		case before(a.Type.Position, b.Type.Position):
			return -1
		case before(b.Type.Position, a.Type.Position):
			return 1
		}
		return 0
	})
	for _, d := range n.Body {
		for len(fromBody) > 0 && !before(d.Pos(), fromBody[0].Type.Position) {
			m.declareEnums(s, fromBody[0])
			fromBody = fromBody[1:]
		}
		m.declareIn(s, d)
	}
	for _, p := range fromBody {
		m.declareEnums(s, p)
	}
}

// inheritedPort is p with what it inherits from prev, the port before it as it
// applies (LRM 23.2.2.3). A port with no direction, port kind or data type of
// its own takes all three of prev's, "var" included. One that writes a kind or
// a data type but no direction ("output R d, logic ov") takes only prev's
// direction: its kind and type are its own or their defaults. A non-ANSI
// header port is never bare here: the parser has given it its body
// declaration's direction and type. An interface port has no direction
// (LRM 25.5) and takes none.
func (m *Model) inheritedPort(p, prev *ast.Port) *ast.Port {
	if prev == nil || p.Direction != ast.DirUnspecified || prev.Direction == ast.DirUnspecified && barePort(prev) ||
		!barePort(p) && m.interfacePort(p) {
		return p
	}
	q := *p
	q.Direction = prev.Direction
	if barePort(p) {
		q.Var, q.NetType, q.Type = prev.Var, prev.NetType, prev.Type
	} else if q.Direction == ast.DirUnspecified {
		return p // prev is the first port and has no direction either
	}
	return &q
}

// interfacePort reports whether p is written as an interface port, "bus_if
// b", "bus_if.mp b" or "interface b" (LRM 25.5): its type is a bare name that
// names an interface. A typedef of the same name is not looked for: the
// body's declarations are not in scope yet.
func (m *Model) interfacePort(p *ast.Port) bool {
	t := p.Type
	if t.Name == "interface" {
		return true
	}
	if p.Var || p.NetType != "" || t.PackageQualifier != "" || t.Inline != nil || len(t.PackedDims) != 0 || t.Signed || t.Unsigned || t.TypeRef != nil {
		return false
	}
	if !namesUserType(&t) {
		return false
	}
	def, ok := m.comp.Lookup(t.Name)
	return ok && def.Kind == DefInterface
}

// barePort reports whether p writes no direction, port kind or data type.
func barePort(p *ast.Port) bool {
	return p.Direction == ast.DirUnspecified && !p.Var && p.NetType == "" && bareType(p.Type)
}

// bareType reports whether t is the zero type: nothing written.
func bareType(t ast.Type) bool {
	return t.Name == "" && t.Inline == nil && len(t.PackedDims) == 0 && !t.Signed && !t.Unsigned && t.TypeRef == nil
}

func paramKind(p *ast.Parameter) SymKind {
	if p.Type.Name == "type" {
		return SymTypeParam
	}
	return SymParameter
}

// declare adds a symbol to s, reporting a clash with an earlier one in the
// same scope. A variable or net that re-declares a port by the same name
// ("output q; reg q;", LRM 23.2.2.3) is folded into the port's symbol.
func (m *Model) declare(s *Scope, kind SymKind, name string, decl ast.Node, child *Scope) *Symbol {
	if name == "" {
		return nil
	}
	k := key(name)
	if prev, dup := s.syms[k]; dup {
		if _, ok := prev.Decl.(*ast.PortDecl); ok && prev.Redeclared == nil && (kind == SymVariable || kind == SymNet) {
			prev.Redeclared = decl // "output x; reg x;"
			return prev
		}
		if prev.Kind == SymPort && prev.Redeclared == nil && (kind == SymVariable || kind == SymNet) && !declaredByHeader(prev) {
			prev.Redeclared = decl
			return prev
		}
		if m.diagsBy == nil {
			m.diagsBy = map[string][]diag.Diagnostic{}
		}
		m.diagsBy[m.cur] = append(m.diagsBy[m.cur], diag.Diagnostic{
			Code: diag.CodeDuplicateDeclaration, Clause: "3.13",
			Severity: diag.Error,
			Range:    decl.Pos(),
			Message:  fmt.Sprintf("%s %q is already declared in this scope", kind, name),
			Related:  []diag.Related{{Range: prev.Decl.Pos(), Message: "first declared here"}},
		})
		return nil
	}
	sym := &Symbol{Name: name, Kind: kind, Decl: decl, Scope: s, Child: child, place: s.next()}
	s.syms[k] = sym
	s.order = append(s.order, sym)
	return sym
}

func (m *Model) declareAll(s *Scope, decls []ast.Decl) {
	for _, d := range decls {
		m.declareIn(s, d)
	}
}

// isNet reports whether a declaration whose net type is netType ("wire" in
// "wire logic a", LRM 6.7.1) and data type typeName declares a net: either is
// a net type.
func isNet(netType, typeName string) bool {
	return netType != "" || netTypes[typeName]
}

var netTypes = map[string]bool{
	"wire": true, "uwire": true, "tri": true, "triand": true, "trior": true, "tri0": true, "tri1": true,
	"wand": true, "wor": true, "trireg": true, "supply0": true, "supply1": true, "interconnect": true,
}

// declareIn adds the names one declaration contributes to scope s, opening
// child scopes for the declarations that have bodies.
func (m *Model) declareIn(s *Scope, d ast.Decl) {
	if m.inline {
		if part := outerPart(d); part != nil {
			defer m.declareEnums(s, part) // after the names d itself declares
		}
	}
	switch n := d.(type) {
	case *ast.Container: // a nested module, interface or program
		kind := SymModule
		skind := ScopeModule
		switch n.ContainerKind {
		case ast.KindInterface:
			kind, skind = SymInterface, ScopeInterface
		case ast.KindProgram:
			kind, skind = SymProgram, ScopeProgram
		}
		child := m.newScope(skind, n.Name, s, n)
		dk := DefModule
		switch n.ContainerKind {
		case ast.KindInterface:
			dk = DefInterface
		case ast.KindProgram:
			dk = DefProgram
		}
		child.nestedDef = &Definition{Kind: dk, Name: n.Name, Decl: n, File: m.cur, nested: child}
		m.noteNested(child)
		m.fillContainer(child, n)
		m.declare(s, kind, n.Name, n, child)
	case *ast.Class:
		child := m.newScope(ScopeClass, n.Name, s, n)
		for i := range n.Params {
			m.declare(child, paramKind(&n.Params[i]), n.Params[i].Name, &n.Params[i], nil)
			m.declareEnums(child, &n.Params[i])
		}
		for i := range n.ExtendsTypes {
			m.declareEnums(child, &n.ExtendsTypes[i])
		}
		for _, x := range n.ExtendsArgExprs {
			m.declareEnums(child, x)
		}
		for i := range n.ImplementsTypes {
			m.declareEnums(child, &n.ImplementsTypes[i])
		}
		m.declareAll(child, n.Body)
		m.declare(s, SymClass, n.Name, n, child)
	case *ast.Typedef:
		if n.ForwardKind != "" || n.Underlying == nil {
			if s.forwardAt == nil {
				s.forwardAt = map[nameKey]ast.Position{}
			}
			if _, seen := s.forwardAt[key(n.Name)]; !seen {
				s.forwardAt[key(n.Name)] = n.Position
			}
			return
		}
		m.declare(s, SymTypedef, n.Name, n, nil)
		if e, ok := n.Underlying.(*ast.Enum); ok {
			m.declareEnum(s, e)
		}
	case *ast.Checker, *ast.Bind:
		// The names in these are not declared (docs/roadmap.md).
		ast.Inspect(d, func(x ast.Node) bool {
			if e, ok := x.(*ast.Enum); ok {
				m.noteOpenEnum(s, s, e)
			}
			return true
		})
	case *ast.Specify:
		// specparams are names of the module (LRM 6.20.5).
		for _, item := range n.Items {
			if _, ok := item.(*ast.Parameter); ok {
				m.declareAll(s, []ast.Decl{item})
			}
		}
	case *ast.PortDecl:
		// One kept in a body declares something a port expression connects to.
		m.declare(s, SymVariable, n.Name, n, nil)
	case *ast.Variable:
		kind := SymVariable
		switch {
		case n.Type.Name == "genvar":
			kind = SymGenvar
		case isNet(n.NetType, n.Type.Name):
			kind = SymNet
		}
		m.declare(s, kind, n.Name, n, nil)
		if e, ok := n.Type.Inline.(*ast.Enum); ok {
			m.declareEnum(s, e)
		}
	case *ast.Parameter:
		m.declare(s, paramKind(n), n.Name, n, nil)
	case *ast.Nettype:
		m.declare(s, SymNettype, n.Name, n, nil)
	case *ast.Function:
		m.declareSubroutine(s, SymFunction, n, n.Name, n.Scope, n.Interface, n.Args, n.Decls, n.Stmts)
	case *ast.Task:
		m.declareSubroutine(s, SymTask, n, n.Name, n.Scope, n.Interface, n.Args, n.Decls, n.Stmts)
	case *ast.Constraint:
		if n.Scope == "" && !n.Prototype {
			m.declare(s, SymConstraint, n.Name, n, nil)
		}
	case *ast.Instantiation:
		for i := range n.Instances {
			if sym := m.declare(s, SymInstance, n.Instances[i].Name, &n.Instances[i], nil); sym != nil {
				sym.Target = n.ModuleType
			}
		}
	case *ast.Modport:
		m.declare(s, SymModport, n.Name, n, nil)
	case *ast.Import:
		if n.Member == "*" {
			s.wildcards = append(s.wildcards, n.Package)
			s.wildcardPos = append(s.wildcardPos, n.Pos())
			if s.Kind != ScopeUnit { // declareInUnit numbers those of a unit
				s.wildcardAt = append(s.wildcardAt, s.next())
			}
		} else if n.Member != "" {
			if s.explicit == nil {
				s.explicit = map[nameKey]string{}
			}
			if _, dup := s.explicit[key(n.Member)]; !dup {
				s.explicit[key(n.Member)] = n.Package
				if s.Kind != ScopeUnit {
					if s.explicitAt == nil {
						s.explicitAt = map[nameKey]int{}
					}
					s.explicitAt[key(n.Member)] = s.next()
				}
			}
		}
	case *ast.Export:
		s.exports = append(s.exports, exportItem{n.Package, n.Member})
	case *ast.Covergroup:
		child := m.newScope(ScopeCovergroup, n.Name, s, n)
		for i := range n.Ports {
			m.declare(child, SymArg, n.Ports[i].Name, &n.Ports[i], nil)
			m.declareEnums(child, &n.Ports[i])
		}
		for i := range n.SamplePorts {
			m.declare(child, SymArg, n.SamplePorts[i].Name, &n.SamplePorts[i], nil)
			m.declareEnums(child, &n.SamplePorts[i])
		}
		if n.Event != nil {
			m.declareEnums(child, n.Event)
		}
		for _, item := range n.Items {
			switch it := item.(type) {
			case *ast.CoverPoint:
				m.declare(child, SymCoverpoint, it.Name, it, nil)
			case *ast.CoverCross:
				m.declare(child, SymCoverpoint, it.Name, it, nil)
				continue // a scope of its own (see crossScope)
			}
			m.declareEnums(child, item)
		}
		for _, item := range n.Items {
			if it, ok := item.(*ast.CoverCross); ok {
				m.crossScope(child, n, it)
			}
		}
		m.declare(s, SymCovergroup, n.Name, n, child)
	case *ast.PropertyDecl:
		child := m.newScope(ScopeProperty, n.Name, s, n)
		m.declareArgs(child, n.Ports)
		m.declareAll(child, n.Decls)
		if n.Body != nil {
			m.declareEnums(child, n.Body)
		}
		m.declare(s, SymProperty, n.Name, n, child)
	case *ast.SequenceDecl:
		child := m.newScope(ScopeProperty, n.Name, s, n)
		m.declareArgs(child, n.Ports)
		m.declareAll(child, n.Decls)
		if n.Body != nil {
			m.declareEnums(child, n.Body)
		}
		m.declare(s, SymSequence, n.Name, n, child)
	case *ast.Let:
		m.declare(s, SymLet, n.Name, n, nil)
		m.declareEnums(s, n)
	case *ast.Clocking:
		child := m.newScope(ScopeClocking, n.Name, s, n)
		for _, it := range n.Items {
			for i := range it.Signals {
				m.declare(child, SymClockingSignal, it.Signals[i].Name, &it.Signals[i], nil)
			}
		}
		m.declareEnums(child, n)
		if n.Name != "" {
			m.declare(s, SymClocking, n.Name, n, child)
		}
	case *ast.GenerateRegion:
		m.declareAll(s, n.Body) // a region only brackets items
	case *ast.GenerateBlock:
		m.genConstruct(s, n)
	case *ast.GenerateIf:
		m.genConstruct(s, n)
	case *ast.GenerateFor:
		m.genConstruct(s, n)
	case *ast.GenerateCase:
		m.genConstruct(s, n)
	case *ast.Initial:
		m.scanStmt(s, n.Body)
	case *ast.Final:
		m.scanStmt(s, n.Body)
	case *ast.Always:
		m.scanStmt(s, n.Body)
	case *ast.AssertionItem:
		m.scanStmt(s, n.Body)
	}
}

func (m *Model) declareEnum(s *Scope, e *ast.Enum) { m.declareEnumFrom(s, s, e) }

// declareEnumFrom declares the members of e in s, their values being written
// where the names of from are seen (see declareEnumsFrom).
func (m *Model) declareEnumFrom(s, from *Scope, e *ast.Enum) {
	if m.inline {
		m.noteEnum(e, from)
	}
	if enclosesNames(s) {
		from = m.shadowScope(s, from, e)
	}
	m.noteOpenEnum(s, from, e)
	for i := range e.Members {
		mem := &e.Members[i]
		// "enum {A, B} x, y;" gives each declarator its own copy of the enum,
		// at the same source position: the second copy is not a clash.
		for _, name := range mem.Names() {
			if prev, ok := s.syms[key(name)]; ok && sameEnumMember(prev.Decl, mem) {
				continue
			}
			in := s
			if prev, ok := s.syms[key(name)]; ok && prev.Kind != SymEnumMember && from.Node == ast.Node(e) {
				in = from // see shadowScope
			}
			if sym := m.declare(in, SymEnumMember, name, mem, nil); sym != nil {
				sym.Owner = e
			}
		}
	}
}

// inheritedArgs is args with what each formal takes from the one before it
// (LRM 13.3): a formal with no direction of its own has the previous formal's
// direction, with the const and static of a ref, and one with neither a
// direction nor a data type has its data type too. The first formal, and one with a direction but no type, keep the
// defaults (input, logic). Unpacked dimensions belong to each name. args is
// returned as it is when nothing is inherited.
func inheritedArgs(args []ast.Arg) []ast.Arg {
	out := args
	for i := 1; i < len(args); i++ {
		if args[i].Direction != ast.DirUnspecified {
			continue
		}
		prev := out[i-1]
		bare := bareType(args[i].Type)
		if prev.Direction == ast.DirUnspecified && (!bare || bareType(prev.Type)) {
			continue
		}
		if &out[0] == &args[0] {
			out = append([]ast.Arg(nil), args...)
		}
		out[i].Direction, out[i].Const, out[i].Static = prev.Direction, prev.Const, prev.Static
		if bare {
			out[i].Type = prev.Type
		}
	}
	return out
}

// formalArgs is the formals of the function or task sym, with LRM 13.3
// inheritance applied.
func formalArgs(sym *Symbol) []ast.Arg {
	if sym.Child != nil && sym.Child.formals != nil {
		return sym.Child.formals
	}
	switch fn := sym.Decl.(type) {
	case *ast.Function:
		return inheritedArgs(fn.Args)
	case *ast.Task:
		return inheritedArgs(fn.Args)
	}
	return nil
}

// inheritedArg is d, a formal declared in subroutine scope s, with what it
// inherits from the formals before it.
func inheritedArg(s *Scope, d *ast.Arg) *ast.Arg {
	if s == nil {
		return d
	}
	var args []ast.Arg
	switch fn := s.Node.(type) {
	case *ast.Function:
		args = fn.Args
	case *ast.Task:
		args = fn.Args
	}
	for i := range args {
		if &args[i] == d && i < len(s.formals) {
			return &s.formals[i]
		}
	}
	return d
}

func (m *Model) declareArgs(s *Scope, args []ast.Arg) {
	for i := range args {
		m.declare(s, SymArg, args[i].Name, &args[i], nil)
		m.declareEnums(s, &args[i])
	}
}

// declareSubroutine opens a function or task scope. A definition qualified with
// a class ("C::m") is not a member name of the enclosing scope; its scope nests
// in the class once classes are known.
func (m *Model) declareSubroutine(s *Scope, kind SymKind, n ast.Decl, name, class, iface string, args []ast.Arg, decls []ast.Decl, stmts []ast.Stmt) {
	child := m.newScope(ScopeSubroutine, name, s, n)
	child.formals = inheritedArgs(args)
	m.declareArgs(child, args)
	m.declareAll(child, decls)
	for _, st := range stmts {
		m.scanStmt(child, st)
	}
	if class != "" {
		m.pending = append(m.pending, pendingMethod{child, class})
		return
	}
	if iface != "" {
		return // "p.name" is the interface's member, not one of this scope
	}
	// A prototype ("extern", DPI) names the member too; its body, if any, is
	// declared elsewhere.
	m.declare(s, kind, name, n, child)
}

// genConstruct declares the blocks of one generate construct (an if chain, a
// case, a loop or a bare block). Unnamed blocks are called genblkN, where N
// counts the generate constructs of the enclosing scope (LRM 27.6), so every
// branch of one construct shares the number. The branches are alternatives, so
// two of them having the same name is not a clash.
func (m *Model) genConstruct(s *Scope, d ast.Decl) {
	s.anon++
	k := s.anon
	var walk func(d ast.Decl, branch bool)
	walk = func(d ast.Decl, branch bool) {
		switch n := d.(type) {
		case *ast.GenerateBlock:
			m.openGenerate(s, n, n.Label, k, nil)
			if child := m.nodes[n]; branch && child != nil {
				if m.conditional == nil {
					m.conditional = map[*Scope]bool{}
				}
				m.conditional[child] = true
			}
		case *ast.GenerateIf:
			if n.Cond != nil {
				m.declareEnums(s, n.Cond) // outside the blocks, as all of the header is
			}
			walk(n.Then, true)
			if n.Else != nil {
				walk(n.Else, true)
			}
		case *ast.GenerateCase:
			if n.Expr != nil {
				m.declareEnums(s, n.Expr)
			}
			for i := range n.Items {
				for _, x := range n.Items[i].Exprs {
					m.declareEnums(s, x)
				}
				walk(n.Items[i].Body, true)
			}
		case *ast.GenerateFor:
			m.openGenerate(s, n.Body, n.Body.Label, k, n)
			// The header is no part of the block (LRM 27.4), nor a scope (LRM
			// 23.9), though it may declare the genvar.
			header := m.HeaderScope(s, n)
			for _, x := range []ast.Expr{n.Init, n.Cond} {
				if x != nil {
					m.declareEnumsFrom(s, header, x)
				}
			}
			if n.Step != nil {
				m.declareEnumsFrom(s, header, n.Step)
			}
		}
	}
	walk(d, false)
}

// openGenerate opens the scope of one generate block of construct k; loop is
// the generate for it belongs to, whose "genvar" it declares.
func (m *Model) openGenerate(s *Scope, b *ast.GenerateBlock, label string, k int, loop *ast.GenerateFor) {
	name := label
	if name == "" {
		name = fmt.Sprintf("genblk%d", k)
	}
	child := m.newScope(ScopeGenerate, name, s, b)
	child.place = s.next()
	if loop != nil && loop.Genvar && loop.Var != "" {
		// "for (genvar i = ...)" declares i for the block and for the header.
		// The header is no part of the block and sees nothing else of it, so
		// it has a scope of its own, the one of the loop (see HeaderScope).
		sym := m.declare(child, SymGenvar, loop.Var, loop, nil)
		header := m.newScope(ScopeGenerate, "", s, loop)
		header.place = child.place
		header.syms[key(loop.Var)] = sym
		header.order = append(header.order, sym)
	}
	m.declareAll(child, b.Body)
	if prev, dup := s.syms[key(name)]; dup && prev.Kind == SymGenerateBlock && m.construct[prev] == k {
		return // another branch of the same construct
	}
	if sym := m.declare(s, SymGenerateBlock, name, b, child); sym != nil {
		if m.construct == nil {
			m.construct = map[*Symbol]int{}
		}
		m.construct[sym] = k
	}
}

// scanStmt opens scopes for the blocks and loops inside a statement.
func (m *Model) scanStmt(s *Scope, st ast.Stmt) {
	if st == nil {
		return
	}
	ast.Walk(&stmtScanner{m: m, scope: s}, st)
}

type stmtScanner struct {
	m     *Model
	scope *Scope
}

func (v *stmtScanner) Visit(n ast.Node) ast.Visitor {
	switch n := n.(type) {
	case *ast.If:
		if n.Pattern == nil {
			return v
		}
		// The pattern's variables are seen by its guard and the then branch
		// (LRM 12.6.2).
		child := v.m.newScope(ScopeBlock, "", v.scope, n)
		v.enums(v.scope, n.Cond, n.Pattern)
		v.m.declarePattern(child, v.scope, n.Cond, n.Pattern)
		v.enums(child, n.Guard)
		inner := &stmtScanner{m: v.m, scope: child}
		ast.Walk(inner, n.Then)
		ast.Walk(v, n.Else)
		return nil
	case *ast.Conditional:
		// "x matches p ? a : b" (LRM 12.6.3, A.6.6 cond_predicate): the
		// pattern's variables are seen by the guards after it and by a.
		var matches []*ast.Binary
		for c := n.Cond; c != nil; {
			b, ok := c.(*ast.Binary)
			if !ok {
				break
			}
			if b.Op == "matches" {
				matches = append(matches, b)
				break
			}
			if b.Op != "&&&" {
				break
			}
			if y, ok := b.Y.(*ast.Binary); ok && y.Op == "matches" {
				matches = append(matches, y)
			}
			c = b.X
		}
		if len(matches) == 0 {
			return v
		}
		child := v.m.newScope(ScopeBlock, "", v.scope, n)
		for i := len(matches) - 1; i >= 0; i-- {
			v.m.declarePattern(child, v.scope, matches[i].X, matches[i].Y)
		}
		v.enums(child, n.Cond)
		ast.Walk(&stmtScanner{m: v.m, scope: child}, n.Then)
		ast.Walk(v, n.Else)
		return nil
	case *ast.Case:
		if !n.Matches {
			return v
		}
		v.enums(v.scope, n.Subject)
		for i := range n.Items {
			it := &n.Items[i]
			child := v.m.newScope(ScopeBlock, "", v.scope, it)
			v.enums(v.scope, it.Exprs...)
			v.enums(child, it.Guard)
			for _, p := range it.Exprs {
				v.m.declarePattern(child, v.scope, n.Subject, p)
			}
			ast.Walk(&stmtScanner{m: v.m, scope: child}, it.Body)
		}
		return nil
	case *ast.Labeled:
		if v.scope.labels == nil {
			v.scope.labels = map[nameKey]bool{}
		}
		v.scope.labels[key(n.Label)] = true
	case *ast.Block:
		if n.Label == "" && len(n.Decls) == 0 && !v.m.holders[n] {
			return v
		}
		child := v.m.newScope(ScopeBlock, n.Label, v.scope, n)
		v.m.declareAll(child, n.Decls)
		if n.Label != "" {
			v.m.declare(v.scope, SymBlock, n.Label, n, child)
		}
		return &stmtScanner{m: v.m, scope: child}
	case *ast.For:
		if len(n.InitDecls) == 0 {
			return v
		}
		child := v.m.newScope(ScopeBlock, "", v.scope, n)
		v.m.declareAll(child, n.InitDecls)
		return &stmtScanner{m: v.m, scope: child}
	case *ast.Foreach:
		child := v.m.newScope(ScopeBlock, "", v.scope, n)
		for _, name := range n.Vars {
			if name != "" {
				v.m.declare(child, SymLoopVar, name, n, nil)
			}
		}
		return &stmtScanner{m: v.m, scope: child}
	case *ast.Enum:
		if v.m.inline {
			v.m.declareEnum(v.scope, n)
		}
	case nil:
	default:
		if v.m.holders[n] {
			walkHolder(v, &stmtScanner{m: v.m, scope: v.m.holderScope(v.scope, n)}, n)
			return nil
		}
	}
	return v
}

// enums declares in s the members of the enums in expressions the scanner does
// not walk.
func (v *stmtScanner) enums(s *Scope, xs ...ast.Expr) {
	for _, x := range xs {
		if x != nil {
			v.m.declareEnums(s, x)
		}
	}
}

// resolvePending nests each out-of-block method in its class's scope.
func (m *Model) resolvePending() {
	for _, p := range m.pending {
		res := p.scope.Parent.Lookup(p.class)
		if res.Symbol != nil && res.Symbol.Child != nil && res.Symbol.Kind == SymClass {
			p.scope.Parent = res.Symbol.Child
		}
	}
	m.pending = nil
}

// canonName is the name an identifier is looked up by. An escaped identifier
// names the same thing as the plain one spelled without the backslash (LRM
// 5.6.1: "\cpu3 " and "cpu3" are identical).
func canonName(name string) string { return ident.Canon(name) }

// nameKey is a name as the maps of a Scope and a Compilation are keyed: its
// canonical spelling (LRM 5.6.1). A distinct type, so that indexing one of
// them with a name as written does not compile: every key goes through key.
type nameKey string

// key is the nameKey of name.
func key(name string) nameKey { return nameKey(ident.Canon(name)) }

// patternVar is where a pattern variable (".name", LRM 12.6) gets its type:
// the subject the pattern is matched against, in the scope around it, and the
// steps from the subject to the variable.
type patternVar struct {
	subject ast.Expr
	outer   *Scope
	steps   []patternStep
}

// patternStep is one step into a value: a tagged union's member or a struct's
// member, by name, or a struct member by position.
type patternStep struct {
	member string
	pos    int
}

// declarePattern declares in s the variables pattern p binds, matched
// against subject, which is seen from outer.
func (m *Model) declarePattern(s, outer *Scope, subject, p ast.Expr) {
	var walk func(p ast.Expr, steps []patternStep)
	walk = func(p ast.Expr, steps []patternStep) {
		switch p := p.(type) {
		case *ast.PatternBind:
			if m.declare(s, SymVariable, p.Name, p, nil) != nil {
				if m.patternVars == nil {
					m.patternVars = map[*ast.PatternBind]patternVar{}
				}
				m.patternVars[p] = patternVar{subject, outer, append([]patternStep(nil), steps...)}
			}
		case *ast.PatternTagged:
			if p.Sub != nil {
				walk(p.Sub, append(steps, patternStep{member: p.Member}))
			}
		case *ast.PatternStruct:
			for i, it := range p.Items {
				walk(it, append(steps, patternStep{member: p.Names[i], pos: i}))
			}
		}
	}
	walk(p, nil)
}

// UpwardRef is a hierarchical name "a.b.c" whose first component is not
// declared where it is written. It may be an upward reference (LRM 23.8),
// found through the instances above the one it is in, which only elaboration
// can check.
type UpwardRef struct {
	Scope *Scope   // where the name is written
	Path  []string // its components, {"a", "b", "c"}
	At    ast.Position
	// Call, if set, is the call of a task or function the name is the callee
	// of. With a simple name, Path {"f"}, no scope around the call declares
	// it, and it is looked for in the scopes above the instance until a task
	// or function of that name is found (LRM 23.8, 23.8.1); with a dotted one,
	// "u.f(x)", it is the task or function of the scope that path reaches
	// (LRM 23.8). See CheckUpwardCall.
	Call *ast.Call
}

func (m *Model) noteUpward(s *Scope, e ast.Expr, path []string) {
	m.noteUpwardRef(e, UpwardRef{Scope: s, Path: path, At: e.Pos()})
}

func (m *Model) noteUpwardRef(e ast.Expr, r UpwardRef) {
	m.upMu.Lock()
	defer m.upMu.Unlock()
	if m.upward == nil {
		m.upward = map[ast.Expr]UpwardRef{}
	}
	if _, seen := m.upward[e]; !seen {
		m.upward[e] = r
	}
}

// UpwardRefs returns the hierarchical names bound so far whose first component
// is not visible where they are written, in source order. Binding does not
// report them; the elaborator checks each in the instances it reaches.
func (m *Model) UpwardRefs() []UpwardRef {
	m.upMu.Lock()
	defer m.upMu.Unlock()
	out := make([]UpwardRef, 0, len(m.upward))
	for _, r := range m.upward {
		out = append(out, r)
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := out[i].At, out[j].At
		if a.File != b.File {
			return a.File < b.File
		}
		if a.Line != b.Line {
			return a.Line < b.Line
		}
		return a.Character < b.Character
	})
	return out
}

// Formals is the argument list of a function or task symbol with LRM 13.3
// inheritance applied, so "output int a, b" makes b an output int too. It is
// nil for any other symbol.
func (s *Symbol) Formals() []ast.Arg { return formalArgs(s) }

// declaredByHeader reports whether a module header gave the port its whole
// declaration, ANSI style, so the body may not declare it again (LRM
// 23.2.2.2).
func declaredByHeader(sym *Symbol) bool {
	p, ok := sym.Decl.(*ast.Port)
	return ok && !p.FromBody && sym.Port != nil && sym.Port.Direction != ast.DirUnspecified
}

// crossScope makes the scope of a cross's body, where the types of its
// tuples are declared as if by "typedef struct { ... } CrossValType;" and
// "typedef CrossValType CrossQueueType[$];" (LRM 19.6.1.3): a member for
// each coverpoint, named after it and of its type.
func (m *Model) crossScope(cg *Scope, n *ast.Covergroup, x *ast.CoverCross) {
	cs := m.newScope(ScopeCovergroup, x.Name, cg, x)
	points := map[string]*ast.CoverPoint{}
	for _, item := range n.Items {
		if cp, ok := item.(*ast.CoverPoint); ok && cp.Name != "" {
			points[canonName(cp.Name)] = cp
		}
	}
	tuple := &ast.Struct{}
	tuple.Position = x.Position
	for _, e := range x.Items {
		id, ok := e.(*ast.Ident)
		if !ok {
			continue
		}
		mem := ast.Variable{Name: id.Name}
		mem.Position = id.Pos()
		var of ast.Expr = id
		switch cp := points[canonName(id.Name)]; {
		case cp != nil && cp.Type.Name != "":
			mem.Type = cp.Type
		case cp != nil:
			of = cp.X
			fallthrough
		default:
			ref := &ast.TypeRef{X: of}
			ref.Position = id.Pos()
			mem.Type = ast.Type{Position: id.Pos(), Name: "type", TypeRef: ref}
		}
		tuple.Members = append(tuple.Members, mem)
	}
	val := &ast.Typedef{Name: "CrossValType", Underlying: tuple}
	val.Position = x.Position
	dollar := &ast.Literal{Kind: ast.LitUnbounded, Text: "$"}
	dollar.Position = x.Position
	queue := &ast.Typedef{Name: "CrossQueueType", Underlying: &ast.TypeAlias{Type: ast.Type{Position: x.Position, Name: "CrossValType"}},
		UnpackedDims: []ast.Dim{{LeftExpr: dollar}}}
	queue.Position = x.Position
	m.declare(cs, SymTypedef, val.Name, val, nil)
	m.declare(cs, SymTypedef, queue.Name, queue, nil)
	m.declareAll(cs, x.Body)
	for _, e := range append([]ast.Expr{x.Iff}, x.Items...) {
		if e != nil {
			m.declareEnums(cs, e)
		}
	}
}

// sameName reports whether a and b, as written, name the same identifier
// (LRM 5.6.1).
func sameName(a, b string) bool { return ident.Same(a, b) }

// namesUserType reports whether t, written as a type, could name something a
// user declared, so that it is looked up. A built-in type written as its
// keyword ("int", "string") is never a user's identifier, even when one is
// declared escaped with the same characters ("logic \int ;" declares a
// variable that "int y;" does not name, LRM 5.6.1); the test is on the
// spelling as written, since Canon gives the two the same key. A keyword that
// `begin_keywords leaves out is an ordinary name (Plain, LRM 22.14).
func namesUserType(t *ast.Type) bool {
	return t.Name != "" && (t.Plain || t.PackageQualifier != "" || !ident.Keyword(t.Name))
}
