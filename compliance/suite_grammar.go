// The grammar suite: forms from each part of IEEE 1800 Annex A, checked for
// the tree built and not only for the absence of errors. A case in a file
// starts with "//= name"; the expected trees are beside the sources.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/parser"
	"github.com/jfetkotto/svparse/v2/preprocessor"
)

const grammarDir = "suites/grammar"

func init() {
	suites = append(suites, Suite{"grammar", loadGrammar})
	updates["grammar"] = updateGrammar
}

func parseGrammar(file string, r *Result) {
	data, err := os.ReadFile(file)
	if err != nil {
		r.Diags = []Diag{{File: file, Text: err.Error()}}
		return
	}
	var got strings.Builder
	for _, c := range strings.Split(string(data), "//= ")[1:] {
		name, src, _ := strings.Cut(c, "\n")
		toks, ppErrs := preprocessor.Preprocess("g.sv", src, nil)
		f, errs := parser.Parse("g.sv", toks)
		for _, e := range ppErrs {
			r.Diags = append(r.Diags, Diag{File: file, Text: fmt.Sprintf("%s: %d: %s", name, e.Line+1, e.Message)})
		}
		for _, e := range errs {
			r.Diags = append(r.Diags, Diag{File: file, Text: fmt.Sprintf("%s: %d: %s", name, e.Line+1, e.Message)})
		}
		got.WriteString("//= " + name + "\n")
		for _, d := range f.Decls {
			got.WriteString(ast.Dump(d))
		}
		checkSpans(f.Decls, &r.BadSpans)
	}
	r.Tree = got.String()
}

func grammarFiles() ([]string, error) {
	return filepath.Glob(filepath.Join(grammarDir, "*.sv"))
}

func loadGrammar() ([]*Case, error) {
	files, err := grammarFiles()
	if err != nil {
		return nil, err
	}
	var out []*Case
	for _, file := range files {
		golden := strings.TrimSuffix(file, ".sv") + ".tree"
		want, err := os.ReadFile(golden)
		if err != nil {
			return nil, err
		}
		id := "grammar/" + strings.TrimSuffix(filepath.Base(file), ".sv")
		out = append(out, &Case{ID: id, Job: Job{Grammar: file}, Expect: "no errors and the tree in " + golden, Judge: func(r *Result) []string {
			switch {
			case len(r.Diags) > 0:
				return []string{vFalseReject}
			case r.Tree != string(want):
				return []string{vWrongTree}
			}
			return nil
		}})
	}
	return out, nil
}

// updateGrammar rewrites the expected trees; read the difference before
// committing it.
func updateGrammar([]string) error {
	files, err := grammarFiles()
	if err != nil {
		return err
	}
	for _, file := range files {
		r := &Result{}
		parseGrammar(file, r)
		if len(r.Diags) > 0 {
			return errorf("%s does not parse: %s", file, r.Diags[0].Text)
		}
		if err := os.WriteFile(strings.TrimSuffix(file, ".sv")+".tree", []byte(r.Tree), 0o644); err != nil {
			return err
		}
	}
	return nil
}
