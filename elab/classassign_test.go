package elab

import (
	"slices"
	"testing"
)

// errorLines elaborates src with the assignment checks and returns the lines,
// counted from 1, that have an error.
func errorLines(t *testing.T, src string) []int {
	t.Helper()
	_, ds := elaborate(t, src, Options{Tops: []string{"top"}, CheckAssignments: true})
	var lines []int
	for _, d := range ds {
		if !slices.Contains(lines, d.Range.Line+1) {
			lines = append(lines, d.Range.Line+1)
		}
	}
	slices.Sort(lines)
	return lines
}

// Assignments in classes, packages and the compilation unit are checked as
// those of modules are (LRM 6.22.3, 8.4); a parameterized class once for each
// specialization the design names, with its parameters' values (LRM 8.25).
// The lines are those slang reports.
func TestClassAssignmentsAreChecked(t *testing.T) {
	for name, tc := range map[string]struct {
		src  string
		want []int
	}{
		"class body": {`interface ifc; logic s; endinterface
class k; endclass
typedef enum {A, B} e_t;
class C;
  k o = 5;
  virtual ifc x;
  e_t e = 1;
  string str = k'(null);
  function void m();
    x = 3;
    o = 1;
    e <= B;
  endfunction
endclass
module top; C c = new; endmodule`, []int{5, 7, 8, 10, 11}},
		"package and unit": {`class k; endclass
package p;
  class pk; endclass
  function void f(); pk o; o = 3; endfunction
  pk v = 4;
endpackage
k uk = 5;
module top; endmodule`, []int{4, 5, 7}},
		"specializations": {`typedef enum {A, B} e_t;
class P #(type T = int);
  T v;
  e_t pe = 1;
  function void m(); e_t q; q = v; endfunction
endclass
module top;
  P #(int) p1 = new;
  P #(e_t) p2 = new;
endmodule`, []int{4, 5}},
		"unused generic class": {`class P #(type T = int);
  T v;
  function void m(); string q; q = v; endfunction
endclass
module top; endmodule`, nil},
		"derived type argument": {`class base; endclass
class d extends base; endclass
class P #(type T = base);
  base b;
  function void f(T x); b = x; endfunction
endclass
module top; P #(d) p; endmodule`, nil},
		"other specializations": {`class E #(type T = int);
  T d;
  function T get(); return d; endfunction
  function void put(T x); d = x; endfunction
  function void show();
    E #(string) se;
    E #(int) ie;
    string s;
    int i;
    s = se.get();
    i = ie.get();
    se.put("x");
    ie.put(3);
    i = this.get();
  endfunction
endclass
module top;
  E #(int) a;
  E #(string) b;
endmodule`, []int{14}},
		"handles and strings": {`class base; endclass
class d1 extends base; endclass
class d2 extends base; endclass
class C;
  string t, s;
  base b; d1 x; d2 y; d1 z;
  logic c;
  function void m();
    s = c ? "abc" : t;
    s = c ? t : "x";
    if (b == x) s = t;
    if (x == y) s = t;
    b = c ? x : y;
    z = c ? x : b;
    z = c ? x : null;
  endfunction
endclass
module top; endmodule`, []int{12, 14}},
	} {
		if got := errorLines(t, tc.src); !slices.Equal(got, tc.want) {
			t.Errorf("%s: errors on lines %v, want %v", name, got, tc.want)
		}
	}
}

// A specialization that names itself with ever larger parameters stops.
func TestSpecializationsAreBounded(t *testing.T) {
	src := `class R #(int N = 0);
  R #(N + 1) next;
  int v = N;
endclass
module top; R r; endmodule`
	if got := errorLines(t, src); len(got) != 0 {
		t.Errorf("errors on lines %v", got)
	}
	// Nor one that nests itself in its type argument, or names itself as the
	// default of one.
	src = `class R #(type T = int);
  R #(R #(T)) next;
  T v;
endclass
class S #(type T = S);
  T v;
endclass
class Q #(int N = 0, type T = int);
  Q #(N + 1, Q #(N, T)) next;
  T v;
endclass
typedef R #(R #(R #(R #(int)))) deep_t;
module top; R r; deep_t d; S s; Q q; endmodule`
	if got := errorLines(t, src); len(got) != 0 {
		t.Errorf("errors on lines %v", got)
	}
}

// Two typedefs of one name in different modules are different types, so each
// gives its own specialization of a class, whose body is checked for each,
// whichever module is instantiated first (LRM 8.25: a specialization is its
// parameters, a type parameter told apart by matching types, 6.22.1). The
// same type written two ways is one specialization.
func TestSpecializationsAreTheirParameters(t *testing.T) {
	const cls = `class box #(type T = logic, int N = 1);
  T v;
  function void f(); int k; k = v; endfunction
endclass
`
	const a = "module A; typedef logic [7:0] t_t; box #(t_t) b; endmodule\n"
	const b = "module B; typedef int t_t [2]; box #(t_t) b; endmodule\n"
	for _, top := range []string{
		"module top; A ua(); B ub(); endmodule\n",
		"module top; B ub(); A ua(); endmodule\n",
	} {
		if got := errorLines(t, cls+a+b+top); !slices.Equal(got, []int{3}) {
			t.Errorf("%q: errors on lines %v, want [3]", top, got)
		}
	}
	// One specialization, checked once however its type is named: the error
	// is reported once, not once per spelling of the type.
	src := cls + `module top;
  typedef int w_t [2];
  typedef w_t v_t;
  box #(w_t) x;
  box #(.T(v_t)) y;
  box #(v_t) z;
endmodule
`
	_, ds := elaborate(t, src, Options{Tops: []string{"top"}, CheckAssignments: true})
	if len(ds) != 1 {
		t.Errorf("got %d diagnostics, want 1: %v", len(ds), ds)
	}
}

// A value given to a class parameter with a type is evaluated in the context
// of that type, as an assignment to it (LRM 6.20.2, 10.8, 11.6.1), and one
// declared only signed keeps the size of its value (LRM 6.20.2), also where a
// typedef of the class is named through the specialization.
func TestClassOverrideValues(t *testing.T) {
	src := `module top;
  class C #(int N = 1); typedef logic [N-1:0] t; endclass
  class S #(parameter signed N = 0); typedef logic [$bits(N)-1:0] t; endclass
  localparam int A = $bits(C#(8'hFF + 8'h01)::t);
  localparam int B = $bits(S#(4'd5)::t);
  localparam int D = $bits(C#('1 + 2)::t);
  if (A != 256) begin : bad_a $error("A"); end
  if (B != 4) begin : bad_b $error("B"); end
  if (D != 1) begin : bad_d $error("D"); end
endmodule`
	if _, ds := elaborate(t, src, Options{Tops: []string{"top"}}); len(ds) != 0 {
		t.Errorf("got %v", ds)
	}
}

// The body of a specialization is checked with its parameters' values as the
// specialization gives them: in the context of a parameter's type (LRM 10.8),
// and for one declared only signed, of the size of its value (LRM 6.20.2).
func TestSpecializationBodyValues(t *testing.T) {
	src := `class C #(int N = 1);
  int a [N]; int b [256];
  function void f(); b = a; endfunction
endclass
class S #(parameter signed N = 0);
  int a [$bits(N)]; int b [4];
  function void f(); b = a; endfunction
endclass
module top; C #(8'hFF + 8'h01) c; S #(4'd5) s; endmodule`
	if got := errorLines(t, src); len(got) != 0 {
		t.Errorf("errors on lines %v", got)
	}
}

// A parameter left at its default is the same specialization as the default
// written out, whatever the form of the parameter (LRM 8.25 b).
func TestDefaultSpecializationIsExplicit(t *testing.T) {
	src := `class U #(parameter P = 5); int a [P]; int b [5]; function void f(); b = a; endfunction endclass
class S #(parameter signed P = 4'd5); endclass
class M #(int A = 1, parameter B = 2); endclass
module top;
  U #() u0; U #(5) u1;
  S #() s0; S #(4'd5) s1;
  M #(1) m0; M #(1, 2) m1;
  initial begin u0 = u1; s0 = s1; m0 = m1; end
endmodule`
	if got := errorLines(t, src); len(got) != 0 {
		t.Errorf("errors on lines %v", got)
	}
}
