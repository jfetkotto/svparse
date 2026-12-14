// The slang suite: the SystemVerilog inside slang's unit tests (see
// suites/slang/README.md). expected.txt gives the lines slang reports an error
// on for each, and svparse must report errors on the same ones.
package main

import (
	"bufio"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
)

const slangDir = "suites/slang"

func init() {
	suites = append(suites, Suite{"slang", loadSlang})
}

func loadSlang() ([]*Case, error) {
	expected, err := readExpected(filepath.Join(slangDir, "expected.txt"))
	if err != nil {
		return nil, err
	}
	onDisk, err := slangUnits(slangDir)
	if err != nil {
		return nil, err
	}
	for name := range onDisk {
		if _, ok := expected[name]; !ok {
			return nil, errorf("%s is not in expected.txt", name)
		}
	}
	names := make([]string, 0, len(expected))
	for name := range expected {
		names = append(names, name)
	}
	sort.Strings(names)
	var out []*Case
	for _, name := range names {
		files := onDisk[name]
		if files == nil {
			return nil, errorf("%s is in expected.txt and has no file", name)
		}
		want := expected[name]
		c := &Case{ID: "slang/" + name, Job: Job{Files: files, Elaborate: true}, Expect: "errors on lines " + want}
		switch {
		case strings.HasPrefix(want, "skip:"):
			// Not compared, but still run: nothing may crash on it.
			c.Expect = "not compared (" + want + ")"
			c.Judge = func(*Result) []string { return nil }
		default:
			if want == "clean" {
				c.Expect = "no errors"
			}
			c.Judge = func(r *Result) []string { return judgeLines(want, errorLines(r, files)) }
		}
		out = append(out, c)
	}
	return out, nil
}

// slangUnits are the files of each unit under dir: one file, or a directory of
// t0.sv, t1.sv, ... that one compilation takes together.
func slangUnits(dir string) (map[string][]string, error) {
	units := map[string][]string{}
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(path) != ".sv" {
			return err
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		name := strings.TrimSuffix(filepath.ToSlash(rel), ".sv")
		if base := filepath.Base(path); len(base) == len("t0.sv") && base[0] == 't' && base[1] >= '0' && base[1] <= '9' {
			name = name[:len(name)-len("/t0")]
		}
		abs, err := filepath.Abs(path)
		units[name] = append(units[name], abs)
		return err
	})
	return units, err
}

func readExpected(path string) (map[string]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	out := map[string]string{}
	sc := bufio.NewScanner(f)
	sc.Buffer(nil, 1<<20)
	for n := 1; sc.Scan(); n++ {
		line := sc.Text()
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		name, verdict, ok := strings.Cut(line, "\t")
		if !ok {
			return nil, errorf("%s:%d: want name<TAB>verdict", path, n)
		}
		out[name] = verdict
	}
	return out, sc.Err()
}

// judgeLines compares the lines with an error against those expected: "clean"
// or a comma separated list. The detail is the lines only the suite has
// ("missing") and only svparse has ("extra").
func judgeLines(want string, got []string) []string {
	var lines []string
	if want != "clean" {
		lines = strings.Split(want, ",")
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
	missing, extra := only(lines, got), only(got, lines)
	verdict := vWrongLine
	switch {
	case missing == "" && extra == "":
		return nil
	case len(got) == 0:
		verdict = vFalseAccept
	case len(lines) == 0:
		verdict = vFalseReject
	}
	if missing != "" {
		verdict += " missing=" + missing
	}
	if extra != "" {
		verdict += " extra=" + extra
	}
	return []string{verdict}
}
