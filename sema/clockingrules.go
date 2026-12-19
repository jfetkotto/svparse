package sema

import (
	"strings"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
	"github.com/jfetkotto/svparse/v2/internal/ident"
)

// clockingRules checks the clocking blocks of a design element against LRM
// chapter 14: one default and one global clocking, a clocking event, skews
// that are not negative, output expressions that can be driven, and cycle
// delays that have a default clocking to count cycles of. The clockvars an
// expression names, and the drives of them, are checked where the name walker
// binds the expression (clockvars, clockingDrive), with its scope.
func (c *nameChecker) clockingRules(n *ast.Container) {
	if c.suppress > 0 {
		return
	}
	s, ok := c.m.ScopeOf(n)
	if !ok || s == nil {
		return
	}
	add := func(clause string, at ast.Position, msg string) {
		c.set.Add(diag.Diagnostic{Code: diag.CodeInvalidType, Clause: clause, Severity: diag.Error, Range: at, Message: msg})
	}
	defaults, disables, globals := 0, 0, 0
	for _, d := range n.Body {
		switch k := d.(type) {
		case *ast.Clocking:
			if k.Default {
				defaults++
				if defaults > 1 {
					add("14.12", k.Pos(), "a scope has one default clocking")
				}
			}
			if k.Global {
				globals++
				if globals > 1 {
					add("14.14", k.Pos(), "a scope has one global clocking")
				}
			}
			if k.Event == nil {
				add("14.3", k.Pos(), "a clocking block has a clocking event")
			}
			for i := range k.Items {
				it := &k.Items[i]
				for _, skew := range []string{it.InputSkew, it.OutputSkew} {
					if strings.HasPrefix(skew, "#-") || strings.HasPrefix(skew, "#(-") {
						add("14.4", it.Pos(), "a clocking skew is not negative")
					}
				}
				if strings.Contains(it.Direction, "output") || it.Direction == "inout" {
					for _, sg := range it.Signals {
						if sg.Expr != nil && !isLvalueExpr(sg.Expr) {
							add("14.5", sg.Pos(), "the expression of an output clockvar can be driven")
						}
					}
				}
			}
		case *ast.DefaultClocking:
			defaults++
			if defaults > 1 {
				add("14.12", k.Pos(), "a scope has one default clocking")
			}
			if sym := s.Lookup(k.Name).Symbol; sym == nil || sym.Kind != SymClocking {
				add("14.12", k.Pos(), "default clocking names "+k.Name+", which is not a clocking block")
			}
		case *ast.DefaultDisable:
			disables++
			if disables > 1 {
				add("16.15", k.Pos(), "a scope has one default disable iff")
			}
		case *ast.Modport:
			for _, o := range k.Others {
				if o.Kind == "clocking" {
					if sym := s.Lookup(o.Name).Symbol; sym == nil || sym.Kind != SymClocking {
						add("14.9", o.Pos(), "modport "+k.Name+" names "+o.Name+", which is not a clocking block")
					}
				}
			}
		}
	}
	if defaults == 0 {
		c.cycleDelays(n, add)
	}
}

// clockvarDirection is the direction clocking block k declares its clockvar
// name with, and whether it declares one.
func clockvarDirection(k *ast.Clocking, name string) (string, bool) {
	for i := range k.Items {
		for _, sg := range k.Items[i].Signals {
			if ident.Same(sg.Name, name) {
				return k.Items[i].Direction, true
			}
		}
	}
	return "", false
}

func (c *nameChecker) clockingErr(clause string, at ast.Position, msg string) {
	c.set.Add(diag.Diagnostic{Code: diag.CodeInvalidType, Clause: clause, Severity: diag.Error, Range: at, Message: msg})
}

// hasClocking reports whether the design declares a clocking block, worked out
// once per check: without one no "cb.x" can name a clockvar, and the
// expressions need not be looked into for them.
func (c *nameChecker) hasClocking() bool {
	if c.clockingSeen == 0 {
		c.findClocking()
	}
	return c.clockingSeen == 2
}

func (c *nameChecker) findClocking() {
	c.clockingSeen = 1
	for _, s := range c.m.nodes {
		if s.Kind != ScopeClocking {
			continue
		}
		c.clockingSeen = 2
		if k, ok := s.Node.(*ast.Clocking); ok && k.Name != "" {
			if c.clockingNames == nil {
				c.clockingNames = map[string]bool{}
			}
			c.clockingNames[canonName(k.Name)] = true
		}
	}
}

// cycleDelays reports "##n" in a procedural statement of a scope that has no
// default clocking (LRM 14.11).
func (c *nameChecker) cycleDelays(n *ast.Container, add func(clause string, at ast.Position, msg string)) {
	for sc, ok := c.m.ScopeOf(n); ok && sc != nil; sc = sc.Parent {
		if hasDefaultClocking(sc.Node) {
			return
		}
	}
	ast.Inspect(n, func(x ast.Node) bool {
		if t, ok := x.(*ast.TimingControl); ok && t.CycleDelay {
			add("14.11", t.Pos(), "a cycle delay needs a default clocking")
		}
		return true
	})
}
