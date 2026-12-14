// The lrm suite: our own tests, each tied to clauses of IEEE 1800-2023 by the
// comment lines it starts with.
package main

import (
	"bufio"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

const lrmDir = "suites/lrm"

func init() {
	suites = append(suites, Suite{"lrm", loadLRM})
	commands["lint"] = command{"lint", func([]string) error {
		ok, err := lintHeaders()
		if err == nil && !ok {
			err = errFailed
		}
		return err
	}}
	checks = append(checks, check{"lrm", func([]*Case, []*Result, []string, bool) (bool, error) { return lintHeaders() }})
}

// A Test is the header of one file of the lrm suite.
type Test struct {
	ID      string
	Path    string
	Clauses []string // lrm:
	Expect  string   // "pass" or "error"
	Kind    string   // "syntax" or "semantic" (expect: error only)
	Top     string
	Defines []string
	// ErrorLines (error-line:, expect: error only) are the lines on which the
	// error the test is about may be reported. A tool that rejects the file
	// only elsewhere rejects it for some other reason.
	ErrorLines []int
	Chapter    string   // first directory, without its "ch" prefix
	Repeated   []string // header keys that may appear once but appear again
}

func loadTests() ([]*Test, error) {
	var out []*Test
	err := filepath.WalkDir(lrmDir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		// An .svh file is an include file, not a test.
		if e := filepath.Ext(p); e != ".sv" && e != ".v" {
			return nil
		}
		t, err := readHeader(p)
		if err != nil {
			return err
		}
		out = append(out, t)
		return nil
	})
	return out, err
}

func readHeader(p string) (*Test, error) {
	f, err := os.Open(p)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	rel, err := filepath.Rel(lrmDir, p)
	if err != nil {
		return nil, err
	}
	t := &Test{ID: "lrm/" + filepath.ToSlash(rel), Path: p}
	first, _, _ := strings.Cut(filepath.ToSlash(rel), "/")
	t.Chapter = strings.TrimPrefix(first, "ch")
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
		k, v = strings.TrimSpace(k), strings.TrimSpace(v)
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

func loadLRM() ([]*Case, error) {
	tests, err := loadTests()
	if err != nil {
		return nil, err
	}
	out := make([]*Case, len(tests))
	for i, t := range tests {
		abs, err := filepath.Abs(t.Path)
		if err != nil {
			return nil, err
		}
		job := Job{Files: []string{abs}, Defines: defineMap(t.Defines), Elaborate: true}
		if t.Top != "" {
			job.Tops = []string{t.Top}
		}
		expect := "no errors"
		if t.Expect == "error" {
			expect = fmt.Sprintf("an error on line %v", t.ErrorLines)
		}
		out[i] = &Case{ID: t.ID, Job: job, Expect: expect, Judge: func(r *Result) []string {
			return judgeLRM(t, len(r.Diags) == 0, diagLines(r, abs))
		}}
	}
	return out, nil
}

// judgeLRM compares one tool's answer with a test's header: whether it
// accepted the file, and the lines of the file it reported errors on.
func judgeLRM(t *Test, accepted bool, lines []int) []string {
	switch {
	case t.Expect == "pass" && !accepted:
		return []string{vFalseReject}
	case t.Expect == "error" && accepted:
		return []string{vFalseAccept}
	case t.Expect == "error" && !slices.ContainsFunc(lines, func(l int) bool { return slices.Contains(t.ErrorLines, l) }):
		return []string{vWrongLine}
	}
	return nil
}

func diagLines(r *Result, file string) []int {
	var out []int
	for _, d := range r.Diags {
		if filepath.Base(d.File) == filepath.Base(file) {
			out = append(out, d.Line)
		}
	}
	return out
}

func defineMap(defs []string) map[string]string {
	m := map[string]string{}
	for _, d := range defs {
		name, val, _ := strings.Cut(d, "=")
		m[name] = val
	}
	return m
}

func lintHeaders() (bool, error) {
	tests, err := loadTests()
	if err != nil {
		return false, err
	}
	known, _, err := loadClauses()
	if err != nil {
		return false, err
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
		if pre := namedClause(t.ID); pre != "" && !namesCited(pre, t.Clauses) {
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
			fmt.Printf("  %s: %s\n", t.ID, p)
			bad++
		}
	}
	fmt.Printf("headers  %-14s %5d tests, %d problems\n", "lrm", len(tests), bad)
	return bad == 0, nil
}

// namedClause is the clause a test's file name starts with: "7.9.4" of
// "lrm/ch7/7.9.4-assoc-first.sv", or "" when it has none.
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
	return slices.ContainsFunc(clauses, func(c string) bool { return c == pre || strings.HasPrefix(c, pre+".") })
}
