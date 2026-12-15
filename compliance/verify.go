package main

import (
	"flag"
	"fmt"
	"slices"
	"sort"
	"strings"
)

func init() {
	commands["verify"] = command{"verify [suite|case...]", func(args []string) error { return verify(args, false) }}
	commands["prune"] = command{"prune [suite|case...]", func(args []string) error { return verify(args, true) }}
	commands["explain"] = command{"explain <case>", explain}
}

// A check runs after the cases when the selection holds some of a suite's.
type check struct {
	suite string
	run   func(cases []*Case, results []*Result, args []string, prune bool) (ok bool, err error)
}

var checks []check

// verifyFlags add a suite's flags to verify and prune; onParse runs after.
var (
	verifyFlags []func(*flag.FlagSet)
	onParse     []func()
)

func verify(args []string, prune bool) error {
	fs := flag.NewFlagSet("verify", flag.ContinueOnError)
	for _, add := range verifyFlags {
		add(fs)
	}
	if err := fs.Parse(args); err != nil {
		return err
	}
	for _, f := range onParse {
		f()
	}
	args = fs.Args()
	cases, err := loadCases(args)
	if err != nil {
		return err
	}
	base, err := readBaseline(svparseBaseline)
	if err != nil {
		return err
	}
	results := runJobs(cases)
	verdicts := make([][]string, len(cases))
	for i, c := range cases {
		verdicts[i] = judge(c, results[i])
	}
	ok, err := compare("svparse", base, cases, verdicts, args, prune)
	if err != nil {
		return err
	}
	for _, c := range checks {
		if !slices.ContainsFunc(cases, func(x *Case) bool { return under(x.ID, c.suite) }) {
			continue
		}
		good, err := c.run(cases, results, args, prune)
		if err != nil {
			return err
		}
		ok = ok && good
	}
	if !ok {
		return errFailed
	}
	return nil
}

func judge(c *Case, r *Result) []string {
	switch {
	case r.Crash != "":
		return []string{vCrash}
	case len(r.BadSpans) > 0:
		return []string{vBadSpan}
	}
	return c.Judge(r)
}

// compare holds the verdicts to a baseline, in both directions: a difference
// that is not listed fails, and so does a line that no longer describes one.
func compare(tool string, base *Baseline, cases []*Case, verdicts [][]string, args []string, prune bool) (bool, error) {
	count := map[string]int{}
	differ := map[string]int{}
	seen := map[[2]string]string{}
	ran := map[string]bool{}
	var problems []string
	for i, c := range cases {
		suite, _, _ := strings.Cut(c.ID, "/")
		count[suite]++
		ran[c.ID] = true
		if len(verdicts[i]) > 0 {
			differ[suite]++
		}
		for _, v := range verdicts[i] {
			key := [2]string{c.ID, group(v)}
			seen[key] = v
			e, listed := base.Entries[key]
			switch {
			case neverListed(v):
				problems = append(problems, fmt.Sprintf("%s: %s (see: go run . explain %s)", c.ID, v, c.ID))
			case !listed:
				problems = append(problems, fmt.Sprintf("%s: %s, expected %s\n      baseline line: %s\t%s\tREASON", c.ID, v, c.Expect, c.ID, v))
			case e.Verdict != v:
				problems = append(problems, fmt.Sprintf("%s: %s, the baseline says %s (%s)", c.ID, v, e.Verdict, e.Reason))
			}
		}
	}
	stale := map[[2]string]bool{}
	for key, e := range base.Entries {
		id := key[0]
		suite, _, _ := strings.Cut(id, "/")
		switch {
		case ran[id]:
			if _, ok := seen[key]; !ok {
				stale[key] = true
				if !prune {
					problems = append(problems, fmt.Sprintf("%s: no longer %s, remove it from %s (go run . prune)", id, e.Verdict, base.Path))
				}
			}
		case count[suite] > 0 && (len(args) == 0 || slices.ContainsFunc(args, func(a string) bool { return under(id, a) })):
			problems = append(problems, fmt.Sprintf("%s names %s, which is not a case", base.Path, id))
		case !slices.ContainsFunc(suites, func(s Suite) bool { return s.Name == suite }) && !optionalSuite[suite]:
			problems = append(problems, fmt.Sprintf("%s names %s, of no suite", base.Path, id))
		}
	}
	sort.Strings(problems)
	for _, p := range problems {
		fmt.Println("  " + p)
	}
	names := make([]string, 0, len(count))
	for s := range count {
		names = append(names, s)
	}
	sort.Strings(names)
	for _, s := range names {
		fmt.Printf("%-8s %-14s %5d cases, %d differ\n", tool, s, count[s], differ[s])
	}
	if prune {
		if err := base.remove(stale); err != nil {
			return false, err
		}
		fmt.Printf("removed %d lines from %s\n", len(stale), base.Path)
	}
	return len(problems) == 0, nil
}

// optionalSuite names suites that are only there when asked for.
var optionalSuite = map[string]bool{"sv-tests-full": true}

func explain(args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("usage: explain <case>")
	}
	cases, err := loadCases(args)
	if err != nil {
		return err
	}
	if len(cases) != 1 {
		return fmt.Errorf("%q is %d cases", args[0], len(cases))
	}
	base, err := readBaseline(svparseBaseline)
	if err != nil {
		return err
	}
	c := cases[0]
	r := runJobs(cases)[0]
	fmt.Println("case:    ", c.ID)
	for _, f := range c.Job.Files {
		fmt.Println("file:    ", f)
	}
	fmt.Println("expected:", c.Expect)
	verdicts := judge(c, r)
	if len(verdicts) == 0 {
		verdicts = []string{"ok"}
	}
	fmt.Println("verdict: ", strings.Join(verdicts, "; "))
	for key, e := range base.Entries {
		if key[0] == c.ID {
			fmt.Printf("baseline: %s (%s)\n", e.Verdict, e.Reason)
		}
	}
	if r.Crash != "" {
		fmt.Println(r.Crash)
	}
	for _, d := range r.Diags {
		fmt.Println("  " + d.Text)
	}
	for _, s := range r.BadSpans {
		fmt.Println("  ends before it starts: " + s)
	}
	for _, s := range r.Dropped {
		fmt.Println("  dropped from the tree: " + s)
	}
	for _, s := range r.Accepted {
		fmt.Println("  a stray \")\" accepted after: " + s)
	}
	return nil
}
