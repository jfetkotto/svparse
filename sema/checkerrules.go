package sema

import (
	"strconv"
	"strings"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
	"github.com/jfetkotto/svparse/v2/internal/ident"
)

// checkerRules checks a checker declaration against LRM chapter 17: its ports
// are inputs or outputs, it holds no nets, tasks or module instances, does not
// instantiate itself, uses $inferred_clock only as a whole default value, and
// assigns its variables in always_ff by nonblocking assignment.
func (c *nameChecker) checkerRules(n *ast.Checker) {
	if c.suppress > 0 {
		return
	}
	add := func(clause string, at ast.Position, msg string) {
		c.set.Add(diag.Diagnostic{Code: diag.CodeInvalidType, Clause: clause, Severity: diag.Error, Range: at, Message: msg})
	}
	for i := range n.Ports {
		p := &n.Ports[i]
		if p.Direction == ast.DirInout || p.Direction == ast.DirRef {
			add("17.2", p.Pos(), "a checker port is an input or an output, not "+string(p.Direction)+"")
		}
		if p.DefaultExpr != nil {
			if id, ok := p.DefaultExpr.(*ast.Ident); !ok || id.Name != "$inferred_clock" && id.Name != "$inferred_disable" {
				found := false
				ast.Inspect(p.DefaultExpr, func(x ast.Node) bool {
					if id, ok := x.(*ast.Ident); ok && strings.HasPrefix(id.Name, "$inferred_") {
						found = true
					}
					return !found
				})
				if found {
					add("17.4", p.DefaultExpr.Pos(), "$inferred_clock is only the whole default value of a port")
				}
			}
		}
	}
	// The name walker skips checker scopes, but continuous assignments in
	// checkers and their generate items (LRM A.1.8, footnote 6) still need
	// the strength check of LRM 10.3.4, which needs no name resolution.
	ast.Inspect(n, func(x ast.Node) bool {
		switch v := x.(type) {
		case *ast.Checker, *ast.GenerateRegion, *ast.GenerateBlock,
			*ast.GenerateIf, *ast.GenerateFor, *ast.GenerateCase, *ast.GenerateCaseItem:
			return true
		case *ast.ContinuousAssign:
			c.driveStrength(v.Pos(), v.DriveStrength, "A.2.2.2")
		}
		return false
	})
	vars := map[string]bool{}
	for _, d := range n.Body {
		switch v := d.(type) {
		case *ast.Variable:
			if v.NetType != "" || builtinNets[v.Type.Name] {
				add("17.2", v.Pos(), "a checker declares no nets")
			} else {
				vars[canonName(v.Name)] = true
			}
		case *ast.Task:
			add("17.2", v.Pos(), "a checker declares no tasks")
		case *ast.Instantiation:
			if !c.m.comp.index().checkers[key(v.ModuleType)] {
				add("17.2", v.Pos(), "a checker instantiates checkers, not "+v.ModuleType+"")
			} else if ident.Same(v.ModuleType, n.Name) {
				add("17.3", v.Pos(), "checker "+n.Name+" instantiates itself")
			}
		case *ast.Always:
			if v.Kind != "always_ff" {
				continue
			}
			ast.Inspect(v.Body, func(x ast.Node) bool {
				if a, ok := x.(*ast.Assign); ok && a.Op == "=" {
					if id, ok := a.LHS.(*ast.Ident); ok && vars[canonName(id.Name)] {
						add("17.7.1", a.Pos(), "a checker variable is assigned by nonblocking assignment in always_ff")
					}
				}
				return true
			})
		}
	}
}

// checkerInstance checks an instance of a checker against its ports: no more
// connections than ports, only ports it has, and a variable for an output
// (LRM 17.3).
func (c *nameChecker) checkerInstance(n *ast.Instantiation) {
	if c.suppress > 0 {
		return
	}
	ck := c.m.comp.index().checkerDecls[key(n.ModuleType)]
	if ck == nil {
		return
	}
	add := func(clause string, at ast.Position, msg string) {
		c.set.Add(diag.Diagnostic{Code: diag.CodeInvalidInstance, Clause: clause, Severity: diag.Error, Range: at, Message: msg})
	}
	for i := range n.Instances {
		in := &n.Instances[i]
		positional := 0
		for j := range in.Connections {
			cn := &in.Connections[j]
			var port *ast.Arg
			switch {
			case cn.Wildcard:
				continue
			case cn.Name == "":
				if positional < len(ck.Ports) {
					port = &ck.Ports[positional]
				} else {
					add("17.3", cn.Pos(), "checker "+n.ModuleType+" has "+strconv.Itoa(len(ck.Ports))+" ports, not "+strconv.Itoa(positional+1))
				}
				positional++
			default:
				for k := range ck.Ports {
					if ident.Same(ck.Ports[k].Name, cn.Name) {
						port = &ck.Ports[k]
					}
				}
				if port == nil {
					add("17.3", cn.Pos(), "checker "+n.ModuleType+" has no port "+cn.Name)
				}
			}
			if port != nil && port.Direction == ast.DirOutput && cn.ConnExpr != nil && !isLvalueExpr(cn.ConnExpr) {
				add("17.3", cn.Pos(), "output port "+port.Name+" of checker "+n.ModuleType+" takes a variable")
			}
		}
	}
}
