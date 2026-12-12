package elab

import "testing"

// A non-ANSI header may name a port twice, tying two places to one declaration
// (LRM 23.2.2.1).
func TestRepeatedPortHasTwoPlaces(t *testing.T) {
	mustElab(t, "module same_input (a, a); input a; endmodule\nmodule top; wire w; same_input s (w, w); endmodule", Options{CheckAssignments: true})
}

// A value has only the members and methods of its type.
func TestOnlyMembersOfTheType(t *testing.T) {
	for _, src := range []string{
		"module m; int q[$]; initial q.push_back_x(1); endmodule",
		"module m; string s; int n; initial n = s.size(); endmodule",
		"module m; enum {A} e; int n; initial n = e.len(); endmodule",
		"module m; int d[]; initial d.push_back(1); endmodule",
		"module m; union tagged { int a; void b; } u; initial u = tagged c 1; endmodule",
	} {
		if _, ds := elaborate(t, src, Options{CheckAssignments: true}); len(ds) == 0 {
			t.Errorf("%q: no diagnostic", src)
		}
	}
	mustElab(t, `module m;
  int q[$], d[], a[4], h[string]; string s; enum {A, B} e; int n;
  initial begin
    q.push_back(1); n = q.size() + d.size() + a.size() + h.num() + s.len();
    d.delete(); q.sort(); n = a.sum(); e = e.next(); s = e.name(); s = s.toupper();
  end
endmodule`, Options{CheckAssignments: true})
}

// A class with a base that is not in the compilation may have any member, and
// may derive from anything.
func TestUnknownBaseClass(t *testing.T) {
	mustElab(t, `module m;
  class b; int s; endclass
  class c extends uvm_object; endclass
  c o; b h; int n;
  initial begin n = o.s + o.nosuch; h = o; end
endmodule`, Options{CheckAssignments: true})
}

// A string literal initializes any array of bytes (LRM 5.9).
func TestStringIntoByteArrays(t *testing.T) {
	mustElab(t, `module m; byte a [4] = "abcd", d [] = "ab", q [$] = "ab"; endmodule`, Options{CheckAssignments: true})
}

// A parameter's default converts to its declared type like any assignment.
func TestParameterDefaults(t *testing.T) {
	mustElab(t, `module m #(parameter int A = 3.5, parameter real B = 2, parameter string S = "x", parameter bit [7:0] C = 8'hFF, parameter type T = int, parameter D = 1) (); endmodule`, Options{CheckAssignments: true})
	if _, ds := elaborate(t, `module m #(parameter int S = null) (); endmodule`, Options{CheckAssignments: true}); len(ds) == 0 {
		t.Error("int parameter given null: no diagnostic")
	}
}

// A top-level module cannot have a ref port.
func TestTopRefPort(t *testing.T) {
	if _, ds := elaborate(t, "module top(ref int a, b, input c); endmodule", Options{}); len(ds) != 2 {
		t.Errorf("want two diagnostics, got %v", ds)
	}
	mustElab(t, "module leaf(ref int a); endmodule module top; int v; leaf l(v); endmodule", Options{})
}

// A hierarchical name that reaches a place of the design must name something
// it has (LRM 23.6).
func TestMissingHierarchicalName(t *testing.T) {
	const pre = "module c; int v; endmodule module top; c u(); int x; initial x = "
	mustElab(t, pre+"u.v; endmodule", Options{CheckAssignments: true})
	for _, src := range []string{pre + "u.nosuch; endmodule", "module top; int x; initial x = top.nosuch; endmodule"} {
		if _, ds := elaborate(t, src, Options{CheckAssignments: true}); len(ds) == 0 {
			t.Errorf("%q: no diagnostic", src)
		}
	}
}
