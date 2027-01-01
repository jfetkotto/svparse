package sema

import (
	"strings"
	"testing"

	"github.com/jfetkotto/svparse/v2/diag"
)

// A dimension must be constant whether or not anything uses the declaration.
func TestDimensionNamesAreConstant(t *testing.T) {
	for _, c := range []struct {
		body string
		bad  int
	}{
		{"int x; logic [x-1:0] v;", 1},
		{"int x; int a [x];", 1},
		{"int x; typedef logic [x:0] t;", 1},
		{"wire w; logic [w:0] v;", 1},
		{"sub s (); logic [s.P-1:0] v;", 1},
		{"parameter int N = 4; logic [N-1:0] v; int a [N], q [$], d [], h [int];", 0},
		{"logic [7:0] x; logic [$bits(x)-1:0] v;", 0},
		{"localparam int N = 4; logic [$clog2(N)-1:0] v;", 0},
		{"i b (); logic [b.P-1:0] v;", 0},
		{"logic [-1:0] v; logic ['1:0] w; logic [3:\"s\"] x; int a [4'hF];", 0},
	} {
		m, _ := model(t, "interface i; localparam int P = 4; endinterface\nmodule sub; localparam int P = 4; endmodule\nmodule m; "+c.body+" endmodule")
		var got []diag.Diagnostic
		for _, d := range m.CheckNames() {
			if d.Code == diag.CodeNotConstant {
				got = append(got, d)
			}
		}
		if len(got) != c.bad {
			t.Errorf("%q: want %d, got %v", c.body, c.bad, got)
		}
	}
}

// A bound is an integer with no unknown bits, and a size is positive.
func TestDimensionValues(t *testing.T) {
	for _, c := range []string{
		"logic [1.5:0] v;", "logic ['x:0] v;", "logic [4'b1x:0] v;", "logic [null:0] v;",
		"logic [10ns:0] v;", "int a [1.5];", "int a [0];", "int a [-1];", "int a ['z];",
	} {
		m, _ := model(t, "module m; "+c+" endmodule")
		if ds := m.CheckNames(); len(ds) != 1 || ds[0].Code != diag.CodeInvalidType {
			t.Errorf("%q: want one invalid-type, got %v", c, ds)
		}
	}
}

// A module, or an instance of one, is not a value (LRM 23.6).
func TestModuleAsValue(t *testing.T) {
	for _, src := range []string{
		"module m; int a; initial a = m; endmodule",
		"module m; initial $display(m); endmodule",
		"module s; endmodule\nmodule m; int a; s u (); initial a = u; endmodule",
	} {
		m, _ := model(t, src)
		if ds := m.CheckNames(); len(ds) != 1 || ds[0].Code != diag.CodeInvalidExpression {
			t.Errorf("%q: want one invalid-expression, got %v", src, ds)
		}
	}
}

// A name written as a type must be one, an enum's base included.
func TestNamesWrittenAsTypes(t *testing.T) {
	for src, want := range map[string]int{
		"module m; typedef enum num_t { A } e; endmodule":                            1,
		"module m; enum num_t { A } v; endmodule":                                    1,
		"module m; typedef enum { a, d } e; d val; endmodule":                        1,
		"module m; int x; x val; endmodule":                                          1,
		"module m; typedef bit [3:0] num_t; typedef enum num_t { A } e; endmodule":   0,
		"package p; typedef int T; endpackage module m; import p::*; T T; endmodule": 0,
	} {
		m, _ := model(t, src)
		if ds := m.CheckNames(); len(ds) != want {
			t.Errorf("%q: want %d, got %v", src, want, ds)
		}
	}
}

// A member, iterator or property that shares a module's name is not the module.
func TestModuleNameElsewhere(t *testing.T) {
	m, _ := model(t, `module data; endmodule
module m;
  typedef struct { int data; } s_t;
  class c; rand int data; endclass
  s_t v, q[$], r[$]; c o;
  initial begin
    v = '{data: 1};
    r = q.find(data) with (data.data > 0);
    o = new;
    void'(o.randomize(data));
    void'(o.randomize() with { data > 0; });
  end
endmodule`)
	if ds := m.CheckNames(); len(ds) != 0 {
		t.Errorf("got %v", ds)
	}
}

// A name may be given once in a struct, modport, coverpoint or randsequence,
// and an ANSI port not declared again in the body.
func TestRepeatedNames(t *testing.T) {
	for _, src := range []string{
		"module m; typedef struct { int i; int i; } s; endmodule",
		"module m; union { logic b; logic b; } u; endmodule",
		"interface i; int a; modport p(input a, input a); endinterface",
		"module m; int a; covergroup g; coverpoint a { bins b = {0}; bins b = {1}; } endgroup endmodule",
		"module m; initial randsequence (main) main : first; main : first; first : { $display(1); }; endsequence endmodule",
		"module m(output reg [7:0] mem); reg [7:0] mem [256]; endmodule",
		"module m(input a); wire a; endmodule",
		"module m(input a, b); wire b; endmodule",
	} {
		m, _ := model(t, src)
		if ds := append(m.Diagnostics(), m.CheckNames()...); len(ds) != 1 || ds[0].Code != diag.CodeDuplicateDeclaration {
			t.Errorf("%q: want one duplicate, got %v", src, ds)
		}
	}
	m, _ := model(t, "module m(a, b); output a; reg a; input b; wire b; endmodule")
	if ds := append(m.Diagnostics(), m.CheckNames()...); len(ds) != 0 {
		t.Errorf("non-ANSI: got %v", ds)
	}
}

// An out-of-block method needs its extern prototype, and an extern one a body;
// an interface class's methods need implementing (LRM 8.24, 8.26.5).
func TestClassMethodDeclarations(t *testing.T) {
	for src, want := range map[string]int{
		"class c; extern function void f(); endclass function void c::f(); endfunction":                                                                                 0,
		"class c; endclass function void c::f(); endfunction":                                                                                                           1,
		"class c; extern function void f(); endclass":                                                                                                                   1,
		"interface class i; pure virtual function void f(); endclass class c implements i; endclass":                                                                    1,
		"interface class i; pure virtual function void f(); endclass class c implements i; virtual function void f(); endfunction endclass":                             0,
		"interface class i; pure virtual function void f(); endclass class b implements i; virtual function void f(); endfunction endclass class c extends b; endclass": 0,
	} {
		m, _ := model(t, src)
		n := len(m.CheckNames()) + len(m.CheckStatements())
		if n != want {
			t.Errorf("%q: want %d, got %d", src, want, n)
		}
	}
}

// A function with arguments to give is not named alone (LRM 13.3), and a
// non-void function outside a class is called with parentheses (LRM 13.5.5).
func TestBareFunctionNames(t *testing.T) {
	for src, want := range map[string]int{
		"module m; int a; function int f(int v); return v; endfunction initial a = f; endmodule":     1,
		"module m; int a; function int f(int v); return v; endfunction initial a = f(1); endmodule":  0,
		"module m; int a; function int f(int v = 1); return v; endfunction initial a = f; endmodule": 0,
		"module m; int a; function int f(); return 1; endfunction initial a = f; endmodule":          1,
		"module m; function int f(int v); f = v; if (v > 0) f = f + 1; endfunction endmodule":        0,
		"module m; int a; function int f(int v); return v; endfunction initial a = f(f); endmodule":  1,
	} {
		m, _ := model(t, src)
		if n := len(m.CheckNames()); n != want {
			t.Errorf("%q: want %d, got %d", src, want, n)
		}
	}
}

// A value on its own is not a statement; a call without parentheses is.
func TestValueAsStatement(t *testing.T) {
	for src, want := range map[string]int{
		"module m; int x; initial x; endmodule":                         1,
		"module m; localparam P = 1; initial P; endmodule":              1,
		"module m; task t; endtask initial t; endmodule":                0,
		"module m; function void f(); endfunction initial f; endmodule": 0,
		"module m; initial begin : b end initial b; endmodule":          0,
	} {
		m, _ := model(t, src)
		if n := len(m.CheckNames()); n != want {
			t.Errorf("%q: want %d, got %d", src, want, n)
		}
	}
}

// A method overriding a virtual one keeps its arguments and return type (LRM
// 8.20).
func TestVirtualOverrides(t *testing.T) {
	const base = "class b; virtual function void h(int a); endfunction virtual function b g(); return null; endfunction endclass "
	for src, want := range map[string]int{
		base + "class d extends b; virtual function void h(int a); endfunction endclass":                                          0,
		base + "class d extends b; function void h(int a); endfunction virtual function d g(); return null; endfunction endclass": 0,
		base + "class d extends b; virtual function int h(int a); return 0; endfunction endclass":                                 1,
		base + "class d extends b; virtual function void h(int x); endfunction endclass":                                          1,
		base + "class d extends b; virtual function void h(); endfunction endclass":                                               1,
		base + "class d extends b; virtual function void h(output int a); endfunction endclass":                                   1,
		"class b; function void h(int a); endfunction endclass class d extends b; function void h(int x); endfunction endclass":   0,
	} {
		m, _ := model(t, src)
		if n := len(m.CheckStatements()); n != want {
			t.Errorf("%q: want %d, got %d", src, want, n)
		}
	}
}

// In "randomize() with { }" the object's members are visible, and what else is
// named must be declared (LRM 18.7).
func TestInlineConstraintNames(t *testing.T) {
	const pre = "class c; rand int x; endclass module m; c o; int y, r; initial "
	for src, want := range map[string]int{
		pre + "r = o.randomize() with { x > y; }; endmodule":                                                                                   0,
		pre + "r = o.randomize() with { x > zz; }; endmodule":                                                                                  1,
		pre + "r = o.randomize() with (x) { x > y; }; endmodule":                                                                               0,
		pre + "r = std::randomize(y) with { y > zz; }; endmodule":                                                                              1,
		"class b; rand int u; endclass class c extends b; endclass module m; c o; int r; initial r = o.randomize() with { u > 0; }; endmodule": 0,
		"class c extends uvm_object; endclass module m; c o; int r; initial r = o.randomize() with { anything > 0; }; endmodule":               0,
	} {
		m, _ := model(t, src)
		if n := len(m.CheckNames()); n != want {
			t.Errorf("%q: want %d, got %v", src, want, m.CheckNames())
		}
	}
}

// type() takes no hierarchical name (LRM 6.23).
func TestNoHierarchyInTypeOperator(t *testing.T) {
	for src, want := range map[string]int{
		"module c; int v; endmodule module m; c u(); typedef type(u.v) t; endmodule": 1,
		"module m; int v; typedef type(m.v) t; endmodule":                            1,
		"module m; struct { int a; } s; typedef type(s.a) t; endmodule":              0,
	} {
		mm, _ := model(t, src)
		if n := len(mm.CheckNames()); n != want {
			t.Errorf("%q: want %d, got %v", src, want, mm.CheckNames())
		}
	}
}

// Type operands may use a runtime index on a fixed array (LRM 6.23).
func TestTypeOperatorDynamicElement(t *testing.T) {
	for expr, want := range map[string]int{
		"rows[0]": 1, "rows[i][3:0] + 1": 1, "fixed[rows[0]]": 1,
		"q[0]": 1, "assoc[i]": 1, "fixed[i]": 0, "fixed[i][2]": 0,
	} {
		m, _ := model(t, "module m; int i; logic [5:0] rows[], fixed[2], q[$], assoc[int]; var type("+expr+") v; endmodule")
		ds := m.CheckNames()
		if len(ds) != want || len(ds) > 0 && (ds[0].Code != diag.CodeInvalidExpression || ds[0].Clause != "6.23") {
			t.Errorf("type(%s): want %d dynamic element errors, got %v", expr, want, ds)
		}
	}
}

// A static member belongs to the class and needs no object (LRM 8.9, 8.19, 6.23).
func TestTypeOperatorProperty(t *testing.T) {
	m, _ := model(t, "class C; int field; static int shared; endclass module m; C obj; var type(obj.field) a; var type(obj.shared) b; endmodule")
	if ds := m.CheckNames(); len(ds) != 1 || ds[0].Code != diag.CodeInvalidExpression || ds[0].Clause != "6.23" {
		t.Errorf("want one dynamic object diagnostic, got %v", ds)
	}
}

// Comparisons are constant, but neither operand is evaluated (LRM 6.23).
func TestTypeComparisonDynamicElement(t *testing.T) {
	for expr, want := range map[string]int{
		"type(q[0]) == type(int)":               1,
		"type(int) !== type((q[0]))":            1,
		"type(q[0] + int'(1)) != type(int)":     1,
		"type($bits(type(q[0]))) === type(int)": 1,
		"type(q[0]) == type(q[1])":              2,
		"type(q) == type(q)":                    0,
		"type(fixed[i]) == type(int)":           0,
	} {
		for _, context := range []string{
			"localparam bit P = E;", "wire w = E;", "initial if (E) begin : g end", "if (E) begin : g end",
		} {
			stmt := strings.Replace(context, "E", expr, 1)
			m, _ := model(t, "module m; int i, q[], fixed[2]; "+stmt+" endmodule")
			ds := m.CheckNames()
			if len(ds) != want {
				t.Errorf("%s: want %d errors, got %v", stmt, want, ds)
			}
			for _, d := range ds {
				if d.Code != diag.CodeInvalidExpression || d.Clause != "6.23" {
					t.Errorf("%s: unexpected diagnostic %v", stmt, d)
				}
			}
		}
	}
}

// The iterator shadows an outer array only inside the with clause (LRM 7.12, 6.23).
func TestTypeComparisonIterator(t *testing.T) {
	for call, want := range map[string]int{
		"a.find with (type(item[0]) == type(bit))":              0,
		"a.find(q) with (type(q[0]) == type(bit))":              0,
		"a.find with (type(q[0]) == type(int))":                 1,
		"rows.find_index(row) with (type(row[0]) == type(int))": 1,
	} {
		m, _ := model(t, "module m; int item[], q[], a[3], rows[2][], b[$]; initial b = "+call+"; endmodule")
		if ds := m.CheckNames(); len(ds) != want || len(ds) > 0 && ds[0].Clause != "6.23" {
			t.Errorf("%s: want %d errors, got %v", call, want, ds)
		}
	}
}

// A member selection still contains the type operands in its receiver
// (LRM 6.23), even through a chain of member and index selections.
func TestTypeComparisonReceiver(t *testing.T) {
	for dims, want := range map[string]int{"[]": 1, "[2]": 0} {
		m, _ := model(t, "module m; int q"+dims+`;
			typedef struct packed { bit x; } S;
			typedef struct packed { S [1:0] a; } R;
			function R f(bit y); return '{a: {2{y}}}; endfunction
			if (f(type(q[0]) == type(int)).a[0].x) begin : yes int good; end
		endmodule`)
		ds := m.CheckNames()
		if len(ds) != want || len(ds) > 0 && ds[0].Clause != "6.23" {
			t.Errorf("q%s: want %d errors, got %v", dims, want, ds)
		}
	}
}
