package elab

import (
	"strings"
	"testing"
)

// What a type parameter an instance may override decides about a net's data
// type (LRM 6.7.1) or an enum's base type (LRM 6.19 footnote 19) is checked for
// each instance, with the type it is given, and again for a class
// specialization.
func TestTypeParameterDeclarationsPerInstance(t *testing.T) {
	const net = `
module sub #(parameter type T = logic);
  wire T [1:0] w;
  wire T x;
  typedef struct packed { T a; } p_t;
  wire p_t y;
endmodule
`
	const enum = `
module sub #(parameter type T = logic);
  typedef enum T {A, B} e_t;
  e_t e;
endmodule
`
	for _, c := range []struct {
		name, src string
		want      int
		contains  string
	}{
		{"net, default 4-state", net + "module top; sub u (); endmodule", 0, ""},
		{"net, 4-state override", net + "module top; sub #(.T(reg)) u (); endmodule", 0, ""},
		{"net, 2-state override", net + "module top; sub #(.T(bit)) u (); endmodule", 3, "4-state integral"},
		{"net, 2-state default as the top", strings.Replace(net, "T = logic", "T = bit", 1), 3, "4-state integral"},
		{"net, two instances, one wrong", net + "module top; sub u1 (); sub #(.T(int)) u2 (); endmodule", 3, "4-state integral"},
		{"enum, default integral", enum + "module top; sub u (); endmodule", 0, ""},
		{"enum, integral override", enum + "module top; sub #(.T(bit [3:0])) u (); endmodule", 0, ""},
		{"enum, real override", enum + "module top; sub #(.T(real)) u (); endmodule", 1, "must be an integer atom or vector type"},
		{"enum, real default as the top", strings.Replace(enum, "T = logic", "T = real", 1), 1, "must be an integer atom or vector type"},
		{"enum, string override", enum + "module top; sub #(.T(string)) u (); endmodule", 1, "must be an integer atom or vector type"},
		{"enum class, default real", "class C #(type T = real); typedef enum T {A} e_t; e_t e; endclass module top; C c; endmodule", 1, "must be an integer atom or vector type"},
		{"enum class, real given", "class C #(type T = logic); typedef enum T {A} e_t; e_t e; endclass module top; C #(real) c; endmodule", 1, "must be an integer atom or vector type"},
		{"enum class, integral given", "class C #(type T = real); typedef enum T {A} e_t; e_t e; endclass module top; C #(int) c; endmodule", 0, ""},
		{"enum, member values overflow a 1-bit override", "module sub #(parameter type T = logic [1:0]); typedef enum T {A, B, C} e_t; e_t e; endmodule module top; sub #(.T(logic)) u (); endmodule", 1, "does not fit the base type"},
		{"enum, member values fit the default", "module sub #(parameter type T = logic [1:0]); typedef enum T {A, B, C} e_t; e_t e; endmodule module top; sub u (); endmodule", 0, ""},
		{"enum, x value with a 2-state override", "module sub #(parameter type T = logic [3:0]); typedef enum T {P = 4'bxxxx, Q = 1} e_t; e_t e; endmodule module top; sub #(.T(bit [3:0])) u (); endmodule", 1, "x or z value"},
		{"enum, packed struct given", "typedef struct packed { logic [1:0] a; } s_t; " + enum + "module top; sub #(.T(s_t)) u (); endmodule", 1, "integer atom or vector type"},
		{"enum, enum given", "typedef enum logic [1:0] {Z0, Z1} z_t; " + enum + "module top; sub #(.T(z_t)) u (); endmodule", 1, "integer atom or vector type"},
		{"enum, integer atom given a dimension", "module sub #(parameter type T = logic); typedef enum T [3:0] {A} e_t; e_t e; endmodule module top; sub #(.T(int)) u (); endmodule", 1, "integer atom or vector type"},
		{"enum class, default chained to an earlier parameter", "class C #(type A = int, type B = A); typedef enum B {X, Y} e_t; e_t e; endclass module top; C #(real) c; endmodule", 1, "integer atom or vector type"},
		{"enum class, default chained, integral given", "class C #(type A = int, type B = A); typedef enum B {X, Y} e_t; e_t e; endclass module top; C #(logic [3:0]) c; endmodule", 0, ""},
		{"enum, type parameter with a dimension, default", "module sub #(parameter type T = logic); typedef enum T [3:0] {A, B} e_t; e_t e; endmodule module top; sub u (); sub #(.T(bit)) v (); endmodule", 0, ""},
		{"enum, type parameter with a dimension, real given", "module sub #(parameter type T = logic); typedef enum T [3:0] {A, B} e_t; e_t e; endmodule module top; sub #(.T(real)) v (); endmodule", 1, "integer atom or vector type"},
		{"net port, 2-state override", "module sub #(parameter type T = logic) (input wire T [1:0] p, output wire T q); endmodule module top; wire [1:0] x; wire y; sub #(.T(bit)) u (.p(x), .q(y)); endmodule", 2, "4-state integral"},
		{"net port, default", "module sub #(parameter type T = logic) (input wire T [1:0] p, output wire T q); endmodule module top; wire [1:0] x; wire y; sub u (.p(x), .q(y)); endmodule", 0, ""},
		{"type default with a packed dimension", "module sub #(parameter type T = logic, parameter type U = T [1:0]); wire U a; endmodule module top; sub u (); sub #(.T(bit)) v (); endmodule", 1, "4-state integral"},
		{"enum, base built on a value parameter, values fit the instance", "module m #(parameter int N = 4); localparam type L = logic [N-1:0]; typedef enum L {A = 8'h80, B} e_t; e_t e; typedef enum bit [N-1:0] {C = 15, D} f_t; f_t f; endmodule module top; m #(.N(8)) u (); endmodule", 0, ""},
		{"enum, base built on a value parameter, values overflow the instance", "module m #(parameter int N = 8); typedef enum bit [N-1:0] {C = 15, D} f_t; f_t f; endmodule module top; m #(.N(4)) u (); endmodule", 1, "does not fit the base type"},
		{"enum, vector base with a dimension", "module top #(parameter type T = logic [1:0]); typedef enum T [3:0] {P = 5, Q} f_t; f_t f; endmodule", 1, "must be an integer atom or vector type"},
	} {
		_, ds := elaborate(t, c.src, Options{CheckAssignments: true})
		n := 0
		for _, d := range ds {
			if c.contains != "" && strings.Contains(d.Message, c.contains) {
				n++
			}
		}
		if n != c.want || (c.want == 0 && len(ds) != 0) {
			t.Errorf("%s: want %d errors containing %q, got %v", c.name, c.want, c.contains, ds)
		}
	}
}

// The type supplied to an instance decides whether the selected object
// is dynamic (LRM 6.23, 23.10).
func TestTypeOperatorDynamicOverride(t *testing.T) {
	const src = `typedef int D[];
typedef int F[2];
module m #(parameter type T=F);
  T d;
  var type(d[0]) a;
endmodule
module top; %s endmodule`
	for _, tc := range []struct {
		def, instances string
		want           int
	}{
		{"F", "m #(F) f(); m #(D) d();", 1},
		{"D", "m #(F) f();", 0},
		{"D", "m d();", 1},
	} {
		input := strings.Replace(strings.Replace(src, "T=F", "T="+tc.def, 1), "%s", tc.instances, 1)
		_, ds := elaborate(t, input, Options{CheckAssignments: true})
		if len(ds) != tc.want || len(ds) > 0 && (ds[0].Clause != "6.23" || !strings.Contains(ds[0].Message, "dynamic object")) {
			t.Errorf("default %s, %s: want %d dynamic element errors, got %v", tc.def, tc.instances, tc.want, ds)
		}
	}
}

// A comparison in a generate header belongs to the enclosing instance.
// Only the supplied dynamic array has an illegal element reference (LRM 6.23).
func TestTypeComparisonDynamicOverride(t *testing.T) {
	for _, item := range []string{
		"if (E) begin : g end",
		"case (E) 1: begin : g end endcase",
		"case (type(q[0])) type(int): begin : g end endcase",
		"for (genvar i=E; i<2; i++) begin : g end",
		"for (genvar i=0; i<1 && E; i++) begin : g end",
		"for (genvar i=0; i<1; i=i+(E ? 1:2)) begin : g end",
		"localparam bit P = E;",
		"wire w; assign w = E;",
		"bit v; initial v = E;",
		"initial if (1) ; else if (E) ;",
	} {
		body := strings.ReplaceAll(item, "E", "(type(q[0]) == type(int))")
		for _, tc := range []struct {
			def, actual string
			want        int
		}{{"F", "D", 1}, {"D", "F", 0}} {
			src := "typedef int D[]; typedef int F[2]; module m #(type T=" + tc.def + "); T q; " +
				"localparam bit Whole = type(q) == type(T); " + body +
				" endmodule module top; m #(" + tc.actual + ") u(); endmodule"
			_, ds := elaborate(t, src, Options{CheckAssignments: true})
			if len(ds) != tc.want || len(ds) > 0 && (ds[0].Clause != "6.23" || !strings.Contains(ds[0].Message, "dynamic object")) {
				t.Errorf("%s with %s: want %d dynamic element errors, got %v", body, tc.actual, tc.want, ds)
			}
		}
	}
}

// An array method's iterator can hide a dynamic array or itself be
// dynamic after specialization (LRM 7.12, 6.23).
func TestTypeComparisonIteratorOverride(t *testing.T) {
	for _, tc := range []struct {
		call    string
		dynamic bool
	}{
		{"fixed.sum(q) with (type(q[0]) == type(bit))", false},
		{"fixed.sum with (type(item[0]) == type(bit))", false},
		{"fixed.sum with (type(q[0]) == type(int))", true},
		{"a.sum with (type(item[0]) == type(int))", true},
		{"a.sum(row) with (fixed.sum(x) with (type(row[0]) == type(int)))", true},
		{"a.sum(row) with (fixed.sum(row) with (type(row[0]) == type(bit)))", false},
	} {
		for _, context := range []string{
			"if (type(E) == type(bit)) begin : g end",
			"initial if (0) begin if (type(E) == type(bit)) ; end",
			"initial b = E;",
		} {
			body := strings.Replace(context, "E", tc.call, 1)
			if context == "initial b = E;" {
				body = strings.Replace(body, ".sum", ".find_index", 1)
			}
			for _, actual := range []string{"D", "F"} {
				src := "typedef int F[2]; typedef int D[]; module m #(type T=F); " +
					"T item, q, a[3]; int fixed[2], b[$]; " + body +
					" endmodule module top; m #(" + actual + ") u(); endmodule"
				_, ds := elaborate(t, src, Options{CheckAssignments: true})
				want := 0
				if tc.dynamic && actual == "D" {
					want = 1
				}
				if len(ds) != want || len(ds) > 0 && ds[0].Clause != "6.23" {
					t.Errorf("%s with %s: want %d dynamic element errors, got %v", body, actual, want, ds)
				}
			}
		}
	}
}

// The actual array type also matters inside the receiver of a member
// selection, where the outer expression is a bit (LRM 6.23).
func TestTypeComparisonReceiverOverride(t *testing.T) {
	for actual, want := range map[string]int{"D": 1, "F": 0} {
		src := `typedef int D[]; typedef int F[2];
		module m #(type T=F);
			T q;
			typedef struct packed { bit x; } S;
			function S f(bit y); return '{y}; endfunction
			initial if (f(type(q[0]) == type(int)).x) ;
		endmodule
		module top; m #(` + actual + `) u(); endmodule`
		_, ds := elaborate(t, src, Options{CheckAssignments: true})
		if len(ds) != want || len(ds) > 0 && ds[0].Clause != "6.23" {
			t.Errorf("%s: want %d errors, got %v", actual, want, ds)
		}
	}
}
