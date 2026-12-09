package elab

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
	"github.com/jfetkotto/svparse/v2/parser"
	"github.com/jfetkotto/svparse/v2/preprocessor"
	"github.com/jfetkotto/svparse/v2/sema"
)

// dumpDesign writes out everything a consumer of the elaborated design can
// read: for every node its place in the tree, definition, scope, parameters
// with their values, the environment's parameters, genvars and types, port
// bindings (what each port connects to, its types, interface bindings by path),
// implicit nets and declaration, then the node count and the diagnostics. Two
// elaborations are the same design when their dumps are equal; this is the
// yardstick for any change to how the hierarchy is built.
func dumpDesign(d *Design, ds []diag.Diagnostic) string {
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
			for s, c := range n.Env.Vars {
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
			if c.Parent != n {
				w(depth+1, "BROKEN PARENT of %s", c.Path())
			}
			rec(c, depth+1)
		}
	}
	for _, t := range d.Tops {
		rec(t, 0)
	}
	fmt.Fprintf(&sb, "count=%d\n", d.Count)
	for _, x := range ds {
		fmt.Fprintf(&sb, "diag %s %d %s %s\n", x.Code, x.Severity, pos(x.Range), x.Message)
	}
	return sb.String()
}

// corpusSources returns the sources the differential tests elaborate: every
// sv-tests file and grammar sample, and a few generated hierarchies.
func corpusSources(t testing.TB) map[string]string {
	t.Helper()
	out := map[string]string{}
	for _, root := range []string{"../testdata/sv-tests", "../testdata/grammar"} {
		filepath.WalkDir(root, func(p string, e os.DirEntry, err error) error {
			if err == nil && !e.IsDir() && strings.HasSuffix(p, ".sv") {
				if b, err := os.ReadFile(p); err == nil {
					out[p] = string(b)
				}
			}
			return nil
		})
	}
	for _, c := range [][2]int{{2, 3}, {3, 4}, {3, 6}} {
		out[fmt.Sprintf("generated-%d-%d.sv", c[0], c[1])] = repeatedInstances(c[0], c[1])
	}
	if len(out) < 50 {
		t.Fatalf("only %d corpus files found", len(out))
	}
	return out
}

// elaborateLenient elaborates src as it is, errors and all: a damaged file is
// part of what an editor shows, so it is part of what must stay the same.
func elaborateLenient(name, src string, opts Options) (*Design, []diag.Diagnostic) {
	toks, _ := preprocessor.Preprocess(name, src, nil)
	f, _ := parser.Parse(name, toks)
	c := sema.NewCompilation(sema.Options{})
	c.AddFile(f)
	return Elaborate(context.Background(), c, opts)
}

// TestElaborationIsDeterministic elaborates the whole corpus twice and requires
// identical dumps. Comparing two ways of building the hierarchy means nothing
// unless one way gives one answer.
func TestElaborationIsDeterministic(t *testing.T) {
	names := []string{}
	srcs := corpusSources(t)
	for n := range srcs {
		names = append(names, n)
	}
	sort.Strings(names)
	elaborated := 0
	for _, name := range names {
		opts := Options{CheckAssignments: true}
		d1, ds1 := elaborateLenient(name, srcs[name], opts)
		d2, ds2 := elaborateLenient(name, srcs[name], opts)
		a, b := dumpDesign(d1, ds1), dumpDesign(d2, ds2)
		if a != b {
			t.Fatalf("%s: two elaborations differ:\n%s", name, firstDifference(a, b))
		}
		if d1.Count > 0 {
			elaborated++
		}
	}
	if elaborated < 100 {
		t.Errorf("only %d corpus files elaborate to a non-empty design", elaborated)
	}
}

// firstDifference shows the first line at which two dumps part, with context.
func firstDifference(a, b string) string {
	la, lb := strings.Split(a, "\n"), strings.Split(b, "\n")
	for i := 0; i < len(la) && i < len(lb); i++ {
		if la[i] != lb[i] {
			return fmt.Sprintf("line %d:\n  first:  %s\n  second: %s", i+1, la[i], lb[i])
		}
	}
	return fmt.Sprintf("one dump is shorter (%d lines against %d)", len(la), len(lb))
}

// TestDumpSeesChanges makes sure the dump can tell designs apart: a change to
// a parameter value, a port connection or a generate branch shows in it.
func TestDumpSeesChanges(t *testing.T) {
	base := `module leaf #(parameter int W = 4)(input logic [W-1:0] a); endmodule
module top; logic [7:0] x; leaf #(.W(8)) u (.a(x)); if (1) begin : g leaf l (.a(x[3:0])); end endmodule`
	dump := func(src string) string {
		d, ds := elaborateLenient("t.sv", src, Options{})
		return dumpDesign(d, ds)
	}
	ref := dump(base)
	for name, changed := range map[string]string{
		"param":     strings.Replace(base, ".W(8)", ".W(7)", 1),
		"port":      strings.Replace(base, ".a(x[3:0])", ".a(x[3:1])", 1),
		"branch":    strings.Replace(base, "if (1)", "if (0)", 1),
		"genvar":    strings.Replace(base, "if (1) begin : g leaf l", "for (genvar i = 0; i < 2; i++) begin : g leaf l", 1),
		"instance":  strings.Replace(base, "leaf #(.W(8)) u", "leaf #(.W(8)) v", 1),
		"extra net": strings.Replace(base, "leaf #(.W(8)) u (.a(x))", "leaf #(.W(8)) u (.a(y))", 1),
	} {
		if dump(changed) == ref {
			t.Errorf("a change of %s does not show in the dump", name)
		}
	}
}
