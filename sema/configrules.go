package sema

import (
	"regexp"
	"strings"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
)

// programRules checks what a program holds: no always procedures and no
// instances of modules or interfaces other than programs (LRM 24.3).
func (c *nameChecker) programRules(n *ast.Container) {
	if c.suppress > 0 || n.ContainerKind != ast.KindProgram {
		return
	}
	for _, d := range n.Body {
		switch v := d.(type) {
		case *ast.Always:
			c.set.Add(diag.Diagnostic{Code: diag.CodeInvalidStatement, Clause: "24.3", Severity: diag.Error, Range: v.Pos(),
				Message: "a program holds no always procedure"})
		case *ast.Instantiation:
			if def, ok := c.m.comp.Lookup(v.ModuleType); ok && def.Kind == DefModule {
				c.set.Add(diag.Diagnostic{Code: diag.CodeInvalidInstance, Clause: "24.3", Severity: diag.Error, Range: v.Pos(),
					Message: "a program instantiates programs, not the module " + v.ModuleType + ""})
			}
		}
	}
}

// configRules checks a configuration: one default clause, and a design that
// names a cell the compilation has (LRM 33.4).
func (c *nameChecker) configRules(n *ast.Config) {
	if c.suppress > 0 {
		return
	}
	defaults := 0
	for _, r := range n.Rules {
		if r.Kind == "default" {
			defaults++
			if defaults == 2 {
				c.set.Add(diag.Diagnostic{Code: diag.CodeDuplicateDeclaration, Clause: "33.4.1", Severity: diag.Error, Range: r.Pos(),
					Message: "a configuration has one default clause"})
			}
		}
	}
	for _, cell := range n.Design {
		if strings.Contains(cell, ".") {
			continue // library.cell: the library is not part of this compilation
		}
		if _, ok := c.m.comp.Lookup(cell); !ok {
			c.set.Add(diag.Diagnostic{Code: diag.CodeUnknownModule, Clause: "33.3", Severity: diag.Error, Range: n.Pos(),
				Message: "the design names " + cell + ", which is not defined"})
		}
	}
}

var edgeDescriptor = regexp.MustCompile(`^[01xXzZ][01xXzZ]$`)

// timingCheckRules checks a timing check: an edge descriptor is two different
// values of 0, 1, x and z, a limit is a constant, and a notifier is a variable
// (LRM 31.3, 31.4).
func (c *nameChecker) timingCheckRules(s *Scope, n *ast.TimingCheck) {
	if c.suppress > 0 || s == nil {
		return
	}
	add := func(clause string, at ast.Position, msg string) {
		c.set.Add(diag.Diagnostic{Code: diag.CodeInvalidExpression, Clause: clause, Severity: diag.Error, Range: at, Message: msg})
	}
	for i := range n.Args {
		for _, d := range n.Args[i].Descriptors {
			if !edgeDescriptor.MatchString(d) || d[0] == d[1] {
				add("31.5", n.Args[i].Pos(), "an edge descriptor is two different values of 0, 1, x and z, not "+d+"")
			}
		}
	}
	limit, notifier := -1, -1
	switch n.Name {
	case "$setup", "$hold", "$recovery", "$removal", "$skew", "$nochange":
		limit, notifier = 2, 3
	case "$setuphold", "$recrem":
		limit, notifier = 2, 4
	case "$period":
		limit, notifier = 1, 2
	case "$width":
		limit, notifier = 1, 3
	}
	arg := func(i int) ast.Expr {
		if i >= 0 && i < len(n.Args) {
			return n.Args[i].X
		}
		return nil
	}
	if e := arg(limit); e != nil {
		ast.Inspect(e, func(x ast.Node) bool {
			if id, ok := x.(*ast.Ident); ok {
				if sym := s.Lookup(id.Name).Symbol; sym != nil && (sym.Kind == SymVariable || sym.Kind == SymNet || sym.Kind == SymPort) {
					add("31.3", id.Pos(), "a timing check limit is a constant expression, and "+id.Name+" is not")
				}
			}
			return true
		})
	}
	if id, ok := arg(notifier).(*ast.Ident); ok {
		if sym := s.Lookup(id.Name).Symbol; sym != nil && sym.Kind == SymNet {
			add("31.6", id.Pos(), "the notifier of a timing check is a variable, and "+id.Name+" is a net")
		}
	}
}
