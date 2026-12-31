package parser

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/internal/splice"
	"github.com/jfetkotto/svparse/v2/lexer"
	"github.com/jfetkotto/svparse/v2/preprocessor"
)

// A language server parses files that are being typed, so damage must stay
// where it is. These tests count how often it does not. The limits are what is
// achieved today and may only go down.

// declares reports whether f holds a variable zz_x: anywhere, or directly in a
// top-level module, interface or program.
func declares(src string, inContainer bool) bool {
	toks, _ := preprocessor.Preprocess("r.sv", src, nil)
	f, _ := Parse("r.sv", toks)
	found := false
	match := func(n ast.Node) bool {
		if v, ok := n.(*ast.Variable); ok && v.Name == "zz_x" {
			found = true
		}
		return !found
	}
	if !inContainer {
		ast.Inspect(f, match)
		return found
	}
	for _, d := range f.Decls {
		if c, ok := d.(*ast.Container); ok {
			for _, b := range c.Body {
				match(b)
			}
		}
	}
	return found
}

// Whatever is cut off, deleted or half typed, the module after it is found. A
// conditional directive left open is not here: skipping what follows it is
// what the preprocessor must do.
func TestDamageDoesNotReachTheNextUnit(t *testing.T) {
	needCorpus(t)
	limits := map[string]int{"truncate": 1}
	inserts := []string{`"""`, `"`, "(", "[", "{", "'{", "(*", ")", "begin", "fork", "case (x)",
		"specify", "specify (a[", "covergroup cg;", "function", "task t;", "randsequence(m)", "table", "extern", "checker c;",
		"clocking cb @(", "modport m (", "assign x = ", "a.", "if (", "generate", "#(", "virtual", "import \"DPI-C\" ",
		"`define F(a, b", "`define F(a) a\n`F(x, ",
		"`define", "`define F(a) a``", "`define P p\n`define F(a) a``_x\n`F(`P", "`define F(a) `define a\n`F(", "`define F(a) `define a \\\n x\n`F()",
		"`define F(a) x\\_``a\n`F(b)", "x`"}
	files, err := filepath.Glob("../compliance/suites/grammar/*.sv")
	if err != nil || len(files) == 0 {
		t.Fatalf("no sources: %v", err)
	}
	lost := map[string]int{}
	check := func(kind, src string) {
		if !declares(src+"\nmodule zz_after;\n  logic zz_x;\nendmodule\n", false) {
			lost[kind]++
		}
	}
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		for _, c := range strings.Split(string(data), "//= ")[1:] {
			_, src, _ := strings.Cut(c, "\n")
			for _, s := range splice.Tokens(src) {
				check("truncate", src[:s.End])
				check("delete", src[:s.Start]+src[s.End:])
				for _, ins := range inserts {
					check("insert "+ins, src[:s.End]+"\n"+ins+"\n"+src[s.End:])
				}
			}
		}
	}
	for kind, n := range lost {
		if n > limits[kind] {
			t.Errorf("%s: the next module was lost %d times, at most %d allowed", kind, n, limits[kind])
		}
	}
}

// While an item is being typed, or after a token of it is deleted, the
// declaration after it stays in the module as often as it does today.
func TestDamageToAnItemAndItsNeighbour(t *testing.T) {
	const limit = 196
	lost := 0
	for _, damaged := range damagedItems() {
		if !declares("module m;\n  "+damaged+"\n  logic zz_x;\nendmodule\n", true) {
			lost++
		}
	}
	if lost > limit {
		t.Errorf("the next declaration was lost %d times, at most %d allowed", lost, limit)
	}
}

// Unfinished text of a particular kind, each once a way to lose the rest of a
// file.
func TestUnfinishedTextKeepsWhatFollows(t *testing.T) {
	const after = "\nmodule n;\n  logic zz_x;\nendmodule\n"
	for _, src := range []string{
		"module m; string s = \"\"\"\nendmodule",
		"module m; initial $display(\"\"\"abc);\nendmodule",
		"module m; `ifdef (A &&\n`endif\nendmodule",
		"module m (input a, {b\nendmodule",
		// An enum in a header (LRM 6.19), left open.
		"module m #(type T = enum { A\nendmodule",
		"module m #(type T = enum { A,\nendmodule",
		"module m #(int p = $bits(enum { A = \nendmodule",
		"module m (input enum { A, B\nendmodule",
		"module m; for (genvar i = 0; i < $bits(enum { A\nendmodule",
		"module m; function enum { A f(enum { B\nendmodule",
		"module m; specify (a[ => b) = 1;\nendmodule",
		"module m; initial begin randsequence(s) s : a;\nendmodule",
		"module m; clocking cb @(\nendmodule",
		"module m; covergroup g; cross x, y { function\nendmodule",
		"module m; initial x = " + strings.Repeat("f((", 30) + "a negedge\nendmodule",
		"module m; initial x = " + strings.Repeat("f(", 30) + "a |-> \nendmodule",
		// A macro's argument or parameter list left open (LRM 22.5.1).
		"`define INFO(a,b) $display(a,b)\nmodule m;\n  initial begin\n    `INFO(\"x\", 1\n  end\nendmodule",
		"`define INFO(a,b) $display(a,b)\nmodule m;\n  initial `INFO(\"x\", 1",
		"`define INFO(a,b) $display(a,b)\nmodule m;\n  initial `INFO(\"a, )\", /* ) */ {b,\n  (c)} // )\nendmodule",
		"`define INFO(a,b) $display(a,b)\n`define B `INFO(\"x\", 1\nmodule m;\n  initial `B;\nendmodule",
		"`define F(a, b\nmodule m;\nendmodule",
		"`define P(a) a\n`define L(x) `x(1\nmodule m;\n  initial `L(P)\nendmodule",
		"`define L(x) `x\nmodule m;\n  initial `L(\nendmodule",
		"`define L(x) `x\nmodule m;\n  int a = `L()\nendmodule",
		"`define EQ =\n`define J(a, b) a``b\nmodule m;\n  initial x `J(<, `EQ\nendmodule",
		"module m;\nendmodule\n`define F(a, b",
		"`define F(a, \\\n  b \\\n  = (1\nmodule m;\nendmodule",
	} {
		if !declares(src+after, false) {
			t.Errorf("what follows is lost: %q", src)
		}
	}
}

// Broken input must not cost more than a language server can spare: each of
// these once could, or plausibly could, take quadratic time.
func TestBrokenInputIsFast(t *testing.T) {
	const n = 20000
	for name, src := range map[string]string{
		"openers and wrong closers":  "module m; " + strings.Repeat("(", n) + strings.Repeat("]", n),
		"unclosed before many units": strings.Repeat("module m; x = ( [ {\nendmodule\n", n/10),
		"randsequence":               "module m; initial " + strings.Repeat("randsequence ", n),
		"lines in an open list":      "module m (\n" + strings.Repeat("logic a\n", n),
		"triple quotes":              "module m;\n" + strings.Repeat("\"\"\"\n", n/10),
		"unclosed macro uses":        "`define F(a) a\nmodule m;\n" + strings.Repeat("initial `F(x, [\n", n),
		"unclosed define lists":      strings.Repeat("`define F(a, b\nmodule m; endmodule\n", n/10),
		// Each level was once read two or three times over.
		"nested call arguments": "module m;\n" + strings.Repeat("initial x = "+strings.Repeat("f((", 200)+"a negedge\n", 20),
	} {
		start := time.Now()
		declares(src, false)
		if d := time.Since(start); d > 5*time.Second {
			t.Errorf("%s: %v", name, d)
		}
	}
}

// An unfinished item does not take a later procedural block or function with
// it. Most of what is left is an unfinished generate construct, which those do
// belong in.
func TestDamageDoesNotReachLaterBlocks(t *testing.T) {
	const limit = 63
	lost := 0
	for _, damaged := range damagedItems() {
		toks, _ := preprocessor.Preprocess("r.sv", "module m;\n  "+damaged+"\n  always_comb a = b;\n  function void zz_f(); endfunction\nendmodule\n", nil)
		f, _ := Parse("r.sv", toks)
		found := false
		for _, d := range f.Decls {
			if c, ok := d.(*ast.Container); ok {
				for _, b := range c.Body {
					if fn, ok := b.(*ast.Function); ok && fn.Name == "zz_f" {
						found = true
					}
				}
			}
		}
		if !found {
			lost++
		}
	}
	if lost > limit {
		t.Errorf("the later function was lost %d times, at most %d allowed", lost, limit)
	}
}

// damagedItems is each of probeItems cut off after, and without, each token.
func damagedItems() []string {
	var out []string
	for _, item := range probeItems {
		toks, _ := lexer.Lex(item)
		for _, tok := range toks {
			if tok.Text != "" {
				end := tok.Character + len(tok.Text)
				out = append(out, item[:end], item[:tok.Character]+item[end:])
			}
		}
	}
	return out
}

var probeItems = map[string]string{
	"decl": "logic [7:0] a = 8'h1, b [2];", "net": "wire logic signed [3:0] w = a;", "param": "localparam int P = (1 + 2);",
	"typedef": "typedef struct packed { logic a; } s_t;", "enum": "typedef enum logic [1:0] { A, B[2], C } e_t;",
	"assign": "assign x = f(a, {b, c}) ? d[1:0] : '0;", "always": "always_ff @(posedge clk) begin if (a) q <= d; else q <= '0; end",
	"inst": "sub #(.W(8)) u0 (.a(x), .b(y[0]), .*);", "gate": "and #1 g0 (o, a, b);", "func": "function automatic int f(int a); return a; endfunction",
	"task": "task t(input a); @(a); endtask", "genfor": "for (genvar i = 0; i < 4; i++) begin : g assign x[i] = y; end",
	"genif": "if (P) begin : h logic z; end else begin logic y; end", "case": "case (P) 1: assign a = b; default: ; endcase",
	"modinst": "clocking cb @(posedge clk); input a; endclocking", "cover": "covergroup cg; coverpoint a { bins x = {1}; } endgroup",
	"prop": "property p; @(posedge clk) a |-> b; endproperty", "assert": "assert property (@(posedge clk) a) else $error(\"x\");",
	"specify": "specify specparam t = 1; (a => b) = t; $setup(d, posedge clk, 1); endspecify",
	"dpi":     "import \"DPI-C\" context function int c(input int a);", "initial": "initial begin randsequence(main) main : a b; a : {}; b : {}; endsequence end",
	"str": "string s = \"abc\";", "attr": "(* keep *) logic k;", "let": "let l(a) = a + 1;", "defparam": "defparam u0.W = 2;",
}

// The line after an unfinished one is still read as what it is.
func TestUnfinishedLineKeepsTheNext(t *testing.T) {
	for _, line := range []string{
		"logic [", "sub #(", "sub u0 (.a(x),", "assign", "assign x =", "assign x = a +", "and #",
		"localparam int P = (", "wire logic signed [3:", "assert property (@(posedge clk)", "let l(", "(* keep",
		"always @(* y = a;", "assert property (@(posedge c) @(*) a ##1 b |->", "assert property ((@(*) a intersect b |=>", "assert property (not (@( *) a within b #-#", "assert property (a |-> (@(*) a ##1 b |->", "assert property (@(posedge c) @(*) a |->", "assert property ((@(*) a |=> b) or", "assert property (not (@(*) a #-#", "assert property (a |-> (@( *) a |->", "assert property (strong(a and @(*", "assert property (a ##1 @(posedge c) @( *", "assert property ((a and @(*) b) |->", "assert property (a or @(*) b |->", "assert property (first_match((@( *", "assert property (not (@(*) a", "assert property (a intersect (@( *) b", "assert property ((((@(*) a", "assert property (@(posedge c) @(*", "assert property ((@(posedge c) @( *) a) |->", "assert property (a until @(*", "assert property (nexttime [2] @( *", "assert property (always [1:2] @(*", "assert property (accept_on (r) @( *", "assert property (a within @(* ", "assert property (a |-> (@(*", "assert property (a intersect @( *", "assert property (first_match(@(*", "assert property ((@(*) a, r = 1", "assert property (a |-> @(*", "assert property (a |=> @( *", "assert property (disable iff (r) @(*", "assert property (not @( *) ", "assert property (if (r) @(* a else @( *", "assert property (@(posedge clk) $rose(a, @*));", "assert property (@(posedge clk) $past(a, 1, 1, @*) == a);", "initial begin @( * ) y = a; @(* y = b; end", "x.", "virtual ifc #( e;", "typedef virtual ifc #( t;", "typedef virtual",
		"sub #(.A(1), u0 (", "sub #(1,) u0 (.a(x),", "sub u0 (.a(x), ,", "s_t q = '{logic [3:", "s_t q = '{logic [3:0]:", "s_t q = '{x:", "s_t q = '{x: 1,", "sub #(.A(1),) u0 (p, q,);",
		"bind", "bind leaf", "bind leaf :", "bind leaf : a", "bind leaf : a,", "bind leaf : a.", "bind $root", "bind $root.", "bind $root.top.u", "bind top.u[", "bind top.u[1", "bind leaf chk", "bind leaf chk c", "bind leaf chk #(", "bind leaf chk #(1", "bind leaf chk #(1) c (", "bind leaf : a, chk c (.a(x),",
	} {
		for _, next := range []string{"logic zz_x;", "logic [3:0] zz_x;"} {
			if !declares("module m;\n  "+line+"\n  "+next+"\nendmodule\n", true) {
				t.Errorf("%q takes %q with it", line, next)
			}
		}
	}
}

// A type parameter's default may be written on the line after its "=" (LRM
// A.2.1.1 type_assignment), but a declaration there, which names what it
// declares, still ends the unfinished "=" before it.
func TestUnfinishedTypeDefaultKeepsTheNext(t *testing.T) {
	for _, line := range []string{
		"localparam type T =", "parameter type T =", "localparam type T = int, U =",
		"localparam P =", "localparam type T = logic [", "localparam type T = logic [3:",
	} {
		for _, next := range []string{
			"logic zz_x;", "int zz_x;", "int unsigned zz_x;", "logic [3:0] zz_x;",
			"bit signed [1:0] [3:0] zz_x;", "logic zz_x, zz_y;", "int zz_x = 1;",
		} {
			if (strings.HasSuffix(line, "[") || strings.HasSuffix(line, ":")) && strings.Contains(next, ",") {
				// An open "[" before a list is a gap of its own, as it is
				// after any declaration (docs/roadmap.md).
				continue
			}
			if !declares("module m;\n  "+line+"\n  "+next+"\nendmodule\n", true) {
				t.Errorf("%q takes %q with it", line, next)
			}
		}
	}
}

// An item led by a name, after one lacking its ';', stays in the tree: its
// keyword cannot mark where it starts, so its two names on a new line do.
func TestUnterminatedItemKeepsNamedItem(t *testing.T) {
	nexts := map[string]string{
		"my_t b;": "b", "p::my_t b;": "b", "my_t [1:0] b;": "b",
		"sub b();": "b", "sub #(.W(2)) b();": "b", "logic b;": "b", "int b;": "b",
	}
	for _, line := range []string{
		"logic a", "logic a = 1", "wire a", "my_t a", "my_t [1:0] a", "p::my_t a", "sub s0()",
		"typedef logic t2", "typedef enum {A} t2", "localparam int N = 1", "parameter N = 1",
		"genvar i", "event e", "int q [$]", "string s = \"x\"", "assign c = d", "initial c = 1",
		"initial c <= #1 1", "always @* c = 1", "defparam s0.W = 2", "let f = 1",
		"default disable iff 0", "timeunit 1ns",
		"localparam type T = logic", "parameter type T = int unsigned", "localparam type T = logic signed",
		"localparam type T = logic [3:0]", "localparam type T = my_t", "localparam type T = p::my_t",
		"localparam type T = bit, U = int", "localparam type T = struct packed { logic f; }",
	} {
		for next, name := range nexts {
			src := "module m;\n  " + line + "\n  " + next + "\nendmodule\n"
			toks, _ := preprocessor.Preprocess("r.sv", src, nil)
			f, errs := Parse("r.sv", toks)
			found := false
			ast.Inspect(f, func(n ast.Node) bool {
				switch n := n.(type) {
				case *ast.Variable:
					found = found || n.Name == name
				case *ast.Instantiation:
					for _, i := range n.Instances {
						found = found || i.Name == name
					}
				}
				return !found
			})
			if !found || len(errs) == 0 {
				t.Errorf("%q then %q: kept %v, %d errors", line, next, found, len(errs))
			}
		}
	}
}

func TestUnclosedCallBeforeDeclaration(t *testing.T) {
	for _, tail := range []string{
		"$shortrealtobits( int sentinel;",
		"$bits( int sentinel;",
		"f(1, int sentinel;",
		"f(g( int sentinel;",
		"f( logic [7:0] sentinel;",
	} {
		src := "module m; localparam B = " + tail + " endmodule"
		f, errs := parseSrc(t, src)
		if len(errs) == 0 || len(f.Decls) != 1 {
			t.Fatalf("%s: got %d declarations and %v", src, len(f.Decls), errs)
		}
		m := f.Decls[0].(*ast.Container)
		if m.EndCharacter != strings.Index(src, "endmodule") || len(m.Body) != 2 {
			t.Errorf("%s: module ends at %d with %d items, errors %v", src, m.EndCharacter, len(m.Body), errs)
			continue
		}
		if v, ok := m.Body[1].(*ast.Variable); !ok || v.Name != "sentinel" {
			t.Errorf("%s: lost sentinel, got %+v", src, m.Body[1])
		}
	}
}

func TestUnclosedCallKeepsTypeArgument(t *testing.T) {
	for _, typ := range []string{"logic [7:0]", "int unsigned", "int"} {
		src := "module m; localparam B = $bits(" + typ + ";\nint keep; endmodule"
		f, errs := parseSrc(t, src)
		if len(errs) != 1 || errs[0].Message != `unclosed "("` {
			t.Errorf("%s: expected one unclosed call, got %v", typ, errs)
			continue
		}
		m := f.Decls[0].(*ast.Container)
		if m.EndLine != 1 || m.EndCharacter != len("int keep; ") || len(m.Body) != 2 ||
			m.Body[1].(*ast.Variable).Name != "keep" {
			t.Errorf("%s: lost declaration or module boundary: %s", typ, ast.Dump(f))
		}
		if !strings.Contains(ast.Dump(m), "(call $bits <"+typ+">)") {
			t.Errorf("%s: lost type argument: %s", typ, ast.Dump(m))
		}
	}
}

func TestUnclosedCallKeepsEnclosingBrace(t *testing.T) {
	for _, src := range []string{
		"class c; rand int x; constraint c1 { x < $bits(logic [7:0]; x > 5; } int y; endclass module m; c obj; endmodule",
		"class c; rand int x; constraint c1 { x < $bits(int sentinel; x > 5; } int y; endclass module m; c obj; endmodule",
		"class C; rand int x; extern constraint lim; int y; endclass constraint C::lim { x < $bits(int; x > 5; } module m; C obj; endmodule",
		"class C; rand int x; endclass module m; C obj=new; initial void'(obj.randomize() with (x) { x < $bits(int; x > 5; }); int aftervar; endmodule",
	} {
		f, errs := parseSrc(t, src)
		found := false
		ast.Inspect(f, func(n ast.Node) bool {
			switch c := n.(type) {
			case *ast.Constraint:
				found = strings.Contains(dumpItems(c.Items), "(constraint-expr (> x 5))")
			case *ast.ConstraintBlock:
				found = strings.Contains(dumpItems(c.Items), "(constraint-expr (> x 5))")
			}
			return !found
		})
		if len(errs) == 0 || !found {
			t.Errorf("lost constraint or diagnostic in %q: %v, tree %s", src, errs, ast.Dump(f))
		}
	}
}

func TestUnclosedCallBeforeNextLine(t *testing.T) {
	for _, prefix := range []string{"{f(1;\n", "{f(\n", "{$bits(int;\n", "{2{$bits(logic [7:0];\n", "$bits(\nlogic [2:1]; "} {
		src := "module m; localparam B = " + prefix + "int zz_x; endmodule"
		if !declares(src, true) {
			t.Errorf("lost the declaration after %q", prefix)
		}
	}
	f, errs := parseSrc(t, "module m; localparam B = $bits(\nint unsigned; endmodule")
	if len(errs) == 0 || f.Decls[0].Pos().EndCharacter != len("int unsigned; ") {
		t.Errorf("lost endmodule or diagnostic: %s, %v", ast.Dump(f), errs)
	}
}

func TestUnclosedHeadersKeepFormalAndPort(t *testing.T) {
	f, errs := parseSrc(t, "module m; function int f(int x;\nint y; return x; endfunction bit z; initial z=f(1); endmodule")
	fn := f.Decls[0].(*ast.Container).Body[0].(*ast.Function)
	if len(errs) == 0 || len(fn.Args) != 1 || fn.Args[0].Name != "x" {
		t.Errorf("lost formal or diagnostic: %s, %v", ast.Dump(f), errs)
	}
	f, errs = parseSrc(t, "module m(input int i, logic x;\nbit z; endmodule")
	m := f.Decls[0].(*ast.Container)
	if len(errs) == 0 || len(m.Ports) != 2 || m.Ports[1].Name != "x" {
		t.Errorf("lost port or diagnostic: %s, %v", ast.Dump(f), errs)
	}
}

func TestUnclosedCallBeforeNet(t *testing.T) {
	for _, tc := range []struct{ decl, net, typ, delay string }{
		{"wire n", "", "wire", ""},
		{"wire logic n", "wire", "logic", ""},
		{"tri logic signed [3:0] n", "tri", "logic", ""},
		{"wire logic #1 n", "wire", "logic", "1"},
		{"wire logic #(1) n", "wire", "logic", "1"},
		{"wire logic #(1,2,3) n", "wire", "logic", "1,2,3"},
	} {
		for _, gap := range []string{" ", "\n"} {
			src := "module m; localparam B=$bits(" + gap + tc.decl + "; int q; endmodule"
			f, errs := parseSrc(t, src)
			if len(errs) != 1 || errs[0].Message != `unclosed "("` || len(f.Decls) != 1 {
				t.Fatalf("%s: got %d declarations and %v", src, len(f.Decls), errs)
			}
			m := f.Decls[0].(*ast.Container)
			col := strings.Index(src, "endmodule") - strings.LastIndex(src, "\n") - 1
			if len(m.Body) != 3 || m.EndLine != strings.Count(src, "\n") || m.EndCharacter != col {
				t.Errorf("%s: lost module items or boundary: %s, %v", src, ast.Dump(f), errs)
				continue
			}
			n, ok := m.Body[1].(*ast.Variable)
			if !ok || n.Name != "n" || n.NetType != tc.net || n.Type.Name != tc.typ {
				t.Errorf("%s: got net %+v", src, m.Body[1])
				continue
			}
			var delay []string
			for _, d := range n.Delay {
				delay = append(delay, ast.ExprString(d))
			}
			if strings.Join(delay, ",") != tc.delay {
				t.Errorf("%s: got delay %v, want %s", src, delay, tc.delay)
			}
			if q, ok := m.Body[2].(*ast.Variable); !ok || q.Name != "q" || q.Type.Name != "int" {
				t.Errorf("%s: got variable %+v", src, m.Body[2])
			}
		}
	}
}

func TestStrengthListRecovery(t *testing.T) {
	for _, item := range []string{"wire (strong1) n;", "wire (strong1,weak0,pull1) n=1;", "wire (strong1,) n;", "wire (strong1 n;"} {
		src := "module m; " + item + " int zz_x; endmodule"
		if _, errs := parseSrc(t, src); len(errs) != 1 || !declares(src, true) {
			t.Errorf("%s: expected one error and the next declaration, got %+v", src, errs)
		}
	}
}
