package driver

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// Data is declared before it is used (LRM 6.5); only task and function names
// may refer forward (LRM 3.12.1, 13.7). The cases are those slang reports, and
// those it accepts.
func TestUseBeforeDeclaration(t *testing.T) {
	const pre = "typedef struct packed { logic a; } s_t;\nmodule sub(input logic i); endmodule\n`define READ_M m\n"
	for name, tc := range map[string]struct {
		body string
		want string // the name reported, or "" for nothing
	}{
		"assign":               {"logic y; assign y = v; logic v;", "v"},
		"always target":        {"logic x; always_comb t = x; logic t;", "t"},
		"function body":        {"function automatic int f(); return v; endfunction logic v;", "v"},
		"task body":            {"task t; v = 1; endtask logic v;", "v"},
		"parameter":            {"localparam int P = Q; localparam int Q = 1;", "Q"},
		"dimension":            {"logic [W-1:0] d; localparam int W = 4;", "W"},
		"generate block":       {"if (1) begin : g logic x; assign x = v; end logic v;", "v"},
		"named block":          {"initial begin : b int a; a = v; end int v;", "v"},
		"event control":        {"always @(v) ; logic v;", "v"},
		"connection":           {"sub u(.i(v)); logic v;", "v"},
		"struct member":        {"logic r; assign r = st.a; s_t st;", "st"},
		"index in member":      {"s_t arr [2]; logic r; assign r = arr[k].a; int k;", "k"},
		"enum member":          {"localparam int P = EB; typedef enum {EA, EB} e_t;", "EB"},
		"after a syntax error": {"wire w = !|(v); logic [1:0] v;", "v"},
		"class property":       {"class C; function int get(); return p; endfunction int p; endclass", "p"},
		"own initializer":      {"int v = v;", ""},
		"later function":       {"initial void'(f()); function int f(); return 0; endfunction", ""},
		"argument shadows":     {"function automatic int f(int v); return v; endfunction int v;", ""},
		"hierarchical name":    {"logic h; assign h = top.v; logic v;", ""},
		"out-of-block body":    {"class C; extern function int g(); endclass function int C::g(); return p; endfunction", ""},
		"macro":                {"logic m; logic y; assign y = `READ_M;", ""},
		"loop variable":        {"int a [4]; initial for (int i = 0; i < 4; i++) a[i] = i;", ""},
		"with clause":          {"class R; rand int zz; endclass initial begin static R r = new; void'(r.randomize() with { zz < 5; }); end int zz;", ""},
	} {
		var got []string
		for _, l := range checkSource(t, pre+"module top; "+tc.body+" endmodule") {
			if strings.Contains(l, "used before its declaration") {
				got = append(got, l)
			}
		}
		switch {
		case tc.want == "" && len(got) > 0:
			t.Errorf("%s: %q", name, got)
		case tc.want != "" && (len(got) != 1 || !strings.Contains(got[0], `"`+tc.want+`" is used before its declaration (LRM 6.5)`)):
			t.Errorf("%s: %q, want %q reported once", name, got, tc.want)
		}
	}
}

// In one compilation unit over several files, a declaration in a later file is
// a later one (LRM 3.12.1); one in an earlier file is not.
func TestUseBeforeDeclarationAcrossFiles(t *testing.T) {
	dir := t.TempDir()
	a, b := filepath.Join(dir, "a.sv"), filepath.Join(dir, "b.sv")
	if err := os.WriteFile(a, []byte("localparam int P = Q;\nlocalparam int R = 1;\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(b, []byte("localparam int Q = R;\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	res, err := Analyze(context.Background(), Options{Files: []string{a, b}, SingleUnit: true})
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, d := range res.Diagnostics {
		got = append(got, filepath.Base(d.Range.File)+" "+d.Message)
	}
	want := []string{`a.sv "Q" is used before its declaration (LRM 6.5)`}
	if !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}
