package main

import (
	"fmt"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
)

// Verdicts. A case that agrees with its suite has none.
const (
	vFalseReject = "false-reject" // rejects what the suite accepts
	vFalseAccept = "false-accept" // accepts what the suite rejects
	// vWrongLine: rejected as expected, but not on the expected lines, so the
	// objection is to something else.
	vWrongLine    = "wrong-line"
	vParseErrors  = "parse-errors"  // how many errors lexing and parsing report
	vDroppedToken = "dropped-token" // a token lost from the tree or skipped
	// These can never be listed in a baseline.
	vCrash     = "crash"      // panicked, was killed or timed out
	vBadSpan   = "bad-span"   // a declaration ends before it starts
	vWrongTree = "wrong-tree" // differs from the grammar suite's tree
)

func neverListed(v string) bool { return v == vCrash || v == vBadSpan || v == vWrongTree }

// group is what a baseline line is about: a case may differ in each at once.
func group(verdict string) string {
	v, _, _ := strings.Cut(verdict, " ")
	if v == vParseErrors || v == vDroppedToken {
		return v
	}
	return "outcome"
}

// A Case is one thing a suite checks.
type Case struct {
	ID  string // the path under suites/, without ".sv" for slang and grammar
	Job Job
	// Judge compares what was reported with what the suite expects, and
	// returns a verdict for each way they differ, with any detail after it.
	Judge func(*Result) []string
	// Expect says in words what the suite expects, for explain.
	Expect string
}

// A Suite loads the cases of one directory under suites/.
type Suite struct {
	Name string
	Load func() ([]*Case, error)
}

var suites []Suite

// loadCases returns the cases the arguments select, all of them for none. An
// argument is a suite, a case or a directory of cases.
func loadCases(args []string) ([]*Case, error) {
	sort.Slice(suites, func(i, j int) bool { return suites[i].Name < suites[j].Name })
	used := make([]bool, len(args))
	var out []*Case
	for _, s := range suites {
		if len(args) > 0 && !slices.ContainsFunc(args, func(a string) bool { n, _, _ := strings.Cut(a, "/"); return n == s.Name }) {
			continue
		}
		cases, err := s.Load()
		if err != nil {
			return nil, fmt.Errorf("suite %s: %w", s.Name, err)
		}
		if len(cases) == 0 {
			return nil, fmt.Errorf("suite %s has no cases", s.Name)
		}
		for _, c := range cases {
			selected := len(args) == 0
			for i, a := range args {
				if under(c.ID, a) {
					selected, used[i] = true, true
				}
			}
			if selected {
				out = append(out, c)
			}
		}
	}
	for i, a := range args {
		if !used[i] {
			return nil, fmt.Errorf("%q names no suite or case", a)
		}
	}
	return out, nil
}

// under reports whether id is arg or inside it.
func under(id, arg string) bool {
	arg = strings.TrimSuffix(arg, "/")
	return id == arg || strings.HasPrefix(id, arg+"/")
}

func errorf(format string, args ...any) error { return fmt.Errorf(format, args...) }

func itoa(n int) string { return strconv.Itoa(n) }

// errorLines are the lines errors are reported on, written "7", or "t1:7" when
// the case has several files.
func errorLines(r *Result, files []string) []string {
	var out []string
	for _, d := range r.Diags {
		line := strconv.Itoa(d.Line)
		if len(files) > 1 || filepath.Base(d.File) != filepath.Base(files[0]) {
			line = strings.TrimSuffix(filepath.Base(d.File), ".sv") + ":" + line
		}
		out = append(out, line)
	}
	slices.SortFunc(out, compareLines)
	return slices.Compact(out)
}

// compareLines orders "7", "12" and "t1:3" by file and then by number.
func compareLines(a, b string) int {
	split := func(s string) (string, int) {
		file, line := "", s
		if i := strings.LastIndexByte(s, ':'); i >= 0 {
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
