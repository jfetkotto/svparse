package elab

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/jfetkotto/svparse/v2/diag"
)

// objectHost is a design element H with objects of its classes. Every member that
// objectMembers names is N bits wide.
const objectHost = `class C #(int N = D); logic [N-1:0] q; endclass
HOST H #(int N = D, type U = logic [N-1:0]) ();
  class K; logic [N-1:0] q; U u; struct {logic [N-1:0] a;} s;
    function logic [N-1:0] f(); return 0; endfunction
    function automatic void r(ref logic [N-1:0] x); endfunction
  endclass
  class S extends K; K in = new; function K get(); return in; endfunction endclass
  class G #(int M = 1, type T = logic); logic [M-1:0] m; logic [M+N-1:0] mn; T x; T a [1]; endclass
  class E extends G #(N); logic [N-1:0] y; endclass
  K k = new; S o = new; K ka [2]; K kq [$]; G #(N, U) g = new; G #(0) z = new; E e = new; C #(N) c = new;
  logic [N-1:0] d;
  INSIDE
endHOST
`

var objectMembers = []string{
	"k.q", "k.u", "k.s", "k.f()", "o.q", "o.f()", "o.in.q", "o.get().q", "ka[1].q", "kq[0].u",
	"g.m", "g.x", "g.a", "e.m", "e.y", "c.q", "d",
}

// objectUse has what is one bit too wide or too narrow for a member of W bits
// reported once in each direction, and a ref argument in both.
const objectUse = "logic [W-1:0] v; CODE v = {>>{X}}; {>>{v}} = X; P.k.r(v); END"

// An object has the types of the instance that declares its class (LRM 6.22.1,
// 23.10), whatever that of the code that names a member is, and whatever the
// defaults are: 5 bits here, which is no default and no size of another instance.
func TestSizesOfObjects(t *testing.T) {
	inModule := strings.NewReplacer("CODE", "initial begin", "END", "end")
	inClass := strings.NewReplacer("CODE", "function void go();", "END", "endfunction")
	for _, p := range []struct {
		name, host, src, inside, path string
		use                           *strings.Replacer
	}{
		{"instance", "module", "module m; H #(5) h (); USE endmodule", "", "h", inModule},
		{"defparam", "module", "module m; H h (); defparam h.N = 5; USE endmodule", "", "h", inModule},
		{"array", "module", "module m; H #(5) h [2] (); USE endmodule", "", "h[1]", inModule},
		{"generate block", "module", "module m; if (1) begin : b H #(5) h (); end USE endmodule", "", "b.h", inModule},
		{"one of several", "module", "module m; H #(7) a (); H #(5) h (); H b (); USE endmodule", "", "h", inModule},
		{"parameter passed on", "module", "module w #(int N = D) (); H #(N) h (); USE endmodule module m; w #(5) u (); endmodule", "", "h", inModule},
		{"upward", "module", "module w; USE endmodule module m; H #(5) h (); w u (); endmodule", "", "m.h", inModule},
		{"root", "module", "module w; USE endmodule module m; H #(5) h (); w u (); endmodule", "", "$root.m.h", inModule},
		{"nested module", "module", "module m; H #(5) h (); module w; USE endmodule w u (); endmodule", "", "h", inModule},
		{"class of a module", "module", "module m; H #(5) h (); class w; USE endclass w u; endmodule", "", "h", inClass},
		{"same module", "module", "module m; H #(7) a (); endmodule", "if (N == 7) begin : b H #(5) h (); USE end", "h", inModule},
		{"inside", "module", "module m; H #(5) h (); endmodule", "USE", "H", inModule},
		{"port", "interface", "module w (H p); USE endmodule module m; H #(5) h (); w u (h); endmodule", "", "p", inModule},
		{"port array", "interface", "module w (H p [2]); USE endmodule module m; H #(5) h [2] (); w u (h); endmodule", "", "p[1]", inModule},
		{"virtual", "interface", "module m; virtual H #(5) h; USE endmodule", "", "h", inModule},
		{"virtual in a package", "interface", "package p; class w; virtual H #(5) h; USE endclass endpackage module m; p::w u; endmodule", "", "h", inClass},
		{"virtual in the unit", "interface", "class w; virtual H #(5) h; USE endclass module m; w u; endmodule", "", "h", inClass},
		{"virtual in a specialization", "interface", "class w #(int A = 3); virtual H #(A) h; USE endclass module m; w #(5) u; endmodule", "", "h", inClass},
	} {
		for _, x := range objectMembers {
			for _, def := range []int{2, 8} {
				for w := 4; w <= 6; w++ {
					use := p.use.Replace(strings.NewReplacer("W", fmt.Sprint(w), "X", p.path+"."+x, "P", p.path).Replace(objectUse))
					src := strings.NewReplacer("HOST", p.host, "INSIDE", p.inside).Replace(objectHost) + p.src
					src = strings.NewReplacer("USE", use, "= D", fmt.Sprint("= ", def)).Replace(src)
					want := map[int][]string{4: {"11.4.14", "13.5.2"}, 6: {"11.4.14.3", "13.5.2"}}[w]
					if got := clauses(judged(t, src, false)); !slices.Equal(got, want) {
						t.Errorf("%s, %s with a default of %d, %d bits: want %q, got %q\n%s", p.name, x, def, w, want, got, src)
					}
				}
			}
		}
	}
}

func clauses(ds []diag.Diagnostic) (out []string) {
	for _, d := range ds {
		out = append(out, d.Clause)
	}
	return out
}

// Code in no design element may name what is in an instance (LRM 23.6), but which
// instance is not worked out there: a width that rests on its parameters is not
// judged, and every other is.
func TestStreamsInCodeOutsideTheDesign(t *testing.T) {
	const decls = `module H #(int N = D) (); logic [N-1:0] d; logic [4:0] w; class K; logic [N-1:0] q; logic [4:0] w; endclass K k = new; endmodule
class u #(int A = 1); logic [A-1:0] v; logic [4:0] w;
  function logic [4:0] g(logic [7:0] a); return 0; endfunction
  function void f(); USE endfunction endclass
module m; H #(5) h (); H #(5) i [2] (); u #(6) a = new; u #(4) b = new; endmodule`
	for _, x := range []struct {
		name  string
		known bool
	}{
		{"m.h.d", false}, {"m.i[1].d", false}, {"m.h.k.q", false}, {"{m.h.d, w}", false}, {"$root.m.h.d", false},
		{"m.h.w", true}, {"m.h.k.w", true}, {"g(m.h.d)", true}, {"5'(m.h.d)", true}, {"w", true}, {"g(1)", true},
	} {
		for _, def := range []int{2, 8} {
			for use, clause := range map[string]string{"v = {>>{X}};": "11.4.14", "{>>{v}} = X;": "11.4.14.3"} {
				src := strings.NewReplacer("USE", strings.ReplaceAll(use, "X", x.name), "= D", fmt.Sprint("= ", def)).Replace(decls)
				var want []string
				if x.known {
					want = []string{clause}
				}
				if got := clauses(judged(t, src, false)); !slices.Equal(got, want) {
					t.Errorf("%s of %s with a default of %d: want %q, got %q", use, x.name, def, want, got)
				}
			}
		}
	}
}

// The size in the message is that of the object too, where the error is reported
// with no instance at hand.
func TestSizeOfAnObjectInTheMessage(t *testing.T) {
	const src = `interface H #(int N = 2); class K; logic [N-1:0] q; endclass K k = new; endinterface
module m; virtual H #(5) h; logic [7:0] v; initial {>>{v}} = h.k.q; endmodule`
	for _, statically := range []bool{true, false} {
		ds := judged(t, src, statically)
		if len(ds) != 1 || !strings.Contains(ds[0].Message, "5 bits") {
			t.Errorf("statically %v: want one error of 5 bits, got %v", statically, ds)
		}
	}
}
