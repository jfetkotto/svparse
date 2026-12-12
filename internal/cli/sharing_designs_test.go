package cli

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jfetkotto/svparse/v2/elab"
	"github.com/jfetkotto/svparse/v2/internal/driver"
	"github.com/jfetkotto/svparse/v2/sema"
)

// TestSharingOnRealDesigns elaborates real designs with and without sharing the
// bodies of instances, and requires the same design in every field a consumer
// can read, node for node, and the same diagnostics. The designs are the ones
// the speed work is measured on (see scripts/bench.py); a design that is not on
// this machine is skipped.
func TestSharingOnRealDesigns(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Skip("no home directory")
	}
	root := filepath.Join(home, "proj")
	designs := []struct{ name, list, top string }{
		{"blackparrot", "sigilsbench/blackparrot/files.f", "wrapper"},
		{"cva6", "sigilsbench/cva6/files.f", "cva6"},
		{"demosoc", "demosoc/filelists/soc.f", "soc_top"},
	}
	ran := 0
	for _, d := range designs {
		list := filepath.Join(root, d.list)
		if _, err := os.Stat(list); err != nil {
			t.Logf("%s: skipped, %s is not here", d.name, list)
			continue
		}
		fl, err := readList(list)
		if err != nil {
			t.Fatal(err)
		}
		res, err := driver.Analyze(context.Background(), driver.Options{Files: fl.files, IncludeDirs: fl.incdirs, Defines: defineMap(fl.defines)})
		if err != nil {
			t.Fatal(err)
		}
		var dumps [2]string
		var took [2]time.Duration
		var count [2]int
		for i, disable := range []bool{true, false} {
			start := time.Now()
			design, ds := elab.Elaborate(context.Background(), res.Comp, elab.Options{Tops: []string{d.top}, CheckAssignments: true, DisableSharing: disable})
			took[i] = time.Since(start)
			count[i] = design.Count
			dumps[i] = elab.Dump(design, ds)
		}
		if dumps[0] != dumps[1] {
			t.Errorf("%s: sharing changed the design (%d nodes against %d)", d.name, count[0], count[1])
			continue
		}
		if count[0] < 100 {
			t.Errorf("%s: only %d nodes", d.name, count[0])
		}
		t.Logf("%s: %d nodes, identical dumps (%d bytes); elaboration %v built every instance, %v shared", d.name, count[0], len(dumps[0]), took[0].Round(time.Millisecond), took[1].Round(time.Millisecond))
		ran++
	}
	if ran == 0 {
		t.Skip("none of the designs is on this machine")
	}
}

// TestIncrementalElaborationOnRealDesigns re-elaborates real designs after an
// edit of one file, as an editor does, with what the last elaboration found, and
// requires the design and diagnostics of elaborating from nothing.
func TestIncrementalElaborationOnRealDesigns(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Skip("no home directory")
	}
	designs := []struct{ name, list, top string }{
		{"blackparrot", "sigilsbench/blackparrot/files.f", "wrapper"},
		{"cva6", "sigilsbench/cva6/files.f", "cva6"},
		{"demosoc", "demosoc/filelists/soc.f", "soc_top"},
	}
	ran := 0
	for _, d := range designs {
		list := filepath.Join(home, "proj", d.list)
		if _, err := os.Stat(list); err != nil {
			continue
		}
		fl, err := readList(list)
		if err != nil {
			t.Fatal(err)
		}
		res, err := driver.Analyze(context.Background(), driver.Options{Files: fl.files, IncludeDirs: fl.incdirs, Defines: defineMap(fl.defines)})
		if err != nil {
			t.Fatal(err)
		}
		opts := elab.Options{Tops: []string{d.top}, CheckAssignments: true}
		first, _ := elab.Elaborate(context.Background(), res.Comp, opts)
		// "Edit" the file of the first definition under the top that is not in
		// the top's own file: a new tree for it, as a re-parse gives.
		files := res.Comp.Files()
		edited := -1
		for i, f := range files {
			if want := os.Getenv("SVPARSE_EDIT_FILE"); want != "" && strings.HasSuffix(f.Path, want) {
				edited = i
				break
			}
			if edited < 0 && len(f.Decls) > 0 && i > len(files)/2 && os.Getenv("SVPARSE_EDIT_FILE") == "" {
				edited = i
				break
			}
		}
		if edited < 0 {
			continue
		}
		cp := *files[edited]
		next := sema.NewCompilationFrom(res.Comp, sema.Options{})
		scratch := sema.NewCompilation(sema.Options{})
		for i, f := range files {
			if i == edited {
				f = &cp
			}
			next.AddFile(f)
			scratch.AddFile(f)
		}
		o := opts
		o.Previous = first
		start := time.Now()
		inc, ids := elab.Elaborate(context.Background(), next, o)
		tInc := time.Since(start)
		start = time.Now()
		scr, sds := elab.Elaborate(context.Background(), scratch, opts)
		tScr := time.Since(start)
		if a, b := elab.Dump(inc, ids), elab.Dump(scr, sds); a != b {
			t.Errorf("%s: elaborating after an edit differs from elaborating from nothing", d.name)
			continue
		}
		t.Logf("%s: edit of %s: %v after an edit, %v from nothing", d.name, files[edited].Path, tInc.Round(time.Millisecond), tScr.Round(time.Millisecond))
		ran++
	}
	if ran == 0 {
		t.Skip("none of the designs is on this machine")
	}
}
