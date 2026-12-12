package sema

import (
	"strings"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
)

// clockingRules checks the clocking blocks of a design element against LRM
// chapter 14: one default and one global clocking, a clocking event, skews
// that are not negative, output expressions that can be driven, drives that
// are nonblocking and go to output clockvars, and cycle delays that have a
// default clocking to count cycles of.
func (c *nameChecker) clockingRules(n *ast.Container) {
	if c.suppress > 0 {
		return
	}
	s, ok := c.m.ScopeOf(n)
	if !ok || s == nil {
		return
	}
	add := func(at ast.Position, msg string) {
		c.set.Add(diag.Diagnostic{Code: diag.CodeInvalidType, Severity: diag.Error, Range: at, Message: msg})
	}
	defaults, disables, globals := 0, 0, 0
	clockings := map[string]*ast.Clocking{}
	for _, d := range n.Body {
		switch k := d.(type) {
		case *ast.Clocking:
			if k.Name != "" {
				clockings[k.Name] = k
			}
			if k.Default {
				defaults++
				if defaults > 1 {
					add(k.Pos(), "a scope has one default clocking (LRM 14.12)")
				}
			}
			if k.Global {
				globals++
				if globals > 1 {
					add(k.Pos(), "a scope has one global clocking (LRM 14.14)")
				}
			}
			if k.Event == nil {
				add(k.Pos(), "a clocking block has a clocking event (LRM 14.3)")
			}
			for i := range k.Items {
				it := &k.Items[i]
				for _, skew := range []string{it.InputSkew, it.OutputSkew} {
					if strings.HasPrefix(skew, "#-") || strings.HasPrefix(skew, "#(-") {
						add(it.Pos(), "a clocking skew is not negative (LRM 14.4)")
					}
				}
				if strings.Contains(it.Direction, "output") || it.Direction == "inout" {
					for _, sg := range it.Signals {
						if sg.Expr != nil && !isLvalueExpr(sg.Expr) {
							add(sg.Pos(), "the expression of an output clockvar can be driven (LRM 14.5)")
						}
					}
				}
			}
		case *ast.DefaultClocking:
			defaults++
			if defaults > 1 {
				add(k.Pos(), "a scope has one default clocking (LRM 14.12)")
			}
			if sym := s.Lookup(k.Name).Symbol; sym == nil || sym.Kind != SymClocking {
				add(k.Pos(), "default clocking names "+k.Name+", which is not a clocking block (LRM 14.12)")
			}
		case *ast.DefaultDisable:
			disables++
			if disables > 1 {
				add(k.Pos(), "a scope has one default disable iff (LRM 16.15)")
			}
		case *ast.Modport:
			for _, o := range k.Others {
				if o.Kind == "clocking" {
					if sym := s.Lookup(o.Name).Symbol; sym == nil || sym.Kind != SymClocking {
						add(o.Pos(), "modport "+k.Name+" names "+o.Name+", which is not a clocking block (LRM 14.9)")
					}
				}
			}
		}
	}
	if len(clockings) == 0 && defaults == 0 {
		// Only cycle delays can be wrong without a clocking block.
		c.cycleDelays(n, add)
		return
	}
	cb := func(e ast.Expr) (*ast.Clocking, string) {
		m, ok := unparen(e).(*ast.MemberSelect)
		if !ok {
			return nil, ""
		}
		id, ok := m.X.(*ast.Ident)
		if !ok {
			return nil, ""
		}
		return clockings[id.Name], m.Member
	}
	direction := func(k *ast.Clocking, name string) (string, bool) {
		for i := range k.Items {
			for _, sg := range k.Items[i].Signals {
				if sg.Name == name {
					return k.Items[i].Direction, true
				}
			}
		}
		return "", false
	}
	ast.Inspect(n, func(x ast.Node) bool {
		switch v := x.(type) {
		case *ast.MemberSelect:
			if k, member := cb(v); k != nil {
				if _, found := direction(k, member); !found && !hasDefaultItem(k, member) {
					add(v.Pos(), "clocking block "+k.Name+" has no signal "+member+" (LRM 14.7)")
				}
			}
		case *ast.Assign:
			if k, member := cb(v.LHS); k != nil {
				dir, found := direction(k, member)
				switch {
				case !found:
				case v.Op != "<=":
					add(v.LHS.Pos(), "a clocking drive is a nonblocking assignment (LRM 14.16)")
				case dir == "input":
					add(v.LHS.Pos(), "clockvar "+member+" is an input and cannot be driven (LRM 14.16)")
				}
			}
		case *ast.ContinuousAssign:
			for i := range v.Assigns {
				if k, _ := cb(v.Assigns[i].LHS); k != nil {
					add(v.Assigns[i].LHS.Pos(), "a clocking drive is a procedural nonblocking assignment, not a continuous one (LRM 14.16)")
				}
			}
			return false
		}
		return true
	})
	if defaults == 0 {
		c.cycleDelays(n, add)
	}
}

func hasDefaultItem(k *ast.Clocking, name string) bool { return false }

// cycleDelays reports "##n" in a procedural statement of a scope that has no
// default clocking (LRM 14.11).
func (c *nameChecker) cycleDelays(n *ast.Container, add func(ast.Position, string)) {
	for sc, ok := c.m.ScopeOf(n); ok && sc != nil; sc = sc.Parent {
		if hasDefaultClocking(sc.Node) {
			return
		}
	}
	ast.Inspect(n, func(x ast.Node) bool {
		if t, ok := x.(*ast.TimingControl); ok && t.CycleDelay {
			add(t.Pos(), "a cycle delay needs a default clocking (LRM 14.11)")
		}
		return true
	})
}
