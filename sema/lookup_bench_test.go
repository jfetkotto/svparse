package sema

import (
	"fmt"
	"strings"
	"testing"

	"github.com/jfetkotto/svparse/v2/parser"
	"github.com/jfetkotto/svparse/v2/preprocessor"
)

// classChains is n chains of depth classes, each extending the one before
// through a typedef, every one declaring a member of its own.
func classChains(n, depth int) string {
	var b strings.Builder
	b.WriteString("package p;\n")
	for i := range n {
		for d := range depth {
			if d == 0 {
				fmt.Fprintf(&b, "class c%d_0; int m%d_0; endclass\n", i, i)
				continue
			}
			fmt.Fprintf(&b, "typedef c%d_%d t%d_%d; class c%d_%d extends t%d_%d; int m%d_%d; endclass\n", i, d-1, i, d-1, i, d, i, d-1, i, d)
		}
	}
	b.WriteString("endpackage\n")
	return b.String()
}

// BenchmarkInheritedLookup looks up, from the deepest class of each chain,
// the member its first base declares: a walk up every base class.
func BenchmarkInheritedLookup(b *testing.B) {
	const n, depth = 50, 8
	toks, _ := preprocessor.Preprocess("c.sv", classChains(n, depth), nil)
	f, _ := parser.Parse("c.sv", toks)
	c := NewCompilation(Options{})
	c.AddFile(f)
	m := c.Model()
	pkg, _ := c.Package("p")
	ps, _ := m.DefinitionScope(pkg)
	var scopes []*Scope
	var names []string
	for i := range n {
		sym, _ := ps.Own(fmt.Sprintf("c%d_%d", i, depth-1))
		scopes = append(scopes, sym.Child)
		names = append(names, fmt.Sprintf("m%d_0", i))
	}
	b.ReportAllocs()
	for b.Loop() {
		for i, s := range scopes {
			if !s.Lookup(names[i]).Found() {
				b.Fatal("not found")
			}
		}
	}
}

// BenchmarkModelWithClasses builds the model of a package of class chains,
// which now finds the base of every class.
func BenchmarkModelWithClasses(b *testing.B) {
	toks, _ := preprocessor.Preprocess("c.sv", classChains(50, 8), nil)
	f, _ := parser.Parse("c.sv", toks)
	b.ReportAllocs()
	for b.Loop() {
		c := NewCompilation(Options{})
		c.AddFile(f)
		c.Model()
	}
}
