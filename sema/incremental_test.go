package sema

import (
	"fmt"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
	"github.com/jfetkotto/svparse/v2/parser"
	"github.com/jfetkotto/svparse/v2/preprocessor"
)

// scopeShape writes a scope and everything inside it, so that two models can be
// compared by what they declare.
func scopeShape(sb *strings.Builder, s *Scope, depth int) {
	for _, sym := range s.Symbols() {
		fmt.Fprintf(sb, "%s%s %s %v@%v\n", strings.Repeat(" ", depth), sym.Kind, sym.Name, sym.Pos().File, sym.Pos().Line)
		if sym.Child != nil && sym.Child.Parent == s {
			scopeShape(sb, sym.Child, depth+1)
		}
	}
}

// modelShape is everything a consumer can ask a model about, as text.
func modelShape(c *Compilation) string {
	var sb strings.Builder
	m := c.Model()
	for _, d := range c.Definitions() {
		if s, ok := m.DefinitionScope(d); ok {
			fmt.Fprintf(&sb, "def %s %s\n", d.Kind, d.Name)
			scopeShape(&sb, s, 1)
		}
	}
	var all []diag.Diagnostic
	all = append(all, c.Diagnostics()...)
	all = append(all, m.Diagnostics()...)
	all = append(all, m.CheckStatements()...)
	all = append(all, m.CheckNames()...)
	var set diag.Set
	set.AddAll(all)
	for _, d := range set.Sorted() {
		fmt.Fprintf(&sb, "diag %v %s %s\n", d.Range, d.Code, d.Message)
	}
	var ups []string
	for _, u := range m.UpwardRefs() {
		ups = append(ups, fmt.Sprint(u))
	}
	sort.Strings(ups)
	sb.WriteString(strings.Join(ups, "\n"))
	return sb.String()
}

func incrementalFiles(t *testing.T, srcs map[string]string) []*ast.File {
	var names []string
	for n := range srcs {
		names = append(names, n)
	}
	sort.Strings(names)
	var out []*ast.File
	for _, n := range names {
		toks, _ := preprocessor.Preprocess(n, srcs[n], nil)
		f, _ := parser.Parse(n, toks) // a broken file is part of the test
		testSources[f] = srcs[n]
		out = append(out, f)
	}
	return out
}

func compileFrom(opts Options, prev *Compilation, files []*ast.File) *Compilation {
	c := NewCompilationFrom(prev, opts)
	for _, f := range files {
		c.AddFile(f)
	}
	return c
}

const (
	pkgSrc = "package p; typedef logic [7:0] byte_t; parameter int N = 4; endpackage\n"
	aSrc   = "module a #(parameter int W = p::N)(input p::byte_t x); import p::*; logic [W-1:0] v; for (genvar i = 0; i < 2; i++) begin : g if (i == 0) begin : z logic q; end end endmodule\n"
	bSrc   = "module b; a u(); logic [3:0] w; always_comb begin : blk w = 4'd1; end endmodule\n"
	cSrc   = "interface c; logic s; modport m(input s); endinterface\nmodule d(c.m i); endmodule\n"
	topSrc = "module top; b x(); a y(); c z(); d q(.i(z)); logic r; assign r = nosuch; endmodule\n"
)

// TestIncrementalModelMatchesScratch builds a model from the one before after
// each of a series of edits, and requires what it says to be what a model
// built from nothing says, and the scopes of the files that did not change to
// be the same objects, unless the edit reaches beyond modules.
func TestIncrementalModelMatchesScratch(t *testing.T) {
	base := map[string]string{"pkg.sv": pkgSrc, "a.sv": aSrc, "b.sv": bSrc, "c.sv": cSrc, "top.sv": topSrc}
	steps := []struct {
		name   string
		edit   func(m map[string]string)
		reused bool // the scopes of the other files are expected to be kept
	}{
		{"edit a module body", func(m map[string]string) { m["b.sv"] = strings.Replace(bSrc, "4'd1", "4'd2", 1) }, true},
		{"add a declaration to a module", func(m map[string]string) {
			m["a.sv"] = strings.Replace(aSrc, "logic [W-1:0] v;", "logic [W-1:0] v; logic extra;", 1)
		}, true},
		{"break a module", func(m map[string]string) { m["b.sv"] = "module b; a u(" }, true},
		{"duplicate declaration inside a module", func(m map[string]string) {
			m["a.sv"] = strings.Replace(aSrc, "logic [W-1:0] v;", "logic v; logic v;", 1)
		}, true},
		{"add a module", func(m map[string]string) { m["e.sv"] = "module e; b x(); endmodule\n" }, true},
		{"remove a module", func(m map[string]string) { delete(m, "c.sv") }, true},
		{"define a module twice", func(m map[string]string) { m["dup.sv"] = "module b; endmodule\n" }, true},
		{"edit a package", func(m map[string]string) { m["pkg.sv"] = strings.Replace(pkgSrc, "N = 4", "N = 8", 1) }, false},
		{"add a package", func(m map[string]string) { m["pkg2.sv"] = "package q; parameter int M = 1; endpackage\n" }, false},
		{"unit-level declaration", func(m map[string]string) { m["u.sv"] = "typedef logic [3:0] nib_t;\nmodule u; nib_t x; endmodule\n" }, true},
		{"edit a module that sits with a typedef", func(m map[string]string) {
			m["u.sv"] = "typedef logic [3:0] nib_t;\nmodule u; nib_t x; logic y; endmodule\n"
		}, true},
		{"change the typedef a module uses", func(m map[string]string) {
			m["u.sv"] = "typedef logic [5:0] nib_t;\nparameter int UP = 2;\nmodule u; nib_t x; logic [UP:0] y; endmodule\n"
		}, true},
		{"a unit-level class and function", func(m map[string]string) {
			m["u.sv"] = "class cc; int z; endclass\nfunction automatic int ff(int a); return a; endfunction\nmodule u; cc o; int q = ff(1); endmodule\n"
		}, true},
		{"add an extern module", func(m map[string]string) {
			m["x.sv"] = "extern module xx(input logic a);\nmodule xx(input logic a); endmodule\n"
		}, false},
		{"add a checker", func(m map[string]string) { m["k.sv"] = "checker ck; endchecker\n" }, false},
		{"add a bind", func(m map[string]string) { m["bd.sv"] = "bind a b zzz();\n" }, false},
		{"add a configuration", func(m map[string]string) { m["cf.sv"] = "config cfg; design top; endconfig\n" }, false},
		{"edit a module again", func(m map[string]string) { m["b.sv"] = strings.Replace(bSrc, "4'd1", "4'd7", 1) }, true},
	}
	srcs := map[string]string{}
	for k, v := range base {
		srcs[k] = v
	}
	files := incrementalFiles(t, srcs)
	prev := compileFrom(Options{}, nil, files)
	modelShape(prev)
	for _, st := range steps {
		st.edit(srcs)
		// A file that did not change is the same tree: only the edited ones are
		// parsed again.
		old := map[string]*ast.File{}
		for _, f := range files {
			old[f.Path] = f
		}
		var next []*ast.File
		for _, f := range incrementalFiles(t, srcs) {
			if o := old[f.Path]; o != nil && sourceOf(o) == srcs[f.Path] {
				f = o
			}
			next = append(next, f)
		}
		files = next
		inc := compileFrom(Options{}, prev, files)
		scratch := compileFrom(Options{}, nil, files)
		if a, b := modelShape(inc), modelShape(scratch); a != b {
			t.Fatalf("%s: the model built from the one before differs from one built from nothing:\n--- incremental\n%s\n--- scratch\n%s", st.name, a, b)
		}
		// What was kept must be exactly what a model built from nothing has: no
		// entry left over from a file that was replaced.
		im, sm := inc.Model(), scratch.Model()
		if len(im.nodes) != len(sm.nodes) || len(im.construct) != len(sm.construct) || len(im.conditional) != len(sm.conditional) || len(im.patternVars) != len(sm.patternVars) || len(im.Diagnostics()) != len(sm.Diagnostics()) {
			t.Errorf("%s: tables differ: nodes %d/%d construct %d/%d conditional %d/%d patterns %d/%d diagnostics %d/%d", st.name,
				len(im.nodes), len(sm.nodes), len(im.construct), len(sm.construct), len(im.conditional), len(sm.conditional), len(im.patternVars), len(sm.patternVars), len(im.Diagnostics()), len(sm.Diagnostics()))
		}
		kept := inc.Model().reused
		if st.reused && kept == 0 {
			t.Errorf("%s: nothing was kept", st.name)
		}
		if !st.reused && kept != 0 {
			t.Errorf("%s: %d unit scopes were kept although a file outside the modules changed", st.name, kept)
		}
		if st.reused {
			im, pm := inc.Model(), prev.Model()
			same, fresh := 0, 0
			for _, d := range inc.Definitions() {
				ns, ok := im.DefinitionScope(d)
				if !ok {
					continue
				}
				if ns.model() != im {
					t.Errorf("%s: a scope of %s is looked up through another model", st.name, d.Name)
				}
				kept := false
				for _, f := range prev.Files() {
					if f.Path == d.File {
						for _, g := range inc.Files() {
							kept = kept || g == f
						}
					}
				}
				ps, hadScope := pm.DefinitionScope(d)
				switch {
				case kept && hadScope && ns != ps:
					t.Errorf("%s: the scope of %s was built again although its file did not change", st.name, d.Name)
				case kept && hadScope:
					same++
				case !kept && hadScope:
					t.Errorf("%s: %s is in a file that changed but has its old scope", st.name, d.Name)
				default:
					fresh++
				}
			}
			if same == 0 {
				t.Errorf("%s: no scope was kept", st.name)
			}
		}
		prev = inc
	}
}

// sourceOf is the text a file was parsed from, as far as the test needs it.
func sourceOf(f *ast.File) string { return testSources[f] }

var testSources = map[*ast.File]string{}

// TestIncrementalModelWhileOldIsRead builds the next model while the one before
// is being read, as an editor does when a request is still running: under
// -race, nothing the two share may be written.
func TestIncrementalModelWhileOldIsRead(t *testing.T) {
	srcs := map[string]string{"pkg.sv": pkgSrc, "a.sv": aSrc, "b.sv": bSrc, "c.sv": cSrc, "top.sv": topSrc}
	files := incrementalFiles(t, srcs)
	prev := compileFrom(Options{}, nil, files)
	pm := prev.Model()
	done := make(chan struct{})
	go func() {
		defer close(done)
		for range 50 {
			pm.CheckNames()
			pm.CheckStatements()
			for _, d := range prev.Definitions() {
				if s, ok := pm.DefinitionScope(d); ok {
					s.Lookup("x")
					s.Lookup("W")
				}
			}
		}
	}()
	var fixed []*ast.File
	for _, f := range files {
		if f.Path != "b.sv" {
			fixed = append(fixed, f)
		}
	}
	for i := range 20 {
		b := incrementalFiles(t, map[string]string{"b.sv": strings.Replace(bSrc, "4'd1", fmt.Sprintf("4'd%d", i), 1)})
		inc := compileFrom(Options{}, prev, append(slices.Clone(fixed), b[0]))
		inc.Model().CheckNames()
	}
	<-done
}
