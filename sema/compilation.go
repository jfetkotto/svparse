package sema

import (
	"fmt"
	"slices"
	"sync"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
	"github.com/jfetkotto/svparse/v2/internal/ident"
)

// DefKind says what a top-level Definition is.
type DefKind uint8

const (
	DefModule DefKind = iota
	DefInterface
	DefProgram
	DefUDP
	DefPackage
	DefConfig
)

func (k DefKind) String() string {
	return [...]string{"module", "interface", "program", "primitive", "package", "configuration"}[k%6]
}

// Definition is a top-level design element or package.
type Definition struct {
	Kind DefKind
	Name string
	Decl ast.Decl
	File string

	// nested is the scope of a module, interface or program declared inside
	// another design element (LRM 23.4); nil for a top-level definition, whose
	// scope the Model keeps in defs.
	nested *Scope
}

// Pos is the position of the definition's name.
func (d *Definition) Pos() ast.Position { return d.Decl.Pos() }

// Options configure a Compilation.
type Options struct {
	// SingleUnit makes all files share one $unit scope, as the -mfcu option
	// of simulators does (LRM 3.12.1). By default each file is its own
	// compilation unit.
	SingleUnit bool
}

// Unit is a compilation-unit scope, "$unit" (LRM 3.12.1): the names declared
// outside any module, interface, program, package or other design element.
type Unit struct {
	// Name is "$unit" for a shared unit, or the file path of a per-file unit.
	Name  string
	Files []string

	members map[nameKey]ast.Decl
	order   []string
}

// Lookup returns the declaration of name in the unit, if any.
func (u *Unit) Lookup(name string) (ast.Decl, bool) {
	if u == nil {
		return nil, false
	}
	d, ok := u.members[key(name)]
	return d, ok
}

// Names lists the names declared in the unit, in declaration order.
func (u *Unit) Names() []string {
	if u == nil {
		return nil
	}
	return append([]string(nil), u.order...)
}

// Compilation is a set of parsed files treated as one design: its design
// elements, packages and compilation units. Adding or removing a file
// invalidates what was derived, and the next query recomputes it. A
// Compilation is not safe for concurrent use.
type Compilation struct {
	opts  Options
	files []*ast.File
	built *index
	model *Model
	// prev is the compilation this one continues, until the model is built (see
	// NewCompilationFrom).
	prev *Compilation
}

// index is everything derived from the files.
type index struct {
	defs         []*Definition
	design       map[nameKey]*Definition // modules, interfaces, programs, primitives
	packages     map[nameKey]*Definition
	configs      map[nameKey]*Definition
	units        []*Unit
	unitOf       map[string]*Unit
	usedDesign   func() map[*Definition]bool
	externs      map[nameKey]*ast.ExternContainer // by name, the first wins
	checkers     map[nameKey]bool
	checkerDecls map[nameKey]*ast.Checker
	inlineEnums  map[string]bool // the files that have some (see enumscope.go)
	diags        []diag.Diagnostic
	byDecl       map[ast.Decl]*Definition
	named        func() instanceNames // worked out when first asked for
}

// instanceNames are names in use in a compilation, wherever they are, in canonical
// form.
type instanceNames struct {
	// scopes counts what may be the scope_name of an upward reference, a name
	// "a.b" whose a is looked for around the instances above (LRM 23.8): the
	// instances, nested design elements, generate blocks, named blocks and
	// subroutines. The top-level design elements are not among them.
	scopes map[string]int
	bound  map[string]bool // the modules that bind directives instantiate
	nested map[string]bool // the nested modules, interfaces and programs
}

func instanceNamesOf(files []*ast.File) instanceNames {
	out := instanceNames{map[string]int{}, map[string]bool{}, map[string]bool{}}
	count := func(name string) {
		if name != "" {
			out.scopes[canonName(name)]++
		}
	}
	for _, f := range files {
		top := map[*ast.Container]bool{}
		for _, d := range f.Decls {
			if c, ok := d.(*ast.Container); ok && c.Name != "" {
				top[c] = true
				out.scopes[canonName(c.Name)]--
			}
		}
		ast.Inspect(f, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.Instance:
				count(n.Name)
			case *ast.Container:
				count(n.Name)
				if !top[n] {
					out.nested[canonName(n.Name)] = true
				}
			case *ast.GenerateBlock:
				count(n.Label)
			case *ast.Block:
				count(n.Label)
			case *ast.Labeled:
				count(n.Label)
			case *ast.Function:
				count(n.Name)
			case *ast.Task:
				count(n.Name)
			case *ast.Bind:
				if n.Inst != nil {
					out.bound[canonName(n.Inst.ModuleType)] = true
				}
			}
			return true
		})
	}
	return out
}

// NewCompilation returns an empty Compilation.
func NewCompilation(opts Options) *Compilation { return &Compilation{opts: opts} }

// NewCompilationFrom returns an empty Compilation that continues prev: when the
// files added to it are the files of prev, except that some modules,
// interfaces and programs were edited, added or removed, the Definitions and
// Scopes of every file that did not change are the ones prev has, not copies of
// them. An editor that rebuilds after each keystroke then keeps what it learned
// about the rest of the design, and elaboration can keep the instances built
// from it (see elab.Options.Previous).
//
// Anything else that changed (a package, a bind, an extern module, a checker, a
// configuration; see localOnly) makes it start again, as it does with
// Options.SingleUnit: what such a file declares is read from anywhere, so
// nothing built before can be told to still be right. Reuse
// is decided by the *ast.File of each path, so a file must be re-added as the
// same tree when it has not changed. prev must not be changed after this call;
// it may still be read.
func NewCompilationFrom(prev *Compilation, opts Options) *Compilation {
	c := &Compilation{opts: opts}
	if prev != nil && (prev.model != nil || prev.built != nil) {
		c.prev = prev
	}
	return c
}

// localOnly reports whether a file declares nothing that another file can see
// besides the names of its modules, interfaces and programs. What it declares
// outside them (parameters, types, classes, subroutines, imports) is in the
// $unit scope of the file, which is its own unless Options.SingleUnit says
// otherwise (LRM 3.12.1), so editing it cannot change what any other file
// means. A package, an extern module, a checker, a bind or a configuration can
// be read from anywhere, and so can anything this does not know.
func localOnly(f *ast.File) bool {
	for _, d := range f.Decls {
		switch d.(type) {
		case *ast.Container, *ast.Parameter, *ast.Typedef, *ast.Class, *ast.Function, *ast.Task,
			*ast.Variable, *ast.Nettype, *ast.Covergroup, *ast.Let, *ast.PropertyDecl, *ast.SequenceDecl, *ast.Import:
		default:
			return false
		}
	}
	return true
}

// AddFile adds f to the compilation. A file with the same Path as one already
// added replaces it, which is how an editor re-adds a file after a change. A
// nil file is ignored.
func (c *Compilation) AddFile(f *ast.File) {
	if f == nil {
		return
	}
	c.built, c.model = nil, nil
	for i, old := range c.files {
		if old.Path == f.Path {
			c.files[i] = f
			return
		}
	}
	c.files = append(c.files, f)
}

// RemoveFile drops the file with the given path, if present.
func (c *Compilation) RemoveFile(path string) {
	for i, f := range c.files {
		if f.Path == path {
			c.files = append(c.files[:i:i], c.files[i+1:]...)
			c.built, c.model = nil, nil
			return
		}
	}
}

// Files returns the files in the order they were added.
func (c *Compilation) Files() []*ast.File { return append([]*ast.File(nil), c.files...) }

// Definitions returns every module, interface, program, primitive, package and
// configuration, in file and source order. A name defined twice appears twice.
func (c *Compilation) Definitions() []*Definition {
	return append([]*Definition(nil), c.index().defs...)
}

// HasNested reports whether a module, interface or program called name is declared
// inside another, anywhere (LRM 23.4).
func (c *Compilation) HasNested(name string) bool {
	return c.index().named().nested[canonName(name)]
}

// Lookup finds a module, interface, program or primitive by name, the
// "definitions name space" of LRM 3.13. If the name is defined more than once
// the first definition wins.
func (c *Compilation) Lookup(name string) (*Definition, bool) {
	d, ok := c.index().design[key(name)]
	return d, ok
}

// Package finds a package by name (the package name space).
func (c *Compilation) Package(name string) (*Definition, bool) {
	d, ok := c.index().packages[key(name)]
	return d, ok
}

// IsChecker reports whether name is declared as a checker anywhere. Checkers
// are not definitions: nothing is elaborated inside one.
func (c *Compilation) IsChecker(name string) bool { return c.index().checkers[key(name)] }

// Config finds a configuration by name.
func (c *Compilation) Config(name string) (*Definition, bool) {
	d, ok := c.index().configs[key(name)]
	return d, ok
}

// Units returns the compilation units.
func (c *Compilation) Units() []*Unit { return append([]*Unit(nil), c.index().units...) }

// Unit returns the $unit scope that contains the file with the given path.
func (c *Compilation) Unit(path string) (*Unit, bool) {
	u, ok := c.index().unitOf[path]
	return u, ok
}

// Tops returns the modules, interfaces and programs that nothing instantiates
// or binds: the roots of the design hierarchy (LRM 23.3.1).
func (c *Compilation) Tops() []*Definition {
	idx := c.index()
	used := idx.usedDesign()
	var out []*Definition
	for _, d := range idx.defs {
		switch d.Kind {
		case DefModule, DefInterface, DefProgram:
			if !used[d] && idx.design[key(d.Name)] == d {
				out = append(out, d)
			}
		}
	}
	return out
}

// Diagnostics returns the problems found while building the compilation:
// names defined twice. They are sorted by position.
func (c *Compilation) Diagnostics() []diag.Diagnostic {
	return append([]diag.Diagnostic(nil), c.index().diags...)
}

func (c *Compilation) index() *index {
	if c.built == nil {
		c.built = c.build()
	}
	return c.built
}

func (c *Compilation) build() *index {
	idx := &index{
		design:       map[nameKey]*Definition{},
		packages:     map[nameKey]*Definition{},
		configs:      map[nameKey]*Definition{},
		unitOf:       map[string]*Unit{},
		usedDesign:   sync.OnceValue(func() map[*Definition]bool { return c.usedDesignDefinitions() }),
		externs:      map[nameKey]*ast.ExternContainer{},
		checkers:     map[nameKey]bool{},
		checkerDecls: map[nameKey]*ast.Checker{},
		byDecl:       map[ast.Decl]*Definition{},
		named:        sync.OnceValue(func() instanceNames { return instanceNamesOf(c.files) }),
	}
	var before map[ast.Decl]*Definition
	if c.prev != nil && c.prev.built != nil {
		before = c.prev.built.byDecl
	}
	var shared *Unit
	if c.opts.SingleUnit {
		shared = &Unit{Name: "$unit", members: map[nameKey]ast.Decl{}}
		idx.units = append(idx.units, shared)
	}
	var set diag.Set
	for _, f := range c.files {
		u := shared
		if u == nil {
			u = &Unit{Name: f.Path, members: map[nameKey]ast.Decl{}}
			idx.units = append(idx.units, u)
		}
		u.Files = append(u.Files, f.Path)
		idx.unitOf[f.Path] = u

		var enums inlineEnums
		ast.Inspect(f, func(n ast.Node) bool {
			enums.count(n)
			switch x := n.(type) {
			case *ast.ExternContainer:
				if idx.externs[key(x.Name)] == nil {
					idx.externs[key(x.Name)] = x
				}
			case *ast.Checker:
				idx.checkers[key(x.Name)] = true
				if idx.checkerDecls[key(x.Name)] == nil {
					idx.checkerDecls[key(x.Name)] = x
				}

			}
			return true
		})
		if enums.any() {
			if idx.inlineEnums == nil {
				idx.inlineEnums = map[string]bool{}
			}
			idx.inlineEnums[f.Path] = true
		}
		for _, d := range f.Decls {
			if def := definitionOf(d, f.Path); def != nil {
				if old := before[d]; old != nil {
					def = old // the same declaration is the same definition
				}
				idx.byDecl[d] = def
				idx.add(def, &set)
				continue
			}
			names := declaredNames(d)
			if enums.any() {
				unitEnums(d, func(e *ast.Enum) { names = append(names, enumConstants(e)...) })
			}
			for _, name := range names {
				if prev, dup := u.members[key(name.name)]; dup {
					if sameEnumMember(prev, name.decl) {
						continue
					}
					set.Add(duplicate(diag.CodeDuplicateDeclaration, "3.13", "declaration", name.name, name.decl, prev))
					continue
				}
				u.members[key(name.name)] = name.decl
				u.order = append(u.order, name.name)
			}
		}
	}
	idx.diags = set.Sorted()
	return idx
}

// usedDesignDefinitions resolves instantiation statements by lexical scope, even
// inside inactive generate blocks. A nested definition can hide a design
// definition of the same name (LRM 23.3.1, 23.4).
func (c *Compilation) usedDesignDefinitions() map[*Definition]bool {
	idx, m := c.index(), c.Model()
	used := make(map[*Definition]bool)
	use := func(name string) {
		if d := idx.design[key(name)]; d != nil {
			used[d] = true
		}
	}
	var walk func(*Scope, ast.Node)
	walk = func(s *Scope, root ast.Node) {
		ast.Inspect(root, func(n ast.Node) bool {
			if n == nil {
				return false
			}
			if n != root {
				if inner, ok := m.ScopeOf(n); ok && inner != s {
					walk(inner, n)
					return false
				}
			}
			switch x := n.(type) {
			case *ast.Bind:
				// The instance is placed in the bind's target scope, not
				// here (LRM 23.11). Keep the design-name candidate.
				if x.Inst != nil {
					use(x.Inst.ModuleType)
				}
				return false
			case *ast.Instantiation:
				if _, nested := m.NestedDefinition(s, x.ModuleType); !nested {
					use(x.ModuleType)
				}
			}
			return true
		})
	}
	for _, f := range c.files {
		s, _ := m.UnitScope(f.Path)
		walk(s, f)
	}
	return used
}

// add records a definition, reporting a clash with an earlier one in the same
// name space.
func (idx *index) add(def *Definition, set *diag.Set) {
	idx.defs = append(idx.defs, def)
	space := idx.design
	switch def.Kind {
	case DefPackage:
		space = idx.packages
	case DefConfig:
		space = idx.configs
	}
	if prev, dup := space[key(def.Name)]; dup {
		set.Add(duplicate(diag.CodeDuplicateDefinition, "3.13", def.Kind.String(), def.Name, def.Decl, prev.Decl))
		return
	}
	space[key(def.Name)] = def
}

func duplicate(code, clause, what, name string, at, first ast.Decl) diag.Diagnostic {
	return diag.Diagnostic{
		Code: code, Clause: clause,
		Severity: diag.Error,
		Range:    at.Pos(),
		Message:  fmt.Sprintf("%s %q is already defined", what, name),
		Related:  []diag.Related{{Range: first.Pos(), Message: "first defined here"}},
	}
}

// definitionOf reports whether d is a top-level design element or package.
func definitionOf(d ast.Decl, file string) *Definition {
	switch n := d.(type) {
	case *ast.Container:
		kind := DefModule
		switch n.ContainerKind {
		case ast.KindInterface:
			kind = DefInterface
		case ast.KindProgram:
			kind = DefProgram
		}
		return &Definition{Kind: kind, Name: n.Name, Decl: n, File: file}
	case *ast.Package:
		return &Definition{Kind: DefPackage, Name: n.Name, Decl: n, File: file}
	case *ast.UDP:
		return &Definition{Kind: DefUDP, Name: n.Name, Decl: n, File: file}
	case *ast.Config:
		return &Definition{Kind: DefConfig, Name: n.Name, Decl: n, File: file}
	}
	return nil
}

type declared struct {
	name string
	decl ast.Decl
}

// declaredNames lists the names a top-level declaration adds to the $unit
// scope. Enum constants are declared in the scope of their enum (LRM 6.19).
// Forward typedefs, prototypes and out-of-block method definitions declare
// nothing: they refer to a declaration made elsewhere.
func declaredNames(d ast.Decl) []declared {
	switch n := d.(type) {
	case *ast.Class:
		return []declared{{n.Name, n}}
	case *ast.Typedef:
		if n.ForwardKind != "" || n.Underlying == nil {
			return nil
		}
		out := []declared{{n.Name, n}}
		if e, ok := n.Underlying.(*ast.Enum); ok {
			out = append(out, enumConstants(e)...)
		}
		return out
	case *ast.Function:
		if n.Scope != "" || n.Interface != "" || n.Prototype {
			return nil
		}
		return []declared{{n.Name, n}}
	case *ast.Task:
		if n.Scope != "" || n.Interface != "" || n.Prototype {
			return nil
		}
		return []declared{{n.Name, n}}
	case *ast.Parameter:
		return []declared{{n.Name, n}}
	case *ast.Variable:
		out := []declared{{n.Name, n}}
		if e, ok := n.Type.Inline.(*ast.Enum); ok {
			out = append(out, enumConstants(e)...)
		}
		return out
	case *ast.Nettype:
		return []declared{{n.Name, n}}
	case *ast.Covergroup:
		return []declared{{n.Name, n}}
	case *ast.Let:
		return []declared{{n.Name, n}}
	case *ast.PropertyDecl:
		return []declared{{n.Name, n}}
	case *ast.SequenceDecl:
		return []declared{{n.Name, n}}
	}
	return nil
}

func enumConstants(e *ast.Enum) []declared {
	out := make([]declared, 0, len(e.Members))
	for i := range e.Members {
		for _, name := range e.Members[i].Names() { // "A[2]" declares A0 and A1 (LRM 6.19.2)
			out = append(out, declared{name, &e.Members[i]})
		}
	}
	return out
}

// sameEnumMember reports whether a and b are one member of an enum: in "enum
// {A, B} x, y;" each declarator has a copy of the enum, at one position.
func sameEnumMember(a, b ast.Node) bool {
	x, ok := a.(*ast.EnumMember)
	y, too := b.(*ast.EnumMember)
	return ok && too && x.Pos() == y.Pos()
}

// UDPPorts returns the ports of a primitive: its own, or for "primitive
// p(.*);" those of the extern declaration of that name (LRM 23.5), whose bare
// names take the direction and type the body declares for them (LRM A.5.1).
// Without an extern declaration it is the ports the body declares, in the
// order written.
func (c *Compilation) UDPPorts(u *ast.UDP) []ast.Port {
	if !u.WildcardPorts {
		return u.Ports
	}
	ex := c.index().externs[key(u.Name)]
	if ex == nil || ex.Kind != "primitive" {
		return u.Ports
	}
	ports := slices.Clone(ex.Ports)
	for i := range ports {
		if ports[i].Direction != "" {
			continue
		}
		for j := range u.Ports {
			if ident.Same(u.Ports[j].Name, ports[i].Name) {
				ports[i] = u.Ports[j]
				break
			}
		}
	}
	return ports
}
