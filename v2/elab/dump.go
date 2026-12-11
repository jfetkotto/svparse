package elab

import (
	"fmt"
	"sort"
	"strings"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
	"github.com/jfetkotto/svparse/v2/sema"
)

// Dump writes out everything a consumer of the elaborated design can
// read: for every node its place in the tree, definition, scope, parameters
// with their values, the environment's parameters, genvars and types, port
// bindings (what each port connects to, its types, interface bindings by path),
// implicit nets and declaration, then the node count and the diagnostics. Two
// elaborations are the same design when their dumps are equal; this is the
// yardstick for any change to how the hierarchy is built, and a stable text form
// to compare designs or keep as a golden file. The format is for people and tests:
// it may gain lines, so compare whole dumps and do not parse them.
func Dump(d *Design, ds []diag.Diagnostic) string {
	var sb strings.Builder
	w := func(depth int, format string, args ...any) {
		sb.WriteString(strings.Repeat("  ", depth))
		fmt.Fprintf(&sb, format, args...)
		sb.WriteByte('\n')
	}
	pathOf := func(n *Node) string {
		if n == nil {
			return "<nil>"
		}
		return n.Path()
	}
	typeStr := func(t sema.Type) string {
		if t == nil {
			return "<nil>"
		}
		return t.String()
	}
	pos := func(p ast.Position) string { return fmt.Sprintf("%s:%d:%d", p.File, p.Line, p.Character) }
	byName := func(m map[*sema.Symbol]string) []string {
		var out []string
		for sym, v := range m {
			out = append(out, fmt.Sprintf("%s@%s=%s", sym.Name, pos(sym.Pos()), v))
		}
		sort.Strings(out)
		return out
	}
	var rec func(n *Node, depth int)
	rec = func(n *Node, depth int) {
		def := "<nil>"
		if n.Def != nil {
			def = n.Def.Name
		}
		scope := "<nil>"
		if n.Scope != nil {
			scope = fmt.Sprintf("%s/%d", n.Scope.Name, n.Scope.Kind)
		}
		decl := "<nil>"
		if n.Decl != nil {
			decl = pos(n.Decl.Pos())
		}
		w(depth, "node %s kind=%d name=%q index=%d,%v def=%s module=%q scope=%s decl=%s", n.Path(), n.Kind, n.Name, n.Index, n.HasIndex, def, n.ModuleName, scope, decl)
		for _, o := range n.Overrides {
			w(depth+1, "override %q at %s", o.Name, pos(o.Expr.Pos()))
		}
		for _, p := range n.Params {
			val, tv := "<none>", "<none>"
			if p.Valid && !p.IsType {
				val = p.Value.String()
			}
			if p.TypeValue != nil {
				tv = p.TypeValue.String()
			}
			w(depth+1, "param %s local=%v type=%v overridden=%v valid=%v value=%s typeValue=%s", p.Name, p.Local, p.IsType, p.Overridden, p.Valid, val, tv)
		}
		if n.Env != nil {
			params, vars, types := map[*sema.Symbol]string{}, map[*sema.Symbol]string{}, map[*sema.Symbol]string{}
			for s, c := range n.Env.Params {
				params[s] = c.String()
			}
			for s, c := range n.Env.Genvars.All() {
				vars[s] = c.String()
			}
			for s, t := range n.Env.Types {
				types[s] = typeStr(t)
			}
			w(depth+1, "env params=%v vars=%v types=%v", byName(params), byName(vars), byName(types))
		}
		for _, b := range n.Ports {
			port := "<nil>"
			if b.Port != nil {
				port = b.Port.Name
			}
			expr := "<nil>"
			if b.Expr != nil {
				expr = pos(b.Expr.Pos())
			}
			w(depth+1, "port %s name=%q dir=%v kind=%v expr=%s iface=%s modport=%q failed=%v omitted=%v ptype=%s etype=%s",
				port, b.Name, b.Direction, b.Kind, expr, pathOf(b.Interface), b.Modport, b.Failed, b.Omitted, typeStr(b.PortType), typeStr(b.ExprType))
			for _, el := range b.Elements {
				w(depth+2, "element %s", pathOf(el.Interface))
			}
		}
		for _, in := range n.ImplicitNets {
			w(depth+1, "implicit %s at %s width=%d", in.Name, pos(in.At), in.Width)
		}
		for _, c := range n.Children {
			if c == nil {
				w(depth+1, "nil child")
				continue
			}
			if c.Parent != n {
				w(depth+1, "BROKEN PARENT of %s", c.Path())
			}
			rec(c, depth+1)
		}
	}
	for _, t := range d.Tops {
		if t == nil { // elaboration stopped before this top
			sb.WriteString("nil top\n")
			continue
		}
		rec(t, 0)
	}
	fmt.Fprintf(&sb, "count=%d\n", d.Count)
	for _, x := range ds {
		fmt.Fprintf(&sb, "diag %s %d %s %s\n", x.Code, x.Severity, pos(x.Range), x.Message)
	}
	return sb.String()
}
