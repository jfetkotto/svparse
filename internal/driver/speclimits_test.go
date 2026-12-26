package driver

import (
	"fmt"
	"runtime/debug"
	"slices"
	"strings"
	"testing"
)

// The limits on specializations are on what recurses: how often a finished
// member is named, in a loop or by the length of a design, is not counted, nor
// how many instances there are. Each of these goes well past the number that
// would be met if it were (65536 but for the chain, which is of 4096), and has
// its value checked. LRM 13.4.3 bounds no loop, and 8.25 no number of
// specializations.
func TestSizeAndRepetitionMeetNoLimit(t *testing.T) {
	stack := debug.SetMaxStack(recursionStack)
	t.Cleanup(func() { debug.SetMaxStack(stack) }) // once the parallel ones end
	const w = `class W #(int w = 1); typedef logic [w-1:0] A; localparam int V = w; A v; endclass `
	loop := func(body string, n, want int) string {
		return w + fmt.Sprintf(`class P #(int n = 1); static function int f(); int s; s = 0; %s return s; endfunction localparam int F = f(); endclass module m; localparam int X = P#(%d)::F; if (X != %d) $error("w"); endmodule`, body, n, want)
	}
	// In a class with parameters W#(8)::V is read by its default (see
	// bugfix/specialised-parameter-inside-parameterised-class).
	other := func(value string) string {
		return w + fmt.Sprintf(`class D; static W#(8) h; static function int f(int n); int s; s = 0; for (int k = 0; k < n; k++) s += %s; return s; endfunction endclass class P #(int n = 1); localparam int F = D::f(n); endclass module m; localparam int X = P#(70000)::F; if (X != 560000) $error("w"); endmodule`, value)
	}
	members := func(class string, n int, member func(k int) string) string {
		var b strings.Builder
		b.WriteString(class + " class B #(int p = 1); typedef struct packed { ")
		for k := range n {
			fmt.Fprintf(&b, "%s a%d;\n", member(k), k)
		}
		fmt.Fprintf(&b, `} S; endclass module m; B#(3)::S x; if ($bits(x) != %d) $error("w"); endmodule`, 2*n)
		return b.String()
	}
	const counted = `class C #(int i = 0); static function int f(); if (i <= 0) return 1; return $bits(C#(i-1)::A) + 1; endfunction localparam int F = f(); typedef logic [F-1:0] A; A v; endclass `
	chain := `class W #(type T = int); typedef T A; endclass class B #(int p = 1); typedef logic [p:0] T0; `
	for k := range 5000 {
		chain += fmt.Sprintf("typedef W#(T%d)::A T%d;\n", k, k+1)
	}
	for _, tc := range []struct{ name, src string }{
		{"loop", loop(`for (int k = 0; k < n; k++) s += $bits(W#(8)::A);`, 70000, 560000)},
		{"loop over a type operator", loop(`for (int k = 0; k < n; k++) s += $bits(type(W#(8)::A));`, 70000, 560000)},
		{"nested loops", loop(`for (int r = 0; r < n; r++) for (int c = 0; c < n; c++) s += $bits(W#(8)::A);`, 257, 257*257*8)},
		{"longer nested loops", loop(`repeat (n) for (int c = 0; c < n; c++) s += $bits(W#(8)::A);`, 600, 600*600*8)},
		{"loop over two types", loop(`for (int k = 0; k < n; k++) s += (k % 2 == 0) ? $bits(W#(8)::A) : $bits(W#(9)::A);`, 80000, 680000)},
		{"loop over a value", other(`W#(8)::V`)},
		{"loop over a member of a handle", other(`$bits(h.v)`)},
		{"one member often", members(w, 66000, func(int) string { return "W#(2)::A" })},
		{"many members, with a default", members(`class W #(int w = 1, int u = 0, type T = logic [w-1:0]); typedef T A; endclass`, 66000, func(k int) string { return fmt.Sprintf("W#(2, %d)::A", k) })},
		{"typedefs that each name the last", chain + `endclass module m; B#(3)::T5000 x; if ($bits(x) != 4) $error("w"); endmodule`},
		{"many instances that recurse", counted + `module n #(int P = 1, int Q = 0); C#(P)::A x; C#(P) h; if ($bits(x) != P + 1 || $bits(h.v) != P + 1) $error("w"); endmodule module m; for (genvar g = 0; g < 1000; g++) begin : b n #(.P(g % 200), .Q(g)) u(); end endmodule`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel() // the race detector makes these slow
			src, want := proven(tc.src)
			if got := specMessages(t, false, src); !slices.Equal(got, want) {
				t.Errorf("%.300s\ngot  %.300q\nwant %q", src, got, want)
			}
		})
	}
}

// What the body of a specialization names is checked however many others recursed
// before it: E#(string) is only named by the last of 600, and its assignment is
// wrong (LRM 6.22.3).
func TestRecursionElsewhereHidesNoBody(t *testing.T) {
	src := `class C #(int i = 0); static function int f(); if (i <= 0) return 1; return $bits(C#(i-1)::A) + 1; endfunction localparam int F = f(); typedef logic [F-1:0] A; endclass
class E #(type T = int); T t; int q; function void g(); q = t; endfunction endclass
class H #(int k = 0, type T = int); C#(k)::A c; E#(T) e; endclass
module m; for (genvar g = 0; g < 600; g++) begin : b H#(g) h; end if (1) begin : last H#(700, string) z; end endmodule`
	if got := specMessages(t, false, src); len(got) != 1 || !strings.Contains(got[0], "string") {
		t.Errorf("got %q, want the assignment of a string", got)
	}
}
