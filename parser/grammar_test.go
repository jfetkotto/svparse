package parser

import (
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/preprocessor"
)

var updateGrammar = flag.Bool("update-grammar", false, "rewrite the expected grammar trees")

// TestGrammarTrees checks the tree, not only the absence of errors, for forms
// from each part of IEEE 1800 Annex A. A case starts with "//= name"; the
// expected trees are beside the sources. After a change, run with
// -update-grammar and read the difference.
func TestGrammarTrees(t *testing.T) {
	files, err := filepath.Glob("../testdata/grammar/*.sv")
	if err != nil || len(files) == 0 {
		t.Fatalf("no grammar cases: %v", err)
	}
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		var got strings.Builder
		for _, c := range strings.Split(string(data), "//= ")[1:] {
			name, src, _ := strings.Cut(c, "\n")
			toks, ppErrs := preprocessor.Preprocess("g.sv", src, nil)
			f, errs := Parse("g.sv", toks)
			if len(ppErrs)+len(errs) != 0 {
				t.Errorf("%s: %s: %v %v", filepath.Base(file), name, ppErrs, errs)
			}
			got.WriteString("//= " + name + "\n")
			for _, d := range f.Decls {
				got.WriteString(ast.Dump(d))
			}
		}
		golden := strings.TrimSuffix(file, ".sv") + ".tree"
		if *updateGrammar {
			if err := os.WriteFile(golden, []byte(got.String()), 0o644); err != nil {
				t.Fatal(err)
			}
			continue
		}
		want, err := os.ReadFile(golden)
		if err != nil {
			t.Fatal(err)
		}
		if got.String() != string(want) {
			a, b := strings.Split(got.String(), "\n"), strings.Split(string(want), "\n")
			for i := 0; i < len(a) && i < len(b); i++ {
				if a[i] != b[i] {
					t.Errorf("%s line %d: got %q, want %q", filepath.Base(golden), i+1, a[i], b[i])
					break
				}
			}
			if len(a) != len(b) {
				t.Errorf("%s: %d lines, want %d", filepath.Base(golden), len(a), len(b))
			}
		}
	}
}
