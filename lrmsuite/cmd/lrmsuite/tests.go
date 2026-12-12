package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// A Test is one file of tests/ with its header.
type Test struct {
	Path    string   // relative to the lrmsuite directory, slash separated
	Clauses []string // lrm:
	Expect  string   // "pass" or "error"
	Kind    string   // "syntax" or "semantic" (expect: error only)
	Top     string
	Defines []string
	// ErrorLines (error-line:, expect: error only) are the lines on which the
	// error the test is about may be reported. A tool that rejects the file
	// only elsewhere rejects it for some other reason.
	ErrorLines []int
	Chapter    string   // first path element under tests/ without its "ch" prefix
	Repeated   []string // header keys that may appear once but appear again
}

// loadTests reads every .sv and .v file under tests/ in path order.
func loadTests() ([]*Test, error) {
	var out []*Test
	err := filepath.WalkDir("tests", func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		if e := filepath.Ext(p); e != ".sv" && e != ".v" && e != ".svh" {
			return nil
		}
		if filepath.Ext(p) == ".svh" {
			return nil // include files are not tests
		}
		t, err := readHeader(p)
		if err != nil {
			return err
		}
		out = append(out, t)
		return nil
	})
	sort.Slice(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	return out, err
}

func readHeader(p string) (*Test, error) {
	f, err := os.Open(p)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	t := &Test{Path: filepath.ToSlash(p)}
	parts := strings.Split(t.Path, "/")
	if len(parts) > 1 {
		t.Chapter = strings.TrimPrefix(parts[1], "ch")
	}
	sc := bufio.NewScanner(f)
	seen := map[string]bool{}
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		if !strings.HasPrefix(line, "//") {
			break
		}
		k, v, ok := strings.Cut(strings.TrimSpace(strings.TrimPrefix(line, "//")), ":")
		if !ok {
			continue
		}
		v = strings.TrimSpace(v)
		k = strings.TrimSpace(k)
		if seen[k] && (k == "expect" || k == "kind" || k == "top" || k == "error-line") {
			t.Repeated = append(t.Repeated, k)
		}
		seen[k] = true
		switch k {
		case "lrm":
			t.Clauses = append(t.Clauses, strings.Fields(strings.ReplaceAll(v, ",", " "))...)
		case "expect":
			t.Expect = v
		case "kind":
			t.Kind = v
		case "top":
			t.Top = v
		case "define":
			t.Defines = append(t.Defines, v)
		case "error-line":
			for _, f := range strings.Fields(strings.ReplaceAll(v, ",", " ")) {
				n, err := strconv.Atoi(f)
				if err != nil || n < 1 {
					n = -1 // reported by lint
				}
				t.ErrorLines = append(t.ErrorLines, n)
			}
		}
	}
	return t, sc.Err()
}

func cmdLint() error {
	tests, err := loadTests()
	if err != nil {
		return err
	}
	known, _, err := loadClauses()
	if err != nil {
		return err
	}
	bad := 0
	for _, t := range tests {
		var problems []string
		if len(t.Clauses) == 0 {
			problems = append(problems, "no lrm: clause")
		}
		for _, c := range t.Clauses {
			if _, ok := known[c]; !ok {
				problems = append(problems, "unknown clause "+c)
			}
		}
		for _, k := range t.Repeated {
			problems = append(problems, k+": given more than once")
		}
		if pre := namedClause(t.Path); pre != "" && !namesCited(pre, t.Clauses) {
			problems = append(problems, "the file is named for "+pre+", which it does not cite (nor a subclause of it)")
		}
		switch t.Expect {
		case "pass":
			if t.Kind != "" {
				problems = append(problems, "kind: only applies to expect: error")
			}
			if len(t.ErrorLines) > 0 {
				problems = append(problems, "error-line: only applies to expect: error")
			}
		case "error":
			if t.Kind != "syntax" && t.Kind != "semantic" {
				problems = append(problems, "expect: error needs kind: syntax or semantic")
			}
			if len(t.ErrorLines) == 0 {
				problems = append(problems, "expect: error needs error-line: the line of the error")
			}
			for _, n := range t.ErrorLines {
				if n < 1 {
					problems = append(problems, "error-line: takes line numbers")
				}
			}
		default:
			problems = append(problems, "expect: must be pass or error")
		}
		for _, p := range problems {
			fmt.Printf("%s: %s\n", t.Path, p)
			bad++
		}
	}
	if bad > 0 {
		return fmt.Errorf("%d problems in %d tests", bad, len(tests))
	}
	fmt.Printf("%d tests, headers ok\n", len(tests))
	return nil
}

// namedClause is the clause a test's file name starts with: "7.9.4" of
// "tests/ch7/7.9.4-assoc-first.sv", or "" when it has none.
func namedClause(path string) string {
	name := path[strings.LastIndex(path, "/")+1:]
	pre, _, ok := strings.Cut(name, "-")
	if !ok || pre == "" || !strings.ContainsAny(pre[len(pre)-1:], "0123456789") {
		return ""
	}
	return pre
}

// namesCited reports whether a file named for clause pre cites it or one of
// its subclauses, so the name leads to what the test is about.
func namesCited(pre string, clauses []string) bool {
	for _, c := range clauses {
		if c == pre || strings.HasPrefix(c, pre+".") {
			return true
		}
	}
	return false
}
