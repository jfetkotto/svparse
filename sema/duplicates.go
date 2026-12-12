package sema

import (
	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
)

// repeatedNames reports a name given twice in a list that declares no scope of
// its own in the model: the members of a struct or union (LRM 7.2), the ports
// of a modport (LRM 25.5), the bins of a coverpoint (LRM 19.5) and the
// productions of a randsequence (LRM 18.17).
func (c *nameChecker) repeatedNames(n ast.Node) {
	seen := map[string]bool{}
	note := func(what, name string, at ast.Position) {
		if name == "" || c.suppress > 0 {
			return
		}
		if seen[name] {
			c.set.Add(diag.Diagnostic{Code: diag.CodeDuplicateDeclaration, Severity: diag.Error, Range: at,
				Message: what + " " + name + " is already declared here"})
		}
		seen[name] = true
	}
	switch n := n.(type) {
	case *ast.Struct:
		for i := range n.Members {
			note("member", n.Members[i].Name, n.Members[i].Pos())
		}
	case *ast.Union:
		for i := range n.Members {
			note("member", n.Members[i].Name, n.Members[i].Pos())
		}
	case *ast.Modport:
		for i := range n.Ports {
			note("modport port", n.Ports[i].Name, n.Ports[i].Position)
		}
	case *ast.CoverPoint:
		for _, d := range n.Bins {
			if b, ok := d.(*ast.CoverBin); ok {
				note("bin", b.Name, b.Pos())
			}
		}
	case *ast.RandSequence:
		for i := range n.Productions {
			note("production", n.Productions[i].Name, n.Productions[i].Pos())
		}
	}
}
