package elab

import (
	"fmt"
	"testing"

	"github.com/jfetkotto/svparse/v2/diag"
)

// TestIndexedCallOfAValue covers a call through an element of a loop generate
// block or instance array of what is not a task or function (LRM 13.5), in
// each place a call may sit: a statement, an assignment, a with clause of an
// array method (LRM 7.12), nested with clauses, an inside set, a covergroup
// bin's with clause (LRM 19.5.1) and the restricted inline constraints of
// randomize (LRM 18.7). Two instances share the body, and each site is
// reported once. An iterator of the same name as the block is not a
// hierarchical name, nor is a name listed in "with (g)". An unrestricted block
// begins its names in the object's class, which is not followed yet, so it is
// not checked (see sema.ObjectInlineConstraints).
func TestIndexedCallOfAValue(t *testing.T) {
	src := `class D; function int v(int a); return a; endfunction endclass
class C; rand int a, b; D g[2]; endclass
module m;
  for (genvar i = 0; i < 2; i++) begin : g
    int v;
  end
  int q[$], x;
  logic clk;
  C h = new;
  covergroup cg @(posedge clk);
    coverpoint x { bins b[] = {[0:3]} with (item > g[1].v(1)); }
  endgroup
  cg c = new;
  initial begin
    g[0].v(1);
    x = g[1].v(1);
    x = q.sum() with (item + g[1].v(1));
    x = q.sum(e) with (e + g[0].v(1));
    x = q.sum() with (q.sum() with (item + g[1].v(1)));
    void'(q.find(k) with (k inside {g[1].v(1)}));
    void'(h.randomize() with { a == g[1].v(1); });
    void'(h.randomize() with (a) { a == g[0].v(1); });
    void'(q.find(g) with (g[1] > 0));
    void'(h.randomize() with (a, b) { a == g[1].v(1); });
    void'(h.randomize() with (g) { a < g[1].v(1); });
  end
endmodule
module top; m a(); m b(); endmodule
`
	_, ds := elaborate(t, src, Options{Tops: []string{"top"}, CheckAssignments: true})
	got := map[int]int{}
	for _, d := range ds {
		if d.Code == diag.CodeInvalidExpression && d.Clause == "13.5" {
			got[d.Range.Line+1]++ // Line counts from 0
		}
	}
	for _, line := range []int{11, 15, 16, 17, 18, 19, 20, 22, 24} {
		if got[line] != 1 {
			t.Errorf("line %d: %d reports, want 1", line, got[line])
		}
		delete(got, line)
	}
	if len(got) != 0 {
		t.Errorf("unexpected reports on lines %v", got)
	}
}

// TestIndexedCallInObjectConstraints: in "h.randomize() with { ... }" a name
// begins in the object's class (LRM 18.7), here a class array g of objects
// with a function v, so an instance array or loop generate block g of the
// module, whose v is a variable, does not make the call a call of a value
// (LRM 13.5).
func TestIndexedCallInObjectConstraints(t *testing.T) {
	src := `class D; function int v(int a); return a; endfunction endclass
class C; rand int x; D g[2]; endclass
module leaf; int v; endmodule
module m;
  leaf g[2]();
  C h = new;
  initial void'(h.randomize() with { x < g[1].v(1); });
endmodule
module n;
  for (genvar i = 0; i < 2; i++) begin : g
    int v;
  end
  C h = new;
  initial void'(h.randomize() with { x < g[1].v(1); });
endmodule
`
	_, ds := elaborate(t, src, Options{Tops: []string{"m", "n"}, CheckAssignments: true})
	for _, d := range ds {
		if d.Code == diag.CodeInvalidExpression && d.Clause == "13.5" {
			t.Errorf("unexpected: line %d: %s", d.Range.Line+1, d.Message)
		}
	}
}

// TestIndexedCallWithIteratorArgument: a call through an instance array
// element or a generate iteration inside an array method's with clause whose
// arguments name the iterator, "u[1].f(item.v)", is legal (LRM 7.12, 13.5).
// Checking the callee only asks about the call, so the iterator in its
// arguments is not taken for an upward name (LRM 23.8). A callee rooted at an
// iterator of the same name as the instance array is the iterator's.
func TestIndexedCallWithIteratorArgument(t *testing.T) {
	src := `class D; function int f(int a); return a; endfunction endclass
module sub; function int f(int a); return a; endfunction endmodule
module sub2; int f; endmodule
module m;
  sub u[2]();
  sub2 w[2]();
  for (genvar i = 0; i < 2; i++) begin : g
    function int f(int a); return a; endfunction
  end
  typedef struct { int v; } s_t;
  typedef D d2[2];
  s_t q[$], qq[$];
  d2 dq[$];
  int r;
  initial begin
    r = q.sum() with (u[1].f(item.v));
    qq = q.find(x) with (u[1].f(x.v) > 0);
    r = q.sum() with (g[1].f(item.v));
    r = dq.sum(w) with (w[1].f(1));
  end
endmodule
`
	_, ds := elaborate(t, src, Options{Tops: []string{"m"}, CheckAssignments: true})
	for _, d := range ds {
		if d.Severity == diag.Error {
			t.Errorf("unexpected: line %d: %s", d.Range.Line+1, d.Message)
		}
	}
}

// TestIndexedCallOfAValueWithIteratorArgument: the callee is still reported
// when it is a value (LRM 13.5), and the iterator in its arguments is not.
func TestIndexedCallOfAValueWithIteratorArgument(t *testing.T) {
	src := `module sub2; int f; endmodule
module m;
  sub2 w[2]();
  typedef struct { int v; } s_t;
  s_t q[$];
  int r;
  initial r = q.sum() with (w[1].f(item.v));
endmodule
`
	_, ds := elaborate(t, src, Options{Tops: []string{"m"}, CheckAssignments: true})
	var got []string
	for _, d := range ds {
		if d.Severity == diag.Error {
			got = append(got, fmt.Sprintf("%d %s %s", d.Range.Line+1, d.Clause, d.Code))
		}
	}
	if want := "7 13.5 " + string(diag.CodeInvalidExpression); len(got) != 1 || got[0] != want {
		t.Errorf("got %q, want [%q]", got, want)
	}
}
