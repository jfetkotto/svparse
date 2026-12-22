package elab

import (
	"fmt"
	"strings"
	"testing"
)

// specializationSource has n modules, each naming specializations of two
// parameterized classes with its own typedef, a package enum and values written
// in several ways, and assigning handles between them: what finding and
// comparing specializations costs (LRM 8.25).
func specializationSource(n int) string {
	var b strings.Builder
	b.WriteString(`package p;
  typedef enum {A, B} e_t;
  class box #(type T = int, int N = 1);
    T v;
    int w = N;
    function void f(); int k; k = w; endfunction
  endclass
  class pair #(type K = int, type V = box #(K));
    K k; V v;
  endclass
endpackage
`)
	for i := range n {
		fmt.Fprintf(&b, `module m%[1]d;
  import p::*;
  typedef logic [%[2]d:0] t_t;
  box #(t_t, %[1]d) a;
  box #(t_t, %[1]d) b;
  box #(e_t) c;
  box #(e_t, 1) d;
  pair #(t_t) q;
  pair #(t_t) r;
  pair #(t_t, box #(t_t)) s;
  initial begin a = b; c = d; q = r; end
endmodule
`, i, i%16)
	}
	b.WriteString("module top;\n")
	for i := range n {
		fmt.Fprintf(&b, "  m%[1]d u%[1]d();\n", i)
	}
	b.WriteString("endmodule\n")
	return b.String()
}

// BenchmarkClassSpecializations elaborates, with the assignment checks, a
// design naming many specializations.
func BenchmarkClassSpecializations(b *testing.B) {
	for _, n := range []int{20, 200} {
		src := specializationSource(n)
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			b.ReportAllocs()
			for range b.N {
				if _, ds := elaborate(b, src, Options{Tops: []string{"top"}, CheckAssignments: true}); len(ds) > 0 {
					b.Fatal(ds)
				}
			}
		})
	}
}
