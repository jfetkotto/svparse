package diag_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/jfetkotto/svparse/v2/lint"
)

// The limits of this tool, which no clause of the standard speaks of.
var noClause = map[string]bool{
	"CodeInternalError": true, "CodeConstantLimit": true, "CodeInstanceLimit": true,
	"CodeInstantiationDepth": true, "CodeGenerateLimit": true, "CodeUDPOverlapLimit": true, "CodeUnknownTop": true, "CodeNoTop": true,
}

var clauseForm = regexp.MustCompile(`^([0-9]+(\.[0-9]+)+|[A-N](\.[0-9]+)*)(, ([0-9]+(\.[0-9]+)+|[A-N](\.[0-9]+)*))*$`)

// TestEveryDiagnosticCitesAClause walks the source: a diag.Diagnostic written
// without a Clause, a clause the standard does not have, and a clause left in
// message text (where it would be printed twice) are all mistakes that no
// other test would notice.
func TestEveryDiagnosticCitesAClause(t *testing.T) {
	known := clauses(t)
	cited := func(where, list string) {
		for _, c := range strings.Split(list, ", ") {
			if !known[c] {
				t.Errorf("%s: clause %q is not in compliance/lrm/clauses.txt", where, c)
			}
		}
	}
	fset := token.NewFileSet()
	err := filepath.WalkDir("..", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if d.Name() == "compliance" || d.Name() == "testdata" || strings.HasPrefix(d.Name(), ".") && path != ".." {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		f, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			return err
		}
		ast.Inspect(f, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.BasicLit:
				s, err := strconv.Unquote(n.Value)
				if err != nil || n.Kind != token.STRING {
					return true
				}
				where := fset.Position(n.Pos()).String()
				if strings.Contains(s, "(LRM ") && !strings.Contains(s, "(LRM %s)") && s != " (LRM " {
					t.Errorf("%s: the clause belongs in Clause, not in %q", where, s)
				}
				if strings.Contains(s, ".") && clauseForm.MatchString(s) {
					cited(where, s)
				}
			case *ast.CompositeLit:
				sel, ok := n.Type.(*ast.SelectorExpr)
				if !ok || sel.Sel.Name != "Diagnostic" {
					return true
				}
				if x, ok := sel.X.(*ast.Ident); !ok || x.Name != "diag" {
					return true
				}
				code, clause := "", false
				for _, e := range n.Elts {
					kv, ok := e.(*ast.KeyValueExpr)
					if !ok {
						continue
					}
					switch kv.Key.(*ast.Ident).Name {
					case "Clause":
						clause = true
					case "Code":
						if s, ok := kv.Value.(*ast.SelectorExpr); ok {
							code = s.Sel.Name
						}
					}
				}
				if !clause && !noClause[code] && len(n.Elts) > 0 {
					t.Errorf("%s: diag.Diagnostic without a Clause", fset.Position(n.Pos()))
				}
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range lint.Rules() {
		if r.Clause == "" {
			t.Errorf("lint rule %s has no clause", r.Name)
			continue
		}
		cited("lint rule "+r.Name, r.Clause)
	}
}

func clauses(t *testing.T) map[string]bool {
	t.Helper()
	data, err := os.ReadFile("../compliance/lrm/clauses.txt")
	if os.IsNotExist(err) {
		t.Skip("the compliance suites are not part of the released module")
	}
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]bool{}
	for _, l := range strings.Split(string(data), "\n") {
		n, _, _ := strings.Cut(l, "\t")
		out[n] = true
	}
	return out
}
