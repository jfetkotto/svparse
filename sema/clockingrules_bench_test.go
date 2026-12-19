package sema

import (
	"fmt"
	"strings"
	"testing"

	"github.com/jfetkotto/svparse/v2/parser"
	"github.com/jfetkotto/svparse/v2/preprocessor"
)

// BenchmarkClockvars times CheckNames over many member selects, some in the
// with clause of an array method, with a
// clocking block whose name some of them resolve to (LRM 14.7) and without
// one, where the clockvar check is not run at all.
func BenchmarkClockvars(b *testing.B) {
	const n = 2000
	src := func(clocking bool) string {
		var s strings.Builder
		s.WriteString("module m(input logic clk, input logic a);\n  typedef struct { logic x; logic y; } s_t;\n  s_t v;\n  s_t q[$], f[$];\n  logic r;\n")
		if clocking {
			s.WriteString("  clocking cb @(posedge clk); input a; endclocking\n")
		}
		for i := range n {
			fmt.Fprintf(&s, "  task automatic t%d;\n    s_t l;\n    l.x = v.y;\n    r = l.y | v.x;\n    f = q.find(e) with (e.x == l.y);\n", i)
			s.WriteString("  endtask\n")
			if clocking {
				fmt.Fprintf(&s, "  task automatic u%d; r = cb.a; endtask\n", i)
			}
		}
		s.WriteString("endmodule\n")
		return s.String()
	}
	for _, c := range []struct {
		name     string
		clocking bool
	}{{"with-clocking", true}, {"without-clocking", false}} {
		toks, _ := preprocessor.Preprocess("t.sv", src(c.clocking), nil)
		f, errs := parser.Parse("t.sv", toks)
		if len(errs) != 0 {
			b.Fatal(errs)
		}
		b.Run(c.name, func(b *testing.B) {
			b.ReportAllocs()
			for range b.N {
				b.StopTimer()
				comp := NewCompilation(Options{})
				comp.AddFile(f)
				m := comp.Model()
				b.StartTimer()
				if ds := m.CheckNames(); len(ds) != 0 {
					b.Fatal(ds[0])
				}
			}
		})
	}
}
