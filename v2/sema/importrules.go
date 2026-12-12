package sema

import (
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
	add := func(at ast.Position, msg string) {
		c.set.Add(diag.Diagnostic{Code: diag.CodeUndeclared, Severity: diag.Error, Range: at, Message: msg})
	}
	def, ok := c.m.comp.Package(n.Package)
	if n.Package == "std" && !ok {
		return // the built-in package (LRM 26.7)
	}
	if !ok {
		add(n.Pos(), "package "+n.Package+" is not defined (LRM 26.3)")
		return
	}
	if n.Member == "*" || n.Member == "" {
		return
	}
	if ps, ok := c.m.DefinitionScope(def); ok && ps.Lookup(n.Member).Symbol == nil {
		add(n.Pos(), "package "+n.Package+" declares no "+n.Member+" (LRM 26.3)")
		return
	}
	if sym, ok := s.Own(n.Member); ok && sym != nil {
		add(n.Pos(), "import of "+n.Package+"::"+n.Member+" conflicts with the declaration of "+n.Member+" in this scope (LRM 26.3)")
	}
	if c.imports == nil {
		c.imports = map[*Scope]map[string]string{}
	}
	if c.imports[s] == nil {
		c.imports[s] = map[string]string{}
	}
	if prev, dup := c.imports[s][n.Member]; dup && prev != n.Package {
		add(n.Pos(), n.Member+" is imported from both "+prev+" and "+n.Package+" (LRM 26.3)")
	}
	c.imports[s][n.Member] = n.Package
}

// exportRules checks "export pkg::name": the package exists and its name was
// imported into this package (LRM 26.6).
func (c *nameChecker) exportRules(s *Scope, n *ast.Export) {
	if c.suppress > 0 || s == nil || n.Package == "" || n.Package == "*" {
		return
	}
	add := func(msg string) {
		c.set.Add(diag.Diagnostic{Code: diag.CodeUndeclared, Severity: diag.Error, Range: n.Pos(), Message: msg})
	}
	if _, ok := c.m.comp.Package(n.Package); !ok && n.Package != "std" {
		add("package " + n.Package + " is not defined (LRM 26.6)")
		return
	}
	if n.Member == "*" || n.Member == "" {
		return
	}
	if s.explicit[n.Member] == n.Package {
		return
	}
	for _, w := range s.wildcards {
		if w == n.Package {
			return
		}
	}
	add("export of " + n.Package + "::" + n.Member + ", which this package does not import (LRM 26.6)")
}

// packageRules checks what a package may hold: no nets and no hierarchical
// references into the design (LRM 26.2).
func (c *checker) packageRules(s *Scope, n *ast.Package) {
	if s == nil {
		return
	}
	for _, d := range n.Body {
		v, ok := d.(*ast.Variable)
		if !ok {
			continue
		}
		if v.NetType != "" || builtinNets[v.Type.Name] {
			c.errorf(diag.CodeInvalidType, v.Pos(), "a package declares no nets: %q is a net (LRM 26.2)", v.Name)
		}
		if m, ok := unparen(v.InitialExpr).(*ast.MemberSelect); ok {
			if id, ok := m.X.(*ast.Ident); ok && s.Lookup(id.Name).Symbol == nil {
				if _, isDef := c.m.comp.Lookup(id.Name); isDef {
					c.errorf(diag.CodeInvalidExpression, m.Pos(), "a package cannot refer to %q in the design hierarchy (LRM 26.2)", id.Name)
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
	add := func(at ast.Position, msg string) {
		c.set.Add(diag.Diagnostic{Code: diag.CodeUndeclared, Severity: diag.Error, Range: at, Message: msg})
	}
	for _, p := range n.Ports {
		if s.Lookup(p.Name).Symbol == nil {
			add(p.Pos(), "modport "+n.Name+" lists "+p.Name+", which the interface does not declare (LRM 25.5)")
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
				add(o.Pos(), "modport "+n.Name+" "+o.Kind+"s "+o.Name+", which is not declared (LRM 25.7)")
			}
		case "clocking":
			if sym := s.Lookup(o.Name).Symbol; sym == nil {
				add(o.Pos(), "modport "+n.Name+" names clocking block "+o.Name+", which is not declared (LRM 25.5)")
			}
		}
	}
}
