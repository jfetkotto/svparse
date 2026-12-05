package conformance

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const externalBaselinePath = "../../testdata/external-baseline.txt"

// externalDirs are the parts of a full sv-tests checkout the external run
// judges: the chapter and generic tests (now with the UVM library their uvm
// tags need) and everything the generators produced (real cores, templates).
var externalDirs = []string{"chapter-", "generic", "generated"}

// TestExternalCorpus is TestCorpusMatchesBaseline over a full sv-tests
// checkout made by fetch-external.sh, named by SVPARSE_SVTESTS_EXTERNAL. It is
// skipped without one, so the default test run needs no network. Mismatches
// are listed, with reasons, in testdata/external-baseline.txt, by path under
// the checkout's tests directory, and the list must be exact both ways.
func TestExternalCorpus(t *testing.T) {
	root := os.Getenv("SVPARSE_SVTESTS_EXTERNAL")
	if root == "" {
		t.Skip("SVPARSE_SVTESTS_EXTERNAL is not set; see fetch-external.sh")
	}
	libs, err := LoadLibs(root)
	if err != nil {
		t.Fatalf("loading libraries: %v", err)
	}
	f, err := os.Open(externalBaselinePath)
	if err != nil {
		t.Fatalf("opening baseline: %v", err)
	}
	defer f.Close()
	baseline, err := ParseBaseline(f)
	if err != nil {
		t.Fatalf("%s: %v", externalBaselinePath, err)
	}

	tests := filepath.Join(root, "tests")
	var paths []string
	err = filepath.WalkDir(tests, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(tests, path)
		rel = filepath.ToSlash(rel)
		if d.IsDir() {
			if rel != "." && !strings.Contains(rel, "/") && !judged(rel) {
				return filepath.SkipDir
			}
			return nil
		}
		if filepath.Ext(path) == ".sv" {
			paths = append(paths, path)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walking %s: %v", tests, err)
	}
	if len(paths) == 0 {
		t.Fatalf("no tests under %s", tests)
	}

	seen := make(map[string]bool)
	t.Run("files", func(t *testing.T) {
		for _, path := range paths {
			rel, _ := filepath.Rel(tests, path)
			rel = filepath.ToSlash(rel)
			seen[rel] = true
			t.Run(rel, func(t *testing.T) {
				t.Parallel()
				data, err := os.ReadFile(path)
				if err != nil {
					t.Fatal(err)
				}
				meta := ParseMetadata(string(data))
				if len(meta.UnknownTypes) > 0 {
					t.Fatalf("unknown :type: words %v: teach conformance.stageNames about them", meta.UnknownTypes)
				}
				res := RunExternal(context.Background(), path, meta, libs)
				judge(t, rel, meta, res, baseline)
			})
		}
	})
	for path := range baseline {
		if !seen[path] {
			t.Errorf("baseline entry %q matches no test", path)
		}
	}
}

func judged(dir string) bool {
	for _, p := range externalDirs {
		if strings.HasPrefix(dir, p) {
			return true
		}
	}
	return false
}

// judge compares one test's outcome with its metadata and the baseline, as
// TestCorpusMatchesBaseline does.
func judge(t *testing.T, rel string, meta Metadata, res Result, baseline map[string]BaselineEntry) {
	t.Helper()
	observed := outcomeOf(res.Failed)
	expected := outcomeOf(meta.ShouldFail)
	if res.Deferred {
		observed = expected // see Result.Deferred
	}
	entry, listed := baseline[rel]
	diags := res.Diagnostics
	if len(diags) > 20 {
		diags = append(diags[:20:20], "...")
	}
	switch {
	case observed == expected && listed:
		t.Errorf("baseline entry is stale: %s now %s as expected; remove it (reason was: %s)", rel, observed, entry.Reason)
	case observed != expected && !listed:
		t.Errorf("expected %s, observed %s (ran through %s)\n%s\nbaseline line: %s %s # %s",
			expected, observed, res.Ran, strings.Join(diags, "\n"), rel, observed, suggestReason(meta, res))
	case observed != expected && entry.Observed != observed:
		t.Errorf("baseline says %s, observed %s\n%s", entry.Observed, observed, strings.Join(diags, "\n"))
	}
}
