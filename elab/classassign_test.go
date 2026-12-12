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
}
