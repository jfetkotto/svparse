package sema

import (
	"fmt"
	"testing"

	"github.com/jfetkotto/svparse/v2/parser"
	"github.com/jfetkotto/svparse/v2/preprocessor"
)

// BenchmarkPatternFill checks, and for a parameter evaluates, large unpacked
// arrays initialised by an assignment pattern that gives one value to many
// elements: "default:" and a replication (LRM 10.9.1). The bound pattern
// holds the value once with a run, so binding costs the same for any size of
// array; evaluating a parameter still makes one constant per element.
func BenchmarkPatternFill(b *testing.B) {
	const n = 1 << 16
	cases := []struct{ name, decl string }{
		{"default-var", fmt.Sprintf("logic [7:0] mem [0:%d] = '{default: '0};", n-1)},
		{"replicate-var", fmt.Sprintf("logic [7:0] mem [0:%d] = '{%d{8'h5a}};", n-1, n)},
		{"struct-default-var", fmt.Sprintf("typedef struct { int a; byte b; } s_t; s_t mem [0:%d] = '{default: 0};", n-1)},
		{"default-localparam", fmt.Sprintf("localparam logic [7:0] mem [0:%d] = '{default: 8'h11};", n-1)},
	}
	for _, c := range cases {
		src := "module m;\n  " + c.decl + "\n  logic [7:0] q;\n  assign q = mem[3];\nendmodule\n"
		toks, _ := preprocessor.Preprocess("t.sv", src, nil)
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
				if ds := m.CheckStatements(); len(ds) != 0 {
					b.Fatal(ds)
				}
				d, _ := comp.Lookup("m")
				s, _ := m.DefinitionScope(d)
				sym, _ := s.Own("mem")
				if sym.Kind == SymParameter {
					if v, ds := m.ParamValue(sym, nil); len(ds) != 0 || len(v.Elems) != n {
						b.Fatal(ds, len(v.Elems))
					}
				}
			}
		})
	}
}
