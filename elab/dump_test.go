package elab

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/jfetkotto/svparse/v2/diag"
	"github.com/jfetkotto/svparse/v2/parser"
	"github.com/jfetkotto/svparse/v2/preprocessor"
	"github.com/jfetkotto/svparse/v2/sema"
)

// corpusSources returns the sources the differential tests elaborate: every
// sv-tests file and grammar sample, and a few generated hierarchies.
func corpusSources(t testing.TB) map[string]string {
	t.Helper()
	out := map[string]string{}
	if _, err := os.Stat("../compliance"); err != nil {
		t.Skip("the compliance suites are not part of the released module")
	}
	for _, root := range []string{"../compliance/suites/sv-tests", "../compliance/suites/grammar"} {
		filepath.WalkDir(root, func(p string, e os.DirEntry, err error) error {
			if err == nil && !e.IsDir() && strings.HasSuffix(p, ".sv") {
				if b, err := os.ReadFile(p); err == nil {
					out[p] = string(b)
				}
			}
			return nil
		})
	}
	for _, c := range [][2]int{{2, 3}, {3, 4}, {3, 6}} {
		out[fmt.Sprintf("generated-%d-%d.sv", c[0], c[1])] = repeatedInstances(c[0], c[1])
	}
	if len(out) < 50 {
		t.Fatalf("only %d corpus files found", len(out))
	}
	return out
}

// elaborateLenient elaborates src as it is, errors and all: a damaged file is
// part of what an editor shows, so it is part of what must stay the same.
func elaborateLenient(name, src string, opts Options) (*Design, []diag.Diagnostic) {
	toks, _ := preprocessor.Preprocess(name, src, nil)
	f, _ := parser.Parse(name, toks)
	c := sema.NewCompilation(sema.Options{})
	c.AddFile(f)
	return Elaborate(context.Background(), c, opts)
}

// TestElaborationIsDeterministic elaborates the whole corpus twice and requires
// identical dumps. Comparing two ways of building the hierarchy means nothing
// unless one way gives one answer.
func TestElaborationIsDeterministic(t *testing.T) {
	names := []string{}
	srcs := corpusSources(t)
	for n := range srcs {
		names = append(names, n)
	}
	sort.Strings(names)
	elaborated := 0
	for _, name := range names {
		opts := Options{CheckAssignments: true}
		d1, ds1 := elaborateLenient(name, srcs[name], opts)
		d2, ds2 := elaborateLenient(name, srcs[name], opts)
		a, b := Dump(d1, ds1), Dump(d2, ds2)
		if a != b {
			t.Fatalf("%s: two elaborations differ:\n%s", name, firstDifference(a, b))
		}
		if d1.Count > 0 {
			elaborated++
		}
	}
	if elaborated < 100 {
		t.Errorf("only %d corpus files elaborate to a non-empty design", elaborated)
	}
}

// firstDifference shows the first line at which two dumps part, with context.
func firstDifference(a, b string) string {
	la, lb := strings.Split(a, "\n"), strings.Split(b, "\n")
	for i := 0; i < len(la) && i < len(lb); i++ {
		if la[i] != lb[i] {
			return fmt.Sprintf("line %d:\n  first:  %s\n  second: %s", i+1, la[i], lb[i])
		}
	}
	return fmt.Sprintf("one dump is shorter (%d lines against %d)", len(la), len(lb))
}

// TestDumpSeesChanges makes sure the dump can tell designs apart: a change to
// a parameter value, a port connection or a generate branch shows in it.
func TestDumpSeesChanges(t *testing.T) {
	base := `module leaf #(parameter int W = 4)(input logic [W-1:0] a); endmodule
module top; logic [7:0] x; leaf #(.W(8)) u (.a(x)); if (1) begin : g leaf l (.a(x[3:0])); end endmodule`
	dump := func(src string) string {
		d, ds := elaborateLenient("t.sv", src, Options{})
		return Dump(d, ds)
	}
	ref := dump(base)
	for name, changed := range map[string]string{
		"param":     strings.Replace(base, ".W(8)", ".W(7)", 1),
		"port":      strings.Replace(base, ".a(x[3:0])", ".a(x[3:1])", 1),
		"branch":    strings.Replace(base, "if (1)", "if (0)", 1),
		"genvar":    strings.Replace(base, "if (1) begin : g leaf l", "for (genvar i = 0; i < 2; i++) begin : g leaf l", 1),
		"instance":  strings.Replace(base, "leaf #(.W(8)) u", "leaf #(.W(8)) v", 1),
		"extra net": strings.Replace(base, "leaf #(.W(8)) u (.a(x))", "leaf #(.W(8)) u (.a(y))", 1),
	} {
		if dump(changed) == ref {
			t.Errorf("a change of %s does not show in the dump", name)
		}
	}
}

// TestSharingMatchesBuildingEveryInstance elaborates the whole corpus with and
// without sharing the bodies of instances and requires the same design, node for
// node, and the same diagnostics. It also requires that sharing happened, so
// that the comparison is of two different ways to build.
func TestSharingMatchesBuildingEveryInstance(t *testing.T) {
	srcs := corpusSources(t)
	names := make([]string, 0, len(srcs))
	for n := range srcs {
		names = append(names, n)
	}
	sort.Strings(names)
	shared := 0
	for _, name := range names {
		for _, check := range []bool{false, true} {
			exact, dsE := elaborateLenient(name, srcs[name], Options{CheckAssignments: check, DisableSharing: true})
			fast, dsF := elaborateLenient(name, srcs[name], Options{CheckAssignments: check})
			a, b := Dump(exact, dsE), Dump(fast, dsF)
			if a != b {
				t.Fatalf("%s (CheckAssignments=%v): sharing changed the design:\n%s", name, check, firstDifference(a, b))
			}
			shared += fast.shared
		}
	}
	if shared < 100 {
		t.Errorf("only %d instances were built by copying: the corpus does not exercise sharing", shared)
	}
	t.Logf("%d instances built by copying", shared)
}
