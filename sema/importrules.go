package sema

import (
	"fmt"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
)

// importRules checks an import: the package exists, an explicit import names
// something it declares, and no two explicit imports, or an import and a local
// declaration, give one name two meanings (LRM 26.3).
func (c *nameChecker) importRules(s *Scope, n *ast.Import) {
	if c.suppress > 0 || s == nil || n.Package == "" {
		return
	}
	add := func(clause string, at ast.Position, msg string) {
		c.set.Add(diag.Diagnostic{Code: diag.CodeUndeclared, Clause: clause, Severity: diag.Error, Range: at, Message: msg})
	}
	def, ok := c.m.comp.Package(n.Package)
	if n.Package == "std" && !ok {
		return // the built-in package (LRM 26.7)
	}
	if !ok {
		add("26.3", n.Pos(), "package "+n.Package+" is not defined")
		return
	}
	if n.Member == "*" || n.Member == "" {
		return
	}
	if ps, ok := c.m.DefinitionScope(def); ok && ps.Lookup(n.Member).Symbol == nil {
		add("26.3", n.Pos(), "package "+n.Package+" declares no "+n.Member+"")
		return
	}
	if sym, ok := s.Own(n.Member); ok && sym != nil {
		add("26.3", n.Pos(), "import of "+n.Package+"::"+n.Member+" conflicts with the declaration of "+n.Member+" in this scope")
	}
	if c.imports == nil {
		c.imports = map[*Scope]map[string]string{}
	}
	if c.imports[s] == nil {
		c.imports[s] = map[string]string{}
	}
	if prev, dup := c.imports[s][canonName(n.Member)]; dup && !sameName(prev, n.Package) {
		add("26.3", n.Pos(), n.Member+" is imported from both "+prev+" and "+n.Package+"")
	}
	c.imports[s][canonName(n.Member)] = n.Package
}

// exportRules checks "export pkg::name": the package exists and its name was
// imported into this package (LRM 26.6).
func (c *nameChecker) exportRules(s *Scope, n *ast.Export) {
	if c.suppress > 0 || s == nil || n.Package == "" || n.Package == "*" {
		return
	}
	add := func(clause string, msg string) {
		c.set.Add(diag.Diagnostic{Code: diag.CodeUndeclared, Clause: clause, Severity: diag.Error, Range: n.Pos(), Message: msg})
	}
	if _, ok := c.m.comp.Package(n.Package); !ok && n.Package != "std" {
		add("26.6", "package "+n.Package+" is not defined")
		return
	}
	if n.Member == "*" || n.Member == "" {
		return
	}
	if sameName(s.explicit[key(n.Member)], n.Package) {
		return
	}
	for _, w := range s.wildcards {
		if sameName(w, n.Package) {
			return
		}
	}
	add("26.6", "export of "+n.Package+"::"+n.Member+", which this package does not import")
}

// packageRules checks what a package may hold (LRM 26.2): nets, but none
// with an implicit continuous assignment, since a package has no processes;
// and no hierarchical references into the design.
func (c *checker) packageRules(s *Scope, n *ast.Package) {
	if s == nil {
		return
	}
	for _, d := range n.Body {
		v, ok := d.(*ast.Variable)
		if !ok {
			continue
		}
		if (v.NetType != "" || builtinNets[v.Type.Name]) && v.InitialExpr != nil {
			c.errorf(diag.CodeInvalidType, "26.2", v.InitialExpr.Pos(), "net %q in a package cannot have an implicit continuous assignment", v.Name)
		}
		if m, ok := unparen(v.InitialExpr).(*ast.MemberSelect); ok {
			if id, ok := m.X.(*ast.Ident); ok && s.Lookup(id.Name).Symbol == nil {
				if _, isDef := c.m.comp.Lookup(id.Name); isDef {
					c.errorf(diag.CodeInvalidExpression, "26.2", m.Pos(), "a package cannot refer to %q in the design hierarchy", id.Name)
				}
			}
		}
	}
}

// modportRules checks that each name a modport lists is declared in its
// interface, and that an exported subroutine is defined and an imported one
// declared there (LRM 25.5, 25.7).
func (c *nameChecker) modportRules(s *Scope, n *ast.Modport) {
	if c.suppress > 0 || s == nil {
		return
	}
	add := func(clause string, at ast.Position, msg string) {
		c.set.Add(diag.Diagnostic{Code: diag.CodeUndeclared, Clause: clause, Severity: diag.Error, Range: at, Message: msg})
	}
	for _, p := range n.Ports {
		if s.Lookup(p.Name).Symbol == nil {
			add("25.5", p.Pos(), "modport "+n.Name+" lists "+p.Name+", which the interface does not declare")
		}
	}
	for i := range n.Others {
		o := &n.Others[i]
		switch o.Kind {
		case "import", "export":
			if o.Name == "" {
				continue
			}
			if sym := s.Lookup(o.Name).Symbol; sym == nil {
				add("25.7", o.Pos(), "modport "+n.Name+" "+o.Kind+"s "+o.Name+", which is not declared")
			}
		case "clocking":
			if sym := s.Lookup(o.Name).Symbol; sym == nil {
				add("25.5", o.Pos(), "modport "+n.Name+" names clocking block "+o.Name+", which is not declared")
			}
		}
	}
}

// writtenBefore reports whether a is written before b in the same file. Positions in
// different files, or written by a macro, are not ordered here.
func writtenBefore(a, b ast.Position) bool {
	if a.Expansion != nil || b.Expansion != nil || a.File != b.File {
		return false
	}
	return a.Line < b.Line || a.Line == b.Line && a.Character < b.Character
}

// wildcardImports lists the "import pkg::*" of the design element or package
// sc opens whose package supplies name, with the symbol each gives.
func (c *nameChecker) wildcardImports(sc *Scope, name string) ([]*ast.Import, []*Symbol) {
	if len(sc.wildcards) == 0 {
		return nil, nil
	}
	// The scope's wildcard imports are listed once: each name read through
	// one looked through every item of the scope.
	all, ok := c.wildcardList[sc]
	if !ok {
		for _, d := range scopeBody(sc) {
			if imp, ok := d.(*ast.Import); ok && imp.Member == "*" {
				all = append(all, imp)
			}
		}
		if c.wildcardList == nil {
			c.wildcardList = map[*Scope][]*ast.Import{}
		}
		c.wildcardList[sc] = all
	}
	var imps []*ast.Import
	var syms []*Symbol
	for _, imp := range all {
		if sym, ok := c.m.packageMember(imp.Package, name, nil); ok {
			imps = append(imps, imp)
			syms = append(syms, sym)
		}
	}
	return imps, syms
}

// importedAfterUse reports name, written at the position at, when it resolves through a wildcard import
// written after the reference: a wildcard import makes a name potentially
// visible only from the import on (LRM 26.3), so the reference finds nothing
// there. When an enclosing scope declares the name the reference is legal (it
// means that one), and nothing is reported.
func (c *nameChecker) importedAfterUse(s *Scope, name string, at ast.Position, res Result) {
	if res.Symbol == nil || res.Via == "" || c.suppress > 0 {
		return
	}
	k := key(name)
	for sc := s; sc != nil; sc = sc.Parent {
		if _, own := sc.syms[k]; own {
			return
		}
		if _, ok := sc.explicit[k]; ok || sc.Kind == ScopeUnit {
			return // the unit orders its imports itself (lookupIn)
		}
		imps, syms := c.wildcardImports(sc, name)
		if len(imps) == 0 {
			continue
		}
		for i, imp := range imps {
			if syms[i] == res.Symbol && !writtenBefore(at, imp.Pos()) {
				return // an import at or before the reference supplies it
			}
		}
		if sc.Parent != nil && sc.Parent.Lookup(name).Symbol != nil {
			return
		}
		c.set.Add(diag.Diagnostic{Code: diag.CodeUndeclared, Clause: "26.3", Severity: diag.Error, Range: at,
			Message: fmt.Sprintf("%q is used before the import of %s::* that supplies it", name, res.Via)})
		return
	}
}

// declaredAfterImportUse handles a reference to name at the position at, and
// sym, a declaration of it below the reference in the same scope, when a
// wildcard import above the reference supplies the name. The reference finds
// no local declaration yet, so it binds to the package's item and makes it
// locally visible; the later declaration of the name is then illegal (LRM
// 26.3). It reports that and returns true.
func (c *nameChecker) declaredAfterImportUse(name string, at ast.Position, sym *Symbol) bool {
	sc := sym.Scope
	if sc == nil || sym.Decl == nil {
		return false
	}
	for i, pkg := range sc.wildcards {
		if i >= len(sc.wildcardPos) || !c.above(sc.wildcardPos[i], at) {
			continue
		}
		if _, ok := c.m.packageMember(pkg, name, nil); ok {
			c.set.Add(diag.Diagnostic{Code: diag.CodeDuplicateDeclaration, Clause: "26.3", Severity: diag.Error, Range: sym.Decl.Pos(),
				Message: fmt.Sprintf("%q is declared after a reference made %s::%s visible here", name, pkg, name)})
			return true
		}
	}
	return false
}

// above reports whether a is written before b, in the same file or in an earlier
// one of the compilation unit (LRM 3.12.1).
func (c *nameChecker) above(a, b ast.Position) bool {
	if a.File == b.File {
		return writtenBefore(a, b)
	}
	i, ok := c.fileOrder[a.File]
	j, known := c.fileOrder[b.File]
	return ok && known && i < j && a.Expansion == nil && b.Expansion == nil
}

// typeRef is the declaration a type name written at the position at in s
// refers to (see LookupAt). A typedef below the reference that a wildcard
// import of the same scope was found in place of is illegal: the reference
// made the package's type locally visible first (LRM 26.3).
func (c *nameChecker) typeRef(s *Scope, name string, at ast.Position) Result {
	res, skipped := s.lookupAt(name, at)
	if skipped != nil && res.Symbol != nil && res.Via != "" && c.suppress == 0 {
		c.declaredAfterImportUse(name, at, skipped)
	}
	return res
}
