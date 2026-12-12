package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
)

const clauseBaseline = "baseline/clauses-cited.txt"

// cmdClauses compares the clause svparse2 cites for the error a negative test
// is about with the clauses the test's lrm: header names. A designer looks the
// cited clause up, so citing another one is a fault even when the error itself
// is right. A difference that is meant is listed, with its reason, in the
// baseline as "path<TAB>cited<TAB>reason".
func cmdClauses(args []string) error {
	fs := flag.NewFlagSet("clauses", flag.ExitOnError)
	verbose := fs.Bool("v", false, "show the message and the header's clauses too")
	fs.Parse(args)

	tests, err := loadTests()
	if err != nil {
		return err
	}
	dir, err := os.MkdirTemp("", "lrmsuite")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	bin := filepath.Join(dir, "svparse2")
	if ok, err := buildGo(dir, "svparse2", "github.com/jfetkotto/svparse/v2/cmd/svparse"); err != nil || !ok {
		return fmt.Errorf("building svparse: %v", err)
	}

	type result struct {
		cited, message string
		compared, ok   bool
	}
	res := make([]result, len(tests))
	var wg sync.WaitGroup
	sem := make(chan struct{}, 8)
	for i, t := range tests {
		if t.Expect != "error" {
			continue
		}
		wg.Add(1)
		sem <- struct{}{}
		go func() {
			defer wg.Done()
			defer func() { <-sem }()
			abs, _ := filepath.Abs(t.Path)
			a := []string{"check", "--format", "json"}
			if t.Top != "" {
				a = append(a, "--top", t.Top)
			}
			for _, d := range t.Defines {
				a = append(a, "-D", d)
			}
			cmd := exec.Command(bin, append(a, abs)...)
			cmd.Dir = filepath.Dir(abs)
			out, _ := cmd.Output() // a rejection exits non-zero
			var ds []struct {
				File, Severity, Message, Clause string
				Line                            int
			}
			if json.Unmarshal(out, &ds) != nil {
				return
			}
			var cited []string
			for _, d := range ds {
				if d.Severity != "error" || filepath.Base(d.File) != filepath.Base(abs) || !slices.Contains(t.ErrorLines, d.Line) || d.Clause == "" {
					continue
				}
				res[i].compared = true
				if res[i].message == "" {
					res[i].message = d.Message
				}
				for _, c := range strings.Split(d.Clause, ", ") {
					if relatedClause(c, t.Clauses) {
						res[i].ok = true
					}
				}
				if !slices.Contains(cited, d.Clause) {
					cited = append(cited, d.Clause)
				}
			}
			res[i].cited = strings.Join(cited, "; ")
		}()
	}
	wg.Wait()

	base, err := readClauseBaseline()
	if err != nil {
		return err
	}
	compared, agree, listed, bad := 0, 0, 0, 0
	for i, t := range tests {
		r := res[i]
		want, inBase := base[t.Path]
		delete(base, t.Path)
		if r.compared {
			compared++
		}
		switch {
		case r.compared && r.ok, !r.compared:
			if r.ok {
				agree++
			}
			if inBase {
				fmt.Printf("  %s: no longer differs, remove it from %s\n", t.Path, clauseBaseline)
				bad++
			}
		case inBase && want == r.cited:
			listed++
		default:
			bad++
			fmt.Printf("  %s: cites %s, the test is about %s\n", t.Path, r.cited, strings.Join(t.Clauses, ", "))
			if *verbose {
				fmt.Printf("      %s\n", r.message)
			}
		}
	}
	for p := range base {
		fmt.Printf("  %s names %s, which is not a test\n", clauseBaseline, p)
		bad++
	}
	fmt.Printf("%d errors compared: %d agree, %d listed differences, %d problems\n", compared, agree, listed, bad)
	if bad > 0 {
		return errors.New("cited clauses differ from the tests")
	}
	return nil
}

// relatedClause reports whether cited is one of clauses, or a clause or
// subclause of one.
func relatedClause(cited string, clauses []string) bool {
	return slices.ContainsFunc(clauses, func(c string) bool {
		return c == cited || strings.HasPrefix(c, cited+".") || strings.HasPrefix(cited, c+".")
	})
}

func readClauseBaseline() (map[string]string, error) {
	f, err := os.Open(clauseBaseline)
	if errors.Is(err, os.ErrNotExist) {
		return map[string]string{}, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	base := map[string]string{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		l := sc.Text()
		if l == "" || strings.HasPrefix(l, "#") {
			continue
		}
		f := strings.Split(l, "\t")
		if len(f) < 3 || strings.TrimSpace(f[2]) == "" {
			return nil, fmt.Errorf("%s: line has no reason: %s", clauseBaseline, l)
		}
		base[f[0]] = f[1]
	}
	return base, sc.Err()
}
