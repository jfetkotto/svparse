package sema

import (
	"strconv"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
)

// specifyRules checks the module path declarations of a specify block against
// LRM 30.4: a path runs from an input or inout port to an output or inout
// port, a parallel path joins terminals of one width, a delay is a constant,
// and "ifnone" belongs to a state-dependent simple path, not an edge-sensitive
// one.
func (c *nameChecker) specifyRules(s *Scope, n *ast.Specify) {
	if c.suppress > 0 || s == nil {
		return
	}
	add := func(clause string, at ast.Position, msg string) {
		c.set.Add(diag.Diagnostic{Code: diag.CodeInvalidExpression, Clause: clause, Severity: diag.Error, Range: at, Message: msg})
	}
	portOf := func(e ast.Expr) *ast.Port {
		for {
			switch x := e.(type) {
			case *ast.Index:
				e = x.X
				continue
			case *ast.Paren:
				e = x.X
				continue
			case *ast.Ident:
				if sym := s.Lookup(x.Name).Symbol; sym != nil && sym.Kind == SymPort {
					p, _ := sym.Decl.(*ast.Port)
					if p != nil && p.Direction == "" {
						if ct, ok := s.Node.(*ast.Container); ok {
							// "input a, b": b takes the direction of a (LRM 23.2.2.3).
							dir := ast.Direction("")
							for i := range ct.Ports {
								if ct.Ports[i].Direction != "" {
									dir = ct.Ports[i].Direction
								}
								if &ct.Ports[i] == p {
									q := *p
									q.Direction = dir
									return &q
								}
							}
						}
					}
					return p
				}
			}
			return nil
		}
	}
	for _, d := range n.Items {
		p, ok := d.(*ast.PathDecl)
		if !ok {
			continue
		}
		if p.IfNone && p.Edge != "" {
			add("30.4.4.4", p.Pos(), "ifnone applies to a simple path, not an edge-sensitive one")
		}
		for _, in := range p.Inputs {
			if pt := portOf(in); pt != nil && pt.Direction != "" && pt.Direction != ast.DirInput && pt.Direction != ast.DirInout {
				add("30.4", in.Pos(), "a path source is an input or inout port")
			}
		}
		for _, out := range p.Outputs {
			if pt := portOf(out); pt != nil && pt.Direction != "" && pt.Direction != ast.DirOutput && pt.Direction != ast.DirInout {
				add("30.4", out.Pos(), "a path destination is an output or inout port")
			}
		}
		c.whereWritten(func(c *nameChecker) { c.parallelPath(s, p) })
		for _, dl := range p.Delays {
			ast.Inspect(dl, func(x ast.Node) bool {
				if id, ok := x.(*ast.Ident); ok {
					if sym := s.Lookup(id.Name).Symbol; sym != nil && (sym.Kind == SymVariable || sym.Kind == SymNet || sym.Kind == SymPort) {
						add("30.5", id.Pos(), "a path delay is a constant expression, and "+id.Name+" is not")
					}
				}
				return true
			})
		}
	}
}

// parallelPath checks that the two terminals of a parallel path have one width
// (LRM 30.4.5).
func (c *nameChecker) parallelPath(s *Scope, p *ast.PathDecl) {
	if p.Full || len(p.Inputs) != 1 || len(p.Outputs) != 1 {
		return
	}
	wi, oki := c.terminalWidth(s, p.Inputs[0])
	wo, oko := c.terminalWidth(s, p.Outputs[0])
	if oki && oko && wi != wo {
		c.set.Add(diag.Diagnostic{Code: diag.CodeInvalidExpression, Clause: "30.4.5", Severity: diag.Error, Range: p.Pos(),
			Message: "a parallel path joins terminals of one width, not " + itoaWidth(wi) + " and " + itoaWidth(wo)})
	}
}

// terminalWidth is the width of a whole port terminal; a select is not
// measured.
func (c *nameChecker) terminalWidth(s *Scope, e ast.Expr) (int, bool) {
	id, ok := e.(*ast.Ident)
	if !ok {
		return 0, false
	}
	sym := s.Lookup(id.Name).Symbol
	if sym == nil {
		return 0, false
	}
	t, ds := c.ask().TypeOf(sym)
	if t == nil || len(ds) > 0 {
		return 0, false
	}
	return Bits(t)
}

func itoaWidth(n int) string { return strconv.Itoa(n) }
