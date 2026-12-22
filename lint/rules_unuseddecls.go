package lint

import (
	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
	"github.com/jfetkotto/svparse/v2/internal/ident"
	"github.com/jfetkotto/svparse/v2/sema"
)

func init() {
	Register(Rule{
		Name:     "unused-def",
		Clause:   "23.3",
		Doc:      "a module, interface or program that nothing instantiates and that is not a top of the design",
		Severity: diag.Info,
		Check:    checkUnusedDefs,
	})
	Register(Rule{
		Name:            "unused-typedef",
		Clause:          "6.18",
		Doc:             "a typedef in a module, interface, program or subroutine that nothing names",
		Severity:        diag.Info,
		Check:           checkUnusedTypedefs,
		GroupExpansions: true,
	})
	Register(Rule{
		Name:     "unused-package-parameter",
		Clause:   "26.2",
		Doc:      "a parameter or localparam of a package that nothing in the design references",
		Severity: diag.Info,
		Check:    checkUnusedPackageParams,
	})
	Register(Rule{
		Name:     "unused-wildcard-import",
		Clause:   "26.3",
		Doc:      "an \"import pkg::*\" through which no name is found",
		Severity: diag.Info,
		Check:    checkUnusedWildcardImports,
	})
}

// checkUnusedDefs reports a definition never instantiated, in the elaborated
// design or anywhere else in the source, that is not one of the design's tops:
// as slang's unused-def, an instance in a generate branch not taken counts.
// With no design, or with the tops found as those nothing instantiates, there
// is nothing to report.
func checkUnusedDefs(c *Context) {
	if c.Design == nil {
		return
	}
	tops := map[*sema.Definition]bool{}
	for _, t := range c.Design.Tops {
		tops[t.Def] = true
	}
	for _, def := range c.Comp.Tops() {
		if tops[def] || def.Decl == nil || deliberatelyUnused.MatchString(def.Name) || !c.InScope(def.Decl.Pos().File) {
			continue
		}
		switch def.Kind {
		case sema.DefModule, sema.DefInterface, sema.DefProgram:
			c.Report(def.Pos(), "%s %q is never instantiated", defKindName(def.Kind), def.Name)
		}
	}
}

func defKindName(k sema.DefKind) string {
	switch k {
	case sema.DefInterface:
		return "interface"
	case sema.DefProgram:
		return "program"
	}
	return "module"
}

// eachDesignScope calls f for the scope of every module, interface and
// program in the files linted that slang would look into (see
// buildElaboratedUsage), and for every scope inside one.
func eachDesignScope(c *Context, f func(s *sema.Scope)) {
	checked := c.checkedDefinitions()
	var visit func(s *sema.Scope, depth int)
	visit = func(s *sema.Scope, depth int) {
		if depth > 64 || c.Cancelled() {
			return
		}
		f(s)
		for _, sym := range s.Symbols() {
			if sym.Child != nil && sym.Child != s {
				visit(sym.Child, depth+1)
			}
		}
	}
	for _, def := range c.Comp.Definitions() {
		switch def.Kind {
		case sema.DefModule, sema.DefInterface, sema.DefProgram:
		default:
			continue
		}
		if def.Decl != nil && !c.InScope(def.Decl.Pos().File) || checked != nil && !checked[def.Name] {
			continue
		}
		if s, ok := c.Model.DefinitionScope(def); ok && s.Def == def {
			visit(s, 0)
		}
	}
}

// checkUnusedTypedefs reports a typedef that no data type, cast or type
// operand names. As slang does, only typedefs inside a module, interface or
// program are looked at: one in a package or $unit is for whoever imports it.
// An enum typedef one of whose members is used is used too, as slang counts
// it: "typedef enum {IDLE, RUN} state_t;" read only as "st == IDLE" is the
// common way to name states.
func checkUnusedTypedefs(c *Context) {
	u := c.Usage()
	eachDesignScope(c, func(s *sema.Scope) {
		var usedEnums map[ast.Node]bool
		for _, sym := range s.Symbols() {
			if sym.Kind != sema.SymTypedef || deliberatelyUnused.MatchString(sym.Name) || u.Read(sym) {
				continue
			}
			if td, ok := sym.Decl.(*ast.Typedef); ok && td.Underlying != nil {
				if _, isEnum := td.Underlying.(*ast.Enum); isEnum {
					if usedEnums == nil {
						usedEnums = map[ast.Node]bool{}
						for _, m := range s.Symbols() {
							if m.Kind == sema.SymEnumMember && m.Owner != nil && u.Read(m) {
								usedEnums[m.Owner] = true
							}
						}
					}
					if usedEnums[td.Underlying] {
						continue
					}
				}
			}
			c.Report(sym.Pos(), "typedef %q is never used", sym.Name)
		}
	})
}

// checkedDefinitions names the definitions slang looks into (see
// checkedDefinitions in usage.go), nil for all.
func (c *Context) checkedDefinitions() map[string]bool {
	c.sh.checkedMu.Lock()
	defer c.sh.checkedMu.Unlock()
	if !c.sh.checkedDone {
		c.sh.checked, c.sh.checkedDone = checkedDefinitions(c.Comp, c.Design), true
	}
	return c.sh.checked
}

// packageUsage is the usage of the whole design, whatever files are linted,
// counting only the modules, interfaces and programs it elaborates: what a
// package declares is used from anywhere, and slang counts only what is
// elaborated.
func (c *Context) packageUsage() *Usage {
	c.sh.packageMu.Lock()
	defer c.sh.packageMu.Unlock()
	if c.sh.packageUsage == nil {
		c.sh.packageUsage = buildElaboratedUsage(c.Comp, c.Model, c.Design)
	}
	return c.sh.packageUsage
}

// checkUnusedPackageParams reports a parameter or localparam of a package
// that nothing elaborated references, through an import or "pkg::name".
func checkUnusedPackageParams(c *Context) {
	var u *Usage
	for _, def := range c.Comp.Definitions() {
		if def.Kind != sema.DefPackage || def.Decl == nil || !c.InScope(def.Decl.Pos().File) {
			continue
		}
		s, ok := c.Model.DefinitionScope(def)
		if !ok {
			continue
		}
		for _, sym := range s.Symbols() {
			if sym.Kind != sema.SymParameter || deliberatelyUnused.MatchString(sym.Name) {
				continue
			}
			if u == nil {
				u = c.packageUsage()
			}
			if !u.Read(sym) {
				c.Report(sym.Pos(), "package parameter %q is never used", sym.Name)
			}
		}
	}
}

// checkUnusedWildcardImports reports an "import pkg::*" no name is found
// through. A name found through pkg from a scope counts for the nearest
// enclosing scope, that scope included, with a wildcard import of pkg: the
// one the lookup went through (LRM 26.3). As for package parameters, only
// what slang looks into counts, and only imports there are reported.
func checkUnusedWildcardImports(c *Context) {
	u := c.packageUsage()
	type imp struct {
		scope *sema.Scope
		pkg   string
	}
	var order []imp
	at := map[imp]*ast.Import{}
	for _, f := range c.Files() {
		us, _ := c.Model.UnitScope(f.Path)
		ast.Walk(&importWalker{c: c, scope: us, checked: u.checked, found: func(s *sema.Scope, n *ast.Import) {
			k := imp{s, ident.Canon(n.Package)} // either spelling is one import (LRM 5.6.1)
			if _, dup := at[k]; !dup {
				at[k] = n
				order = append(order, k)
			}
		}}, f)
	}
	if len(order) == 0 {
		return
	}
	used := map[imp]bool{}
	for ref := range u.via {
		for s, n := ref.scope, 0; s != nil && n < 10000; s, n = s.Parent, n+1 {
			if k := (imp{s, ident.Canon(ref.pkg)}); at[k] != nil {
				used[k] = true
				break
			}
		}
	}
	for _, k := range order {
		if !used[k] && !deliberatelyUnused.MatchString(at[k].Package) {
			c.Report(at[k].Pos(), "nothing is used through the wildcard import of %q", at[k].Package)
		}
	}
}

// importWalker finds the wildcard imports and the scope each is in.
type importWalker struct {
	c       *Context
	scope   *sema.Scope
	checked map[string]bool
	found   func(s *sema.Scope, n *ast.Import)
}

func (w *importWalker) Visit(n ast.Node) ast.Visitor {
	if n == nil || w.c.Cancelled() {
		return nil
	}
	if ct, ok := n.(*ast.Container); ok && w.checked != nil && !w.checked[ct.Name] {
		return nil
	}
	if imp, ok := n.(*ast.Import); ok && imp.Member == "*" && w.scope != nil {
		w.found(w.scope, imp)
	}
	if s, ok := w.c.Model.ScopeOf(n); ok {
		return &importWalker{c: w.c, scope: s, checked: w.checked, found: w.found}
	}
	return w
}
