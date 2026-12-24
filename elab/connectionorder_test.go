package elab

import (
	"context"
	"fmt"
	"io/fs"
	"math/rand"
	"slices"
	"strings"
	"testing"

	"github.com/jfetkotto/svparse/v2/diag"
	"github.com/jfetkotto/svparse/v2/parser"
	"github.com/jfetkotto/svparse/v2/preprocessor"
	"github.com/jfetkotto/svparse/v2/sema"
)

// includes resolves `include by file name from memory.
type includes map[string]string

func (m includes) Resolve(path, _ string) (string, string, error) {
	text, ok := m[path]
	if !ok {
		return "", "", fs.ErrNotExist
	}
	return text, path, nil
}

// elaborateWith is elaborate for a source that includes files.
func elaborateWith(t testing.TB, src string, files includes) (*Design, []diag.Diagnostic) {
	t.Helper()
	toks, ds := preprocessor.Preprocess("t.sv", src, files)
	if len(ds) != 0 {
		t.Fatalf("preprocessing: %v\n%s", ds, src)
	}
	f, errs := parser.Parse("t.sv", toks)
	if len(errs) != 0 {
		t.Fatalf("parse errors %v\n%s", errs, src)
	}
	c := sema.NewCompilation(sema.Options{})
	c.AddFile(f)
	return Elaborate(context.Background(), c, Options{CheckAssignments: true})
}

// What an interface port is connected to is looked up among the names declared
// before the connection in the source (LRM 6.10, 26.3), where a macro is used
// and a file included, not where their text is.
func TestConnectionSeesWhatIsDeclaredBefore(t *testing.T) {
	const pre = "package pk; int q; endpackage\ninterface leaf #(parameter int W = 3) (); logic v; endinterface\n" +
		"module sub(interface p); localparam int N = p.W; endmodule\nmodule named(leaf q); localparam int N = q.W; endmodule\n" +
		"module aux; leaf q(); sub s(q); named n(q); endmodule\n"
	decls := map[string]string{
		"variable": "int q;", "function": "function automatic int q(); return 1; endfunction",
		"instance": "leaf other(); sub q(other);", "block": "if (1) begin : q wire z; end",
		"typedef": "typedef int q;", "enum member": "enum {q, r} e;", "parameter": "localparam int q = 1;",
		"import": "import pk::q;", "wildcard import": "import pk::*;",
	}
	for what, decl := range decls {
		for _, conn := range []string{"sub u(q);", "sub u(.p(q));", "named u(.q);", "named u(.*);", "if (1) begin : h sub u(q); end"} {
			for how, c := range map[string]struct {
				src   string
				files includes
			}{
				"directly":                 {"module top; leaf q(); if (1) begin : g\n@A\n@B\nend endmodule", nil},
				"by macros":                {"`define A @A\n`define B @B\nmodule top; leaf q(); if (1) begin : g `A `B end endmodule", nil},
				"by macros in other order": {"`define B @B\n`define A @A\nmodule top; leaf q(); if (1) begin : g `A `B end endmodule", nil},
				"the first by a macro":     {"`define A @A\nmodule top; leaf q(); if (1) begin : g `A\n@B\nend endmodule", nil},
				"the second by a macro":    {"`define B @B\nmodule top; leaf q(); if (1) begin : g\n@A\n`B end endmodule", nil},
				"as an argument":           {"`define ID(x) x\nmodule top; leaf q(); if (1) begin : g `ID(@A) `ID(@B) end endmodule", nil},
				"by includes":              {"module top; leaf q(); if (1) begin : g\n`include \"a\"\n`include \"b\"\nend endmodule", includes{"a": "\n\n@A", "b": "@B"}},
				"the first by an include":  {"module top; leaf q(); if (1) begin : g\n`include \"a\"\n@B\nend endmodule", includes{"a": "\n\n\n\n\n\n\n\n\n@A"}},
				"the second by an include": {"module top; leaf q(); if (1) begin : g\n@A\n`include \"b\"\nend endmodule", includes{"b": "@B"}},
				"a macro from an include":  {"`include \"m\"\nmodule top; leaf q(); if (1) begin : g `A `B end endmodule", includes{"m": "\n\n\n\n`define B @B\n`define A @A\n"}},
				"the module by an include": {"`include \"m\"", includes{"m": "`define B @B\nmodule top; leaf q(); if (1) begin : g @A\n`B end endmodule"}},
				"the interface by a macro": {"`define L leaf q();\n`define B @B\nmodule top; `L if (1) begin : g @A\n`B end endmodule", nil},
			} {
				for _, hidden := range []bool{false, true} {
					first, second := conn, decl
					if hidden {
						first, second = decl, conn
					}
					put := strings.NewReplacer("@A", first, "@B", second)
					files := includes{}
					for name, text := range c.files {
						files[name] = put.Replace(text)
					}
					if how == "as an argument" && strings.Contains(first+second, ",") {
						continue // two arguments
					}
					d, ds := elaborateWith(t, pre+put.Replace(c.src), files)
					bad := slices.ContainsFunc(ds, func(d diag.Diagnostic) bool {
						return d.Message == `"q" is not an interface instance` && d.Clause == "23.3.3.4"
					})
					if bad != hidden || !hidden && len(ds) != 0 {
						t.Errorf("%s, %s, %s, hidden %v: %v", what, conn, how, hidden, ds)
					}
					u := d.Find("top.g.u")
					if u == nil {
						u = d.Find("top.g.h.u")
					}
					if !hidden && paramStr(u, "N") != "32'sh00000003" {
						t.Errorf("%s, %s, %s: N = %s", what, conn, how, paramStr(u, "N"))
					}
				}
			}
		}
	}
}

// The block of the branch not taken, and one whose name another branch of its
// construct has, come before what is below them.
func TestConnectionInABranchOfOneName(t *testing.T) {
	mustElab(t, `
interface leaf; logic v; endinterface
module sub(leaf p); endmodule
module top;
  leaf q();
  if (1) begin : g
    if (0) begin : a end else begin : a sub u(q); end
    int q;
  end
endmodule`, Options{CheckAssignments: true})
}

// The first name of "s.mp" in a connection is looked up like "s" alone (LRM
// 23.7), so an instance s of the block is not the s in its own connection.
func TestConnectionToAModportOfAnOuterName(t *testing.T) {
	const pre = "interface leaf; logic v; modport lm(input v); endinterface\ninterface hop(interface p); leaf i(); endinterface\nmodule sub(interface p); endmodule\nmodule aux; leaf l(); hop h(l); sub u(l); endmodule\n"
	for _, c := range []struct{ name, src, want string }{
		{"positional", "module top; leaf s(); if (1) begin : g hop s(s.lm); end endmodule", ""},
		{"named", "module top; leaf s(); if (1) begin : g hop s(.p(s.lm)); end endmodule", ""},
		{"parentheses", "module top; leaf s(); if (1) begin : g hop s((s.lm)); end endmodule", ""},
		{"port", "module m(leaf s); if (1) begin : g hop s(s.lm); end endmodule\nmodule top; leaf l(); m u(l); endmodule", ""},
		{"loop", "module top; leaf s(); for (genvar i = 0; i < 2; i++) begin : g hop s(s.lm); end endmodule", ""},
		{"module instance", "module top; leaf s(); if (1) begin : g sub s(s.lm); end endmodule", ""},
		{"inner interface", "module top; leaf l(); hop s(l); if (1) begin : g hop s(s.i); end endmodule", ""},
		{"its modport", "module top; leaf l(); hop s(l); if (1) begin : g hop s(s.i.lm); end endmodule", ""},
		{"instance array", "module top; leaf s(); if (1) begin : g hop s[2](s.lm); end endmodule", ""},
		{"element", "module top; leaf s[2](); if (1) begin : g hop s(s[1].lm); end endmodule", ""},
		{"variable below", "module top; leaf s(); if (1) begin : g hop h(s.lm); int s; end endmodule", ""},
		{"no such modport", "module top; leaf s(); if (1) begin : g hop s(s.nosuch); end endmodule", `interface "leaf" has no modport "nosuch"`},
		{"only itself", "module top; if (1) begin : g hop s(s.lm); end endmodule", `interface "hop" has no modport "lm"`},
		{"elsewhere", "module top; leaf s(); if (1) begin : g hop s(s.lm); wire w = s.lm.v; end endmodule", "could not resolve the hierarchical name s.lm"},
		{"behind a variable", "module top; leaf s(); if (1) begin : g int s; if (1) begin : h hop s(s.lm); end end endmodule", `"s.lm" is not an interface instance`},
	} {
		_, ds := elaborate(t, pre+c.src, Options{CheckAssignments: true})
		if c.want == "" && len(ds) != 0 || len(ds) > 1 && c.name != "elsewhere" || c.want != "" && !slices.ContainsFunc(ds, func(d diag.Diagnostic) bool { return strings.Contains(d.Message, c.want) }) {
			t.Errorf("%s: want %q, got %v", c.name, c.want, ds)
		}
	}
}

// randomItems is a list of items of a module or block, one to a string, in
// which connections and declarations share a few names. A nested block is one
// item, split over macros and files itself where split says.
func randomItems(r *rand.Rand, depth int, id *int, split func([]string) string) []string {
	names := []string{"a", "b", "c"}
	used := map[string]bool{}
	var items []string
	for range 3 + r.Intn(5) {
		*id++
		name := names[r.Intn(len(names))]
		declared := names[r.Intn(len(names))]
		switch kind := r.Intn(12); {
		case kind < 4:
			items = append(items, fmt.Sprintf("sub u%d(%s);", *id, name))
		case kind == 4:
			items = append(items, fmt.Sprintf("sub u%d(%s.lm);", *id, name))
		case kind == 5 && depth < 3:
			items = append(items, fmt.Sprintf("if (1) begin : g%d\n%s\nend", *id, split(randomItems(r, depth+1, id, split))))
		case kind == 6:
			items = append(items, "import pk::*;")
		case used[declared]:
		default:
			used[declared] = true
			items = append(items, fmt.Sprintf([]string{
				"leaf %s();", "leaf %s();", "hop %[1]s(%[2]s);", "int %s;", "sub %[1]s(%[2]s);", "function automatic int %s(); return 1; endfunction",
			}[r.Intn(6)]+"%.0[2]s", declared, name))
		}
	}
	return items
}

// outcome is what became of the connections of a design, with its errors.
func outcome(d *Design, ds []diag.Diagnostic) string {
	var out []string
	for _, x := range ds {
		out = append(out, x.Code+" "+x.Clause+" "+x.Message)
	}
	slices.Sort(out)
	out = slices.Compact(out) // one macro's errors have one position
	d.Walk(func(n *Node) bool {
		for i := range n.Ports {
			b := &n.Ports[i]
			to := "nothing"
			if b.Interface != nil {
				to = b.Interface.Path() + "." + b.Modport
			}
			out = append(out, fmt.Sprintf("%s.%s: %s, failed %v", n.Path(), b.Name, to, b.Failed))
		}
		return true
	})
	return strings.Join(out, "\n")
}

// A design means the same when its items are written in macros and included
// files (LRM 22.4, 22.5.1).
func TestConnectionsThroughMacrosAndIncludes(t *testing.T) {
	const pre = "package pk; int a; endpackage\ninterface leaf #(parameter int W = 1) (); logic v; modport lm(input v); endinterface\n" +
		"interface hop(interface p); logic v; modport lm(input v); endinterface\nmodule sub(interface p); endmodule\nmodule aux; leaf l(); hop h(l); sub u(l); endmodule\n"
	connected, failed := 0, 0
	for seed := range int64(1500) {
		id := 0
		direct := pre + "module top;\n" + strings.Join(randomItems(rand.New(rand.NewSource(seed)), 0, &id, func(items []string) string {
			return strings.Join(items, "\n")
		}), "\n") + "\nendmodule\n"

		// The same items, each written where it stands, in a macro or in a file.
		how := rand.New(rand.NewSource(seed + 1))
		files := includes{}
		var defines []string
		split := func(items []string) string {
			var sb strings.Builder
			for len(items) > 0 {
				n := 1 + how.Intn(min(3, len(items)))
				text := strings.Join(items[:n], "\n")
				items = items[n:]
				switch how.Intn(3) {
				case 0:
					sb.WriteString(text + "\n")
				case 1:
					if strings.Contains(text, "`include") {
						sb.WriteString(text + "\n") // a directive ends the macro's line
						continue
					}
					name := fmt.Sprintf("M%d", len(defines))
					defines = append(defines, "`define "+name+" "+strings.ReplaceAll(text, "\n", " \\\n"))
					sb.WriteString("`" + name + "\n")
				default:
					name := fmt.Sprintf("f%d", len(files))
					files[name] = strings.Repeat("\n", how.Intn(20)) + text + "\n"
					sb.WriteString("`include \"" + name + "\"\n")
				}
			}
			return sb.String()
		}
		id = 0
		body := split(randomItems(rand.New(rand.NewSource(seed)), 0, &id, split))
		how.Shuffle(len(defines), func(i, j int) { defines[i], defines[j] = defines[j], defines[i] })
		parts := pre + strings.Join(defines, "\n") + "\nmodule top;\n" + body + "endmodule\n"

		want := outcome(elaborateWith(t, direct, nil))
		if got := outcome(elaborateWith(t, parts, files)); got != want {
			t.Fatalf("seed %d: written directly\n%s\n%s\nin parts\n%s\n%v\n%s", seed, direct, want, parts, files, got)
		}
		connected += strings.Count(want, "failed false")
		failed += strings.Count(want, "failed true")
	}
	if connected < 1000 || failed < 1000 {
		t.Errorf("%d connections made and %d rejected: the designs do not test both", connected, failed)
	}
}
