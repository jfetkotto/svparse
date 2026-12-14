package conformance

import (
	"bufio"
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/jfetkotto/svparse/v2/diag"
	"github.com/jfetkotto/svparse/v2/internal/driver"
	"github.com/jfetkotto/svparse/v2/lint"
)

const (
	slangDir          = "../../testdata/slang-tests"
	slangBaselinePath = "../../testdata/slang-tests-baseline.txt"
)

// TestSlangCorpus checks every snippet of slang's unit tests (see
// testdata/slang-tests/README.md) and compares the lines with an error against
// the lines slang reports one on. Where the two differ, the baseline says how,
// and why; the list must be exact both ways. Units slang's verdict is not
// usable for are still run, for the invariant that nothing panics.
func TestSlangCorpus(t *testing.T) {
	expected := readSlangExpected(t)
	baseline := readSlangBaseline(t)

	onDisk := map[string]bool{}
	err := filepath.WalkDir(slangDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(path) != ".sv" {
			return err
		}
		rel, _ := filepath.Rel(slangDir, path)
		rel = filepath.ToSlash(rel)
		// A unit of several files is a directory of t0.sv, t1.sv, ...
		if base := filepath.Base(rel); len(base) == len("t0.sv") && base[0] == 't' && base[1] >= '0' && base[1] <= '9' {
			rel = rel[:len(rel)-len("/t0.sv")]
		} else {
			rel = strings.TrimSuffix(rel, ".sv")
		}
		onDisk[rel] = true
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for name := range onDisk {
		if _, ok := expected[name]; !ok {
			t.Errorf("%s is not in expected.txt", name)
		}
	}
	for name := range baseline {
		if v, ok := expected[name]; !ok || strings.HasPrefix(v, "skip:") {
			t.Errorf("baseline entry %q matches no compared unit", name)
		}
	}

	t.Run("units", func(t *testing.T) {
		for name, want := range expected {
			t.Run(name, func(t *testing.T) {
				t.Parallel()
				files := slangUnitFiles(t, name)
				got := errorLines(t, files)
				if strings.HasPrefix(want, "skip:") {
					return
				}
				observed := difference(want, got)
				entry, listed := baseline[name]
				switch {
				case observed == "" && listed:
					t.Errorf("baseline entry is stale: %s now agrees with slang; remove it (reason was: %s)", name, entry.reason)
				case observed != "" && !listed:
					t.Errorf("differs from slang\nbaseline line: %s %s # reason", name, observed)
				case listed && entry.diff != observed:
					t.Errorf("baseline says %q, observed %q (reason was: %s)", entry.diff, observed, entry.reason)
				}
			})
		}
	})
}

// slangUnitFiles are the files of a unit, one or a directory of them.
func slangUnitFiles(t *testing.T, name string) []string {
	t.Helper()
	path := filepath.Join(slangDir, filepath.FromSlash(name))
	if _, err := os.Stat(path + ".sv"); err == nil {
		return []string{path + ".sv"}
	}
	files, err := filepath.Glob(filepath.Join(path, "*.sv"))
	if err != nil || len(files) == 0 {
		t.Fatalf("%s is in expected.txt and has no file", name)
	}
	return files
}

// errorLines runs what "svparse check" runs and then the lint rules, the latter
// only so that they too see this source, and returns the lines check reports an
// error on, written as in expected.txt.
func errorLines(t *testing.T, files []string) []string {
	t.Helper()
	res, err := driver.Analyze(context.Background(), driver.Options{Files: files, Elaborate: true})
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, d := range res.Diagnostics {
		if d.Severity != diag.Error {
			continue
		}
		line := strconv.Itoa(d.Range.Line + 1)
		if len(files) > 1 {
			line = strings.TrimSuffix(filepath.Base(d.Range.File), ".sv") + ":" + line
		}
		out = append(out, line)
	}
	if _, err := driver.Analyze(context.Background(), driver.Options{Files: files, Lint: true, LintConfig: lint.Config{}}); err != nil {
		t.Fatal(err)
	}
	return out
}

// difference is what a baseline line records: the lines only slang reports
// ("missing") and only svparse reports ("extra"), or "" if there are neither.
func difference(want string, got []string) string {
	var slang []string
	if want != "clean" {
		slang = strings.Split(want, ",")
	}
	only := func(a, b []string) string {
		var out []string
		for _, x := range a {
			if !slices.Contains(b, x) {
				out = append(out, x)
			}
		}
		slices.SortFunc(out, compareLines)
		return strings.Join(slices.Compact(out), ",")
	}
	var parts []string
	if m := only(slang, got); m != "" {
		parts = append(parts, "missing="+m)
	}
	if e := only(got, slang); e != "" {
		parts = append(parts, "extra="+e)
	}
	return strings.Join(parts, " ")
}

// compareLines orders "7", "12" and "t1:3" by file and then by number.
func compareLines(a, b string) int {
	split := func(s string) (string, int) {
		file, line := "", s
		if i := strings.IndexByte(s, ':'); i >= 0 {
			file, line = s[:i], s[i+1:]
		}
		n, _ := strconv.Atoi(line)
		return file, n
	}
	af, an := split(a)
	bf, bn := split(b)
	if c := strings.Compare(af, bf); c != 0 {
		return c
	}
	return an - bn
}

func readSlangExpected(t *testing.T) map[string]string {
	t.Helper()
	out := map[string]string{}
	readLines(t, filepath.Join(slangDir, "expected.txt"), func(n int, line string) {
		name, verdict, ok := strings.Cut(line, "\t")
		if !ok {
			t.Fatalf("expected.txt:%d: want name<TAB>verdict", n)
		}
		out[name] = verdict
	})
	return out
}

type slangEntry struct{ diff, reason string }

func readSlangBaseline(t *testing.T) map[string]slangEntry {
	t.Helper()
	out := map[string]slangEntry{}
	readLines(t, slangBaselinePath, func(n int, line string) {
		head, reason, ok := strings.Cut(line, "#")
		name, diff, hasDiff := strings.Cut(strings.TrimSpace(head), " ")
		if !ok || !hasDiff || strings.TrimSpace(reason) == "" {
			t.Fatalf("%s:%d: want \"name difference # reason\"", slangBaselinePath, n)
		}
		if _, dup := out[name]; dup {
			t.Fatalf("%s:%d: %s is listed twice", slangBaselinePath, n, name)
		}
		out[name] = slangEntry{diff, strings.TrimSpace(reason)}
	})
	return out
}

// readLines calls f with each line of the file that is not blank or a comment.
func readLines(t *testing.T, path string, f func(n int, line string)) {
	t.Helper()
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	sc := bufio.NewScanner(file)
	sc.Buffer(nil, 1<<20)
	for n := 1; sc.Scan(); n++ {
		if line := strings.TrimRight(sc.Text(), " "); line != "" && !strings.HasPrefix(line, "#") {
			f(n, line)
		}
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
}
