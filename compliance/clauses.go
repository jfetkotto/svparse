package main

import (
	"flag"
	"fmt"
	"slices"
	"strings"
)

func init() {
	commands["clauses"] = command{"clauses [-v]", cmdClauses}
	checks = append(checks, check{"lrm", func(cases []*Case, results []*Result, args []string, prune bool) (bool, error) {
		return citedClauses(cases, results, false, prune)
	}})
}

func cmdClauses(args []string) error {
	fs := flag.NewFlagSet("clauses", flag.ContinueOnError)
	verbose := fs.Bool("v", false, "show the message too")
	if err := fs.Parse(args); err != nil {
		return err
	}
	cases, err := loadCases([]string{"lrm"})
	if err != nil {
		return err
	}
	ok, err := citedClauses(cases, runJobs(cases), *verbose, false)
	if err == nil && !ok {
		err = errFailed
	}
	return err
}

// citedClauses compares the clause svparse cites for the error a negative test
// is about with the clauses the test's lrm: header names. A designer looks the
// cited clause up, so citing another one is a fault even when the error itself
// is right. A difference that is meant is listed, with its reason.
func citedClauses(cases []*Case, results []*Result, verbose, prune bool) (bool, error) {
	tests, err := loadTests()
	if err != nil {
		return false, err
	}
	byID := map[string]*Test{}
	for _, t := range tests {
		byID[t.ID] = t
	}
	base, err := readBaseline(clauseBaseline)
	if err != nil {
		return false, err
	}
	compared, agree, listed, bad := 0, 0, 0, 0
	seen := map[[2]string]bool{}
	stale := map[[2]string]bool{}
	for i, c := range cases {
		t := byID[c.ID]
		if t == nil || t.Expect != "error" {
			continue
		}
		var cited []string
		message, ok := "", false
		for _, d := range results[i].Diags {
			if d.Clause == "" || !slices.Contains(diagLines(&Result{Diags: []Diag{d}}, t.Path), d.Line) || !slices.Contains(t.ErrorLines, d.Line) {
				continue
			}
			if message == "" {
				message = d.Message
			}
			for _, x := range strings.Split(d.Clause, ", ") {
				ok = ok || relatedClause(x, t.Clauses)
			}
			if !slices.Contains(cited, d.Clause) {
				cited = append(cited, d.Clause)
			}
		}
		// A clause citation is one line's verdict, so it is its own group.
		key := [2]string{t.ID, "outcome"}
		entry, inBase := base.Entries[key]
		seen[key] = true
		if len(cited) > 0 {
			compared++
		}
		switch {
		case len(cited) == 0 || ok:
			if ok {
				agree++
			}
			if inBase {
				stale[key] = true
				if !prune {
					fmt.Printf("  %s: no longer differs, remove it from %s\n", t.ID, base.Path)
					bad++
				}
			}
		case inBase && entry.Verdict == strings.Join(cited, "; "):
			listed++
		default:
			bad++
			fmt.Printf("  %s: cites %s, the test is about %s\n", t.ID, strings.Join(cited, "; "), strings.Join(t.Clauses, ", "))
			if verbose {
				fmt.Println("      " + message)
			}
		}
	}
	for key := range base.Entries {
		if _, ok := byID[key[0]]; !ok {
			fmt.Printf("  %s names %s, which is not a test\n", base.Path, key[0])
			bad++
		}
	}
	if prune {
		if err := base.remove(stale); err != nil {
			return false, err
		}
	}
	fmt.Printf("clauses  %-14s %5d errors compared: %d agree, %d listed differences, %d problems\n", "lrm", compared, agree, listed, bad)
	return bad == 0, nil
}

// relatedClause reports whether cited is one of clauses, or a clause or
// subclause of one.
func relatedClause(cited string, clauses []string) bool {
	return slices.ContainsFunc(clauses, func(c string) bool {
		return c == cited || strings.HasPrefix(c, cited+".") || strings.HasPrefix(cited, c+".")
	})
}
