package sema

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/jfetkotto/svparse/v2/parser"
	"github.com/jfetkotto/svparse/v2/preprocessor"
)

// TestGatherFindsWhatStatementsFind requires NestedDrivers to go by the same
// writes as CheckStatements, over every case of the LRM suite: a kind of driver
// added to one of them only would be judged in some places and not in others.
func TestGatherFindsWhatStatementsFind(t *testing.T) {
	if _, err := os.Stat("../compliance"); err != nil {
		t.Skip("the compliance suites are not part of the released module")
	}
	compared := 0
	err := filepath.WalkDir("../compliance/suites/lrm", func(path string, e fs.DirEntry, err error) error {
		if err != nil || e.IsDir() || filepath.Ext(path) != ".sv" {
			return err
		}
		text, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		toks, _ := preprocessor.Preprocess(path, string(text), nil)
		f, _ := parser.Parse(path, toks)
		c := NewCompilation(Options{})
		c.AddFile(f)
		m := c.Model()
		us, _ := m.UnitScope(path)
		checked := &checker{m: m, writes: map[*Symbol][]write{}}
		for _, d := range f.Decls {
			checked.decl(us, d)
		}
		gathered := &checker{m: m, quiet: true, writes: map[*Symbol][]write{}}
		gathered.gather(us, f.Decls)
		show := func(c *checker) string {
			var out []string
			for _, sym := range c.order {
				for _, w := range c.writes[sym] {
					in := w.scope
					for in.Parent != nil && in.Kind != ScopePackage && !elaborated(in) {
						in = in.Parent
					}
					compared++
					out = append(out, fmt.Sprintf("%s in %q: %s %p %v %v at %v", sym.Name, in.Name, w.kind, w.proc, w.whole, w.path, w.at))
				}
			}
			slices.Sort(out)
			return strings.Join(out, "\n")
		}
		if a, b := show(checked), show(gathered); a != b {
			t.Errorf("%s: CheckStatements goes by\n%s\nand NestedDrivers by\n%s", path, a, b)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if compared < 1000 {
		t.Errorf("only %d writes compared", compared)
	}
}
