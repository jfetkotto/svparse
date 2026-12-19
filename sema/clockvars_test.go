package sema

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/parser"
	"github.com/jfetkotto/svparse/v2/preprocessor"
)

// TestClockvarWalkReachesEverySelect holds the clockvar check (LRM 14.7,
// 14.16) to every expression of a source: each member select of each source
// of the test suites, wherever it is written, is reached by the clockvar walk
// or passed over on purpose (a class whose base cannot be found, a bind whose
// target cannot be found). A construct the walk stops at without looking
// inside fails here, so a position cannot be lost unnoticed.
func TestClockvarWalkReachesEverySelect(t *testing.T) {
	if testing.Short() {
		t.Skip("walks the test suites")
	}
	files, selects := 0, 0
	for _, dir := range []string{"../parser/testdata", "../compliance/suites/lrm", "../compliance/suites/slang", "../compliance/suites/sv-tests"} {
		err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || (filepath.Ext(path) != ".sv" && filepath.Ext(path) != ".v") {
				return err
			}
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			toks, _ := preprocessor.Preprocess(path, string(data), nil)
			f, _ := parser.Parse(path, toks)
			comp := NewCompilation(Options{})
			comp.AddFile(f)
			m := comp.Model()
			seen := map[*ast.MemberSelect]bool{}
			c := &nameChecker{m: m, clockingSeen: 2, clockvarSeen: func(s *ast.MemberSelect) { seen[s] = true }}
			us, _ := m.UnitScope(path)
			ast.Walk(&clockvarWalker{c: c, s: us}, f)
			files++
			ast.Inspect(f, func(n ast.Node) bool {
				if shadowedDefinition(m, n) {
					return false // not modelled, so not checked by any rule
				}
				if s, ok := n.(*ast.MemberSelect); ok {
					selects++
					if !seen[s] {
						t.Errorf("%s:%d:%d: the clockvar walk does not reach %s.%s", path, s.Pos().Line, s.Pos().Character, exprName(s.X), s.Member)
					}
				}
				return true
			})
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if files < 1000 || selects < 1000 {
		t.Fatalf("only %d files and %d member selects: the suites were not found", files, selects)
	}
}

func exprName(e ast.Expr) string {
	if id, ok := e.(*ast.Ident); ok {
		return id.Name
	}
	return "..."
}
