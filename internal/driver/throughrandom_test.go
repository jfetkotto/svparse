package driver

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
	"github.com/jfetkotto/svparse/v2/elab"
	"github.com/jfetkotto/svparse/v2/internal/specgen"
	"github.com/jfetkotto/svparse/v2/parser"
	"github.com/jfetkotto/svparse/v2/preprocessor"
	"github.com/jfetkotto/svparse/v2/sema"
)

// TestRandomValuesThroughClasses checks the values and types that go through
// several classes with parameters against those the generator worked out (LRM
// 8.25), with the packages in another file, before the module or after it, and
// with everything queried first. SVPARSE_RANDOM, SVPARSE_SEED and SVPARSE_DUMP
// are as for TestRandomClassesOfOneName.
func TestRandomValuesThroughClasses(t *testing.T) {
	n, first := 60, 0
	if testing.Short() {
		n = 20
	}
	if v, err := strconv.Atoi(os.Getenv("SVPARSE_RANDOM")); err == nil {
		n = v
	}
	if v, err := strconv.Atoi(os.Getenv("SVPARSE_SEED")); err == nil {
		first = v
	}
	checked := 0
	for seed := first; seed < first+n; seed++ {
		src, want := specgen.Through(int64(seed))
		if dir := os.Getenv("SVPARSE_DUMP"); dir != "" {
			if err := os.WriteFile(filepath.Join(dir, fmt.Sprintf("t%d.sv", seed)), []byte(src), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		pkgs, module, _ := strings.Cut(src, "module s ")
		module = "module s " + module
		slices.Sort(want)
		checked += len(want)
		for _, order := range [][]string{{src}, {pkgs, module}, {module, pkgs}} {
			for _, queryFirst := range []bool{false, true} {
				got, wrong := throughMessages(t, queryFirst, order...)
				if len(wrong) > 0 || !slices.Equal(got, want) {
					missing := slices.DeleteFunc(slices.Clone(want), func(w string) bool { return slices.Contains(got, w) })
					t.Fatalf("seed %d, %d files, queries first %v: not expected: %q\nnot said: %q\n%s", seed, len(order), queryFirst, wrong, missing, specgen.Numbered(src))
				}
			}
		}
	}
	t.Logf("%d designs, %d values", n, checked)
}

// throughMessages is what is said of the design in files: the values that are
// right, and anything else.
func throughMessages(t *testing.T, queryFirst bool, files ...string) (right, wrong []string) {
	t.Helper()
	c := sema.NewCompilation(sema.Options{SingleUnit: true})
	var parsed []*ast.File
	for i, src := range files {
		name := fmt.Sprintf("f%d.sv", i)
		toks, _ := preprocessor.Preprocess(name, src, nil)
		f, errs := parser.Parse(name, toks)
		if len(errs) != 0 {
			t.Fatalf("%s\n%v", src, errs)
		}
		c.AddFile(f)
		parsed = append(parsed, f)
	}
	m := c.Model()
	if queryFirst {
		for _, f := range parsed {
			query(m, f)
			queryFromEnd(m, f)
		}
	}
	ds := append(m.CheckStatements(), m.CheckNames()...)
	_, eds := elab.Elaborate(context.Background(), c, elab.Options{CheckAssignments: true})
	for _, d := range append(ds, eds...) {
		if d.Code == diag.CodeElaborationTask && strings.HasPrefix(d.Message, "$warning: right") {
			right = append(right, d.Message)
		} else {
			wrong = append(wrong, fmt.Sprintf("%d: %s (%s)", d.Range.Line+1, d.Message, d.Clause))
		}
	}
	slices.Sort(right)
	return right, wrong
}
