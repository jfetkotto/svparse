package elab

import (
	"context"
	"fmt"
	"math/rand"
	"slices"
	"strings"
	"testing"

	"github.com/jfetkotto/svparse/v2/diag"
	"github.com/jfetkotto/svparse/v2/sema"
)

// checked is every diagnostic of the files as they are, from the check of the source and
// from elaboration, first as an editor has them, which continues from the edit before, and
// then from nothing.
func (ed *editor) checked(opts Options) (inc, scratch string) {
	files := ed.files()
	c, s := sema.NewCompilationFrom(ed.comp, sema.Options{}), sema.NewCompilation(sema.Options{})
	for _, f := range files {
		c.AddFile(f)
		s.AddFile(f)
	}
	all := func(c *sema.Compilation, o Options) (*Design, string) {
		d, ds := Elaborate(context.Background(), c, o)
		var set diag.Set
		set.AddAll(ds)
		set.AddAll(c.Model().CheckStatements())
		var b strings.Builder
		for _, d := range set.Sorted() {
			fmt.Fprintf(&b, "%s:%d:%d %s %s %s\n", d.Range.File, d.Range.Line, d.Range.Character, d.Code, d.Clause, d.Message)
			for _, r := range d.Related {
				fmt.Fprintf(&b, "    %s:%d:%d %s\n", r.Range.File, r.Range.Line, r.Range.Character, r.Message)
			}
		}
		return d, b.String()
	}
	o := opts
	o.Previous = ed.last
	ed.last, inc = all(c, o)
	_, scratch = all(s, opts)
	ed.comp = c
	return inc, scratch
}

// TestIncrementalDrivers edits a file that what is found of the drivers in another rests
// on, by each way there is to come to it: what was found is not to be kept then (see
// sema.Model.keepDrivers).
func TestIncrementalDrivers(t *testing.T) {
	const top = "module top; bi i(); m u(i); endmodule"
	for _, c := range []struct {
		name  string
		files map[string]string
		edits []string // of x.sv, "" for none
	}{
		{"interface renamed and back", map[string]string{"m": "module m(bi b); logic [7:0] e; assign e[0]=1; assign e[b.W]=0; endmodule", "t": top},
			[]string{"interface bi #(int W=3)(); endinterface", "interface b #(int W=3)(); endinterface", "interface bi #(int W=3)(); endinterface", "interface bi #(int W=4)(); endinterface", "interface bi #(int W=0)(); endinterface"}},
		{"function of an interface that comes back", map[string]string{"m": "module m(bi b); logic [7:0] e; assign e[0]=1; always_comb for(int i=1;i<4;i++) begin b.f(i); e[i]=0; end endmodule", "t": top},
			[]string{"interface bi; function automatic void f(output int a); endfunction endinterface", "interface b; function automatic void f(output int a); endfunction endinterface", "interface bi; function automatic void f(output int a); endfunction endinterface", "interface bi; function automatic void f(int a); endfunction endinterface"}},
		{"interface added later", map[string]string{"m": "module m(bi b); logic [7:0] e; assign e[7]=1; always_comb for(int i=0;i<b.W;i++) e[i]=0; endmodule", "t": top},
			[]string{"", "interface bi #(int W=3)(); endinterface", "interface bi #(int W=8)(); endinterface", "module bi #(int W=3)(); endmodule", ""}},
		{"parameter of an instance", map[string]string{"t": "module top; logic [7:0] e; k u(); assign e[0]=1; assign e[u.W]=0; endmodule"},
			[]string{"", "module k; localparam W=3; endmodule", "module k; localparam W=0; endmodule", "module k; int W; endmodule"}},
		{"direction of a port", map[string]string{"t": "module top; logic e; k u(e); assign e=1; endmodule"},
			[]string{"", "module k(input logic a); endmodule", "module k(output logic a); endmodule", "module k(input logic a); endmodule"}},
		{"virtual interface", map[string]string{"t": "module top; logic [7:0] e; virtual bi v; assign e[0]=1; initial e[v.W]=0; endmodule"},
			[]string{"", "interface bi #(int W=3)(); endinterface", "interface bi(); int W; endinterface", "interface bi #(int W=0)(); endinterface"}},
		{"virtual interface in a package", map[string]string{"p": "package p; typedef virtual bi v_t; endpackage", "t": "module top; logic [7:0] e; p::v_t v; assign e[0]=1; initial e[v.W]=0; endmodule"},
			[]string{"", "interface bi(); int W; endinterface", "interface bi #(int W=3)(); endinterface", "interface bi #(int W=0)(); endinterface"}},
		{"virtual interface in $unit", map[string]string{"t": "typedef virtual bi v_t; module top; logic [7:0] e; v_t v; assign e[0]=1; initial e[v.W]=0; endmodule"},
			[]string{"", "interface bi(); int W; endinterface", "interface bi #(int W=3)(); endinterface", "interface bi #(int W=0)(); endinterface"}},
		{"through an element between", map[string]string{"k": "module k; bi u(); endmodule", "t": "module top; logic [7:0] e; k k0(); assign e[0]=1; always_comb for(int i=1;i<4;i++) begin k0.u.f(i); e[i]=0; end endmodule"},
			[]string{"", "interface bi; function automatic void f(int a); endfunction endinterface", "interface bi; function automatic void f(output int a); endfunction endinterface", "interface bi; function automatic void f(int a); endfunction endinterface"}},
		{"scope of the same name", map[string]string{"t": "module top; logic [7:0] e; assign e[0]=1; if (1) begin : g localparam W=0; end assign e[g.W]=0; endmodule"},
			[]string{"", "module z; if (1) begin : g localparam W=3; end endmodule", ""}},
	} {
		files := map[string]string{}
		for n, s := range c.files {
			files[n+".sv"] = s + "\n"
		}
		ed := newEditor(files)
		for i, x := range c.edits {
			if delete(ed.srcs, "x.sv"); x != "" {
				ed.srcs["x.sv"] = x + "\n"
			}
			if inc, scratch := ed.checked(Options{CheckAssignments: true}); inc != scratch {
				t.Errorf("%s, edit %d (%s)\nafter the edits:\n%sfrom nothing:\n%s", c.name, i, x, inc, scratch)
			}
		}
	}
}

// driverFiles is the files of a design whose modules drive variables in ways that rest on
// one another, each as the texts that an edit may give it.
var driverFiles = map[string][]string{
	"bi.sv": {
		"", "interface bi #(int W = 3)(); endinterface", "interface bi #(int W = 0)(); endinterface", "interface bi; int W; endinterface",
		"interface b #(int W = 3)(); endinterface", "module bi #(int W = 3)(); endmodule", "module bi(output logic W); endmodule",
		"interface bi #(int W = 3)(); function automatic void f(output int a); a = 9; endfunction endinterface",
		"interface bi #(int W = 3)(); function automatic void f(int a); endfunction endinterface",
		"interface bi #(int W = 1)(); logic r; function void f(int a); r = a; endfunction modport mp(import f); endinterface",
		"interface bi #(int W = 1)(); typedef logic [W:0] t; ci c(); endinterface", "package bi; parameter W = 0; endpackage",
	},
	"ci.sv": {
		"", "interface ci; localparam W = 1; endinterface", "interface ci; localparam W = 0; endinterface", "interface ci; int W; endinterface",
		"interface ci; function automatic void f(output int a); endfunction endinterface", "program ci; endprogram", "interface di; endinterface",
	},
	"k.sv": {
		"", "module k #(int W = 1)(input logic a); endmodule", "module k #(int W = 2)(output logic a); endmodule", "module k(output logic a); localparam W = 0; endmodule",
		"module k(inout wire a); int W; endmodule", "module k(ref logic a); bi u(); endmodule", "interface k(output logic a); ci u(); endinterface",
		"module q #(int W = 1)(output logic a); endmodule", "module k #(int W = 1)(output logic a); if (1) begin : g localparam W = 2; end endmodule",
		"module k(a); output a; parameter W = 0; endmodule", "module k #(int W = 1)(output logic a, b = 0); endmodule",
	},
	"p.sv": {
		"", "package p; localparam C = 0; typedef virtual bi v_t; typedef logic [3:0] t; endpackage", "package p; localparam C = 1; typedef virtual ci v_t; typedef logic t [4]; endpackage",
		"package p; int C; class v_t; static int W; endclass typedef int t; function automatic void f(output int a); endfunction endpackage",
		"package p; localparam C = 0; typedef struct packed { logic [3:0] W; } v_t; typedef v_t t; int s; function void f(int a); s = a; endfunction endpackage",
	},
	"n.sv": {
		"", "bind m0 k bk(e[2]);", "bind m0 k bk(.a(e[0]));", "bind m2 bi bk();", "module z; if (1) begin : g localparam W = 0; end endmodule", "module z; k k0(); endmodule",
		"extern module k #(int W = 1)(input logic a);", "module z; module k(output logic a); endmodule endmodule",
	},
	"m0.sv": {
		"module m0 #(int P = 0)(bi b); logic [7:0] e; assign e[0] = 1; assign e[b.W] = 0; endmodule",
		"module m0 #(int P = 1)(bi b); logic [7:0] e; assign e[P] = 1; always_comb for (int i = 0; i < b.W; i++) e[i] = 0; endmodule",
		"module m0 #(int P = 1)(bi.mp b); logic [7:0] e; assign e[0] = 1; always_comb for (int i = P; i < 4; i++) begin b.f(i); e[i] = 0; end endmodule",
		"module m0 #(int P = 1)(bi b); logic [7:0] e; assign e[0] = 1; always_comb for (int i = 1; i < 4; i++) begin b.c.f(i); e[i] = 0; end endmodule",
		"module m0 #(int P = 1)(bi b); logic [7:0] e; if (b.W == 3) assign e[0] = 1; always_comb e[P] = 0; k u(.*); logic a; assign a = 1; endmodule",
	},
	"m1.sv": {
		"module m1; logic [7:0] e; k u(e[1]); assign e[1] = 1; assign e[u.W] = 0; endmodule",
		"module m1; logic [7:0] e; k u(e[1]); assign e[2] = 1; always_comb if (u.W) e[2] = 0; endmodule",
		"module m1; logic [7:0] e; k u(e[1]); assign e[0] = 1; assign e[u.u.W] = 0; endmodule",
		"module m1; logic [7:0] e; k u(e[1]); assign e[0] = 1; assign e[g.W] = 0; endmodule",
		"module m1; logic [7:0] e; if (1) begin : g localparam W = 0; end assign e[0] = 1; assign e[g.W] = 0; endmodule",
		"module m1; logic [7:0] e; module k(output logic a); assign a = 1; endmodule k u(e[1]); assign e[1] = 1; endmodule",
	},
	"m2.sv": {
		"module m2; import p::*; logic [7:0] e; v_t v; assign e[0] = 1; initial e[v.W] = 0; endmodule",
		"module m2; t e; assign e[p::C] = 1; always_comb e[1] = 0; import p::*; endmodule",
		"typedef p::v_t w_t; module m2; logic [7:0] e; w_t v; assign e[0] = 1; initial e[v.W] = 0; always_comb p::f(0); endmodule",
		"typedef virtual bi w_t; module m2; logic [7:0] e; w_t v; assign e[1] = 1; initial for (int i = 2; i < 4; i++) begin v.f(i); e[i] = 0; end endmodule",
		"module m2; p::t e; if (p::C) assign e[1] = 1; always_comb if (!p::C) e[1] = 0; always_comb p::f(1); always_comb p::f(2); endmodule",
	},
	"t.sv": {
		"module top; bi i(); m0 #(2) u0(i); m1 u1(); m2 u2(); k u3(); endmodule",
		"module top; bi #(0) i(); bi j(); m0 u0(i); m0 #(1) u4(j); m1 u1(); m2 u2(); endmodule",
		"module top; bi i(); m0 u0(i); m1 u1(); m2 u2(); logic x; k u3(x); assign x = 1; defparam i.W = 0; endmodule",
	},
}

// TestIncrementalDriversRandom gives the files of a design other texts, in random order,
// and has all that is reported after each be what it is from nothing.
func TestIncrementalDriversRandom(t *testing.T) {
	const sequences, edits = 300, 8
	var names []string
	for n := range driverFiles {
		names = append(names, n)
	}
	slices.Sort(names)
	failed := 0
	for seed := range int64(sequences) {
		r := rand.New(rand.NewSource(seed))
		ed := newEditor(nil)
		put := func(n string, k int) string {
			if delete(ed.srcs, n); driverFiles[n][k] != "" {
				ed.srcs[n] = driverFiles[n][k] + "\n"
			}
			return fmt.Sprintf("%s: %s\n", n, driverFiles[n][k])
		}
		log, was := "", map[string]int{}
		for _, n := range names {
			was[n] = r.Intn(len(driverFiles[n]))
			log += put(n, was[n])
		}
		opts := Options{CheckAssignments: r.Intn(2) == 0}
		last, before := "", 0
		for i := range edits {
			if i > 0 {
				n, k := names[r.Intn(len(names))], 0
				if k = r.Intn(len(driverFiles[n])); last != "" && r.Intn(3) == 0 {
					n, k = last, before // back to what it was
				}
				last, before = n, was[n]
				was[n] = k
				log += put(n, k)
			}
			if inc, scratch := ed.checked(opts); inc != scratch {
				if failed++; failed <= 3 {
					t.Errorf("seed %d\n%safter the edits:\n%sfrom nothing:\n%s", seed, log, inc, scratch)
				}
				break
			}
		}
	}
	if failed > 0 {
		t.Errorf("%d of %d sequences differ", failed, sequences)
	}
}
