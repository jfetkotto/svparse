package elab

import (
	"testing"

	"github.com/jfetkotto/svparse/v2/diag"
)

// TestIndexedCallOfAValue covers a call through an element of a loop generate
// block or instance array of what is not a task or function (LRM 13.5), in
// each place a call may sit: a statement, an assignment, a with clause of an
// array method (LRM 7.12), nested with clauses, an inside set, a covergroup
// bin's with clause (LRM 19.5.1) and the inline constraints of randomize (LRM
// 18.7). Two instances share the body, and each site is reported once. An
// iterator of the same name as the block is not a hierarchical name.
func TestIndexedCallOfAValue(t *testing.T) {
	src := `class C; rand int a; endclass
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
	for _, line := range []int{10, 14, 15, 16, 17, 18, 19, 20, 21} {
		if got[line] != 1 {
			t.Errorf("line %d: %d reports, want 1", line, got[line])
		}
		delete(got, line)
	}
	if len(got) != 0 {
		t.Errorf("unexpected reports on lines %v", got)
	}
}
