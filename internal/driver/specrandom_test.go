package driver

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime/debug"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/jfetkotto/svparse/v2/diag"
	"github.com/jfetkotto/svparse/v2/elab"
	"github.com/jfetkotto/svparse/v2/internal/specgen"
	"github.com/jfetkotto/svparse/v2/parser"
	"github.com/jfetkotto/svparse/v2/preprocessor"
	"github.com/jfetkotto/svparse/v2/sema"
)

// checkDesign compares what svparse reports for g with what it should.
func checkDesign(t *testing.T, g *specgen.Design) (got map[int]string) {
	t.Helper()
	src := g.Source()
	c := sema.NewCompilation(sema.Options{SingleUnit: true})
	toks, _ := preprocessor.Preprocess("r.sv", src, nil)
	f, errs := parser.Parse("r.sv", toks)
	if len(errs) != 0 {
		t.Fatalf("%s\n%v", src, errs)
	}
	c.AddFile(f)
	m := c.Model()
	ds := append(m.CheckStatements(), m.CheckNames()...)
	_, eds := elab.Elaborate(context.Background(), c, elab.Options{CheckAssignments: true})
	got = map[int]string{}
	var right []string
	for _, d := range append(ds, eds...) {
		if d.Code == diag.CodeElaborationTask && strings.HasPrefix(d.Message, "$warning") {
			right = append(right, d.Message)
			continue
		}
		got[d.Range.Line+1] = d.Message
	}
	slices.Sort(right)
	slices.Sort(g.Right)
	for line, msg := range got {
		if g.Want[line] == "" && !(g.Maybe[line] && strings.HasSuffix(msg, "depends on itself")) {
			t.Errorf("line %d: not expected: %s\n%s", line, msg, specgen.Numbered(src))
			return
		}
	}
	for line, what := range g.Want {
		if got[line] == "" {
			t.Errorf("line %d: not reported: %s\n%s", line, what, specgen.Numbered(src))
			return
		}
	}
	if right = slices.Compact(right); !slices.Equal(right, slices.Compact(g.Right)) {
		t.Errorf("got %q\nwant %q\n%s", right, g.Right, specgen.Numbered(src))
	}
	return got
}

// TestRandomClassesOfOneName checks a few designs. SVPARSE_RANDOM is
// how many to check instead, from the seed SVPARSE_SEED on, and SVPARSE_DUMP a
// directory to write them to.
func TestRandomClassesOfOneName(t *testing.T) {
	defer debug.SetMaxStack(debug.SetMaxStack(recursionStack))
	n, first := 60, 0
	if raceDetector {
		n = 36
	}
	if testing.Short() {
		n = 20
	}
	if v, err := strconv.Atoi(os.Getenv("SVPARSE_RANDOM")); err == nil {
		n = v
	}
	if v, err := strconv.Atoi(os.Getenv("SVPARSE_SEED")); err == nil {
		first = v
	}
	var loops, limits, quiet, hidden, sized, long, many int
	for seed := first; seed < first+n; seed++ {
		g := specgen.New(int64(seed))
		if dir := os.Getenv("SVPARSE_DUMP"); dir != "" {
			if err := os.WriteFile(filepath.Join(dir, fmt.Sprintf("r%d.sv", seed)), []byte(g.Source()), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		var loop, limit bool
		for _, what := range checkDesign(t, g) {
			loop = loop || strings.HasSuffix(what, "in terms of itself")
			limit = limit || !strings.HasSuffix(what, "in terms of itself")
		}
		if t.Failed() {
			t.Fatalf("seed %d", seed)
		}
		for _, c := range []struct {
			is bool
			n  *int
		}{{loop, &loops}, {limit, &limits}, {g.Quiet > 0, &quiet}, {g.Hidden > 0, &hidden}, {len(g.Right) > 0, &sized}, {g.Loops() > 1<<16, &long}, {g.Instances > 0, &many}} {
			if c.is {
				*c.n++
			}
		}
	}
	t.Logf("%d designs: %d with a type that needs itself, %d with a use without end reported, %d with one that is not to be, %d that pass over a later class, %d with sizes checked, %d with a loop past the limits, %d with many instances", n, loops, limits, quiet, hidden, sized, long, many)
	if n >= 50 && (loops == 0 || limits == 0 || quiet == 0 || hidden == 0 || sized == 0 || many == 0) {
		t.Error("the designs do not reach what they are for")
	}
}
