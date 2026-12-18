package sema

import (
	"fmt"
	"strings"
	"testing"

	"github.com/jfetkotto/svparse/v2/parser"
	"github.com/jfetkotto/svparse/v2/preprocessor"
)

// BenchmarkScopeIndexes checks designs whose cost grew with the square of a
// scope's size: a package of many typedefs, each matched against the forward
// declarations of its scope (LRM 6.18); a module that reads many names through
// a wildcard import, each checked against the scope's imports (LRM 26.3); and
// many enum members, each typed by the typedef that owns its enum (LRM 6.19).
func BenchmarkScopeIndexes(b *testing.B) {
	const n = 4000
	var typedefs, imports, enums strings.Builder
	typedefs.WriteString("package p;\n")
	for i := range n {
		fmt.Fprintf(&typedefs, "  typedef struct packed { logic [%d:0] a; } t%d_t;\n", i%8, i)
	}
	typedefs.WriteString("endpackage\nmodule m; p::t7_t v; endmodule\n")

	imports.WriteString("package pk;\n")
	for i := range n {
		fmt.Fprintf(&imports, "  localparam int P%d = %d;\n", i, i)
	}
	imports.WriteString("endpackage\nmodule m;\n  import pk::*;\n")
	for i := range n {
		fmt.Fprintf(&imports, "  logic [P%d:0] v%d;\n", i%16, i)
	}
	imports.WriteString("endmodule\n")

	enums.WriteString("module m;\n")
	for e := range 16 {
		fmt.Fprintf(&enums, "  typedef enum int {")
		for i := range 1000 {
			if i > 0 {
				enums.WriteString(", ")
			}
			fmt.Fprintf(&enums, "E%d_%d", e, i)
		}
		fmt.Fprintf(&enums, "} e%d_t;\n  e%d_t v%d;\n", e, e, e)
	}
	enums.WriteString("  initial begin\n")
	for e := range 16 {
		for i := range 1000 {
			fmt.Fprintf(&enums, "    v%d = E%d_%d;\n", e, e, i)
		}
	}
	enums.WriteString("  end\nendmodule\n")

	for _, c := range []struct{ name, src string }{
		{"typedefs", typedefs.String()},
		{"wildcard-uses", imports.String()},
		{"enum-members", enums.String()},
	} {
		toks, _ := preprocessor.Preprocess("t.sv", c.src, nil)
		f, errs := parser.Parse("t.sv", toks)
		if len(errs) != 0 {
			b.Fatal(errs)
		}
		b.Run(c.name, func(b *testing.B) {
			b.ReportAllocs()
			for range b.N {
				comp := NewCompilation(Options{})
				comp.AddFile(f)
				m := comp.Model()
				if ds := append(m.CheckNames(), m.CheckStatements()...); len(ds) != 0 {
					b.Fatal(ds[0])
				}
			}
		})
	}
}
