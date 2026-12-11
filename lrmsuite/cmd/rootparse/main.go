// Command rootparse runs the v0/v1 module's preprocessor and parser over
// files and exits 1 if either reports an error. It exists so the LRM suite
// can treat that module like any other tool.
package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/jfetkotto/svparse/parser"
	"github.com/jfetkotto/svparse/preprocessor"
)

func main() {
	bad := false
	for _, path := range os.Args[1:] {
		src, err := os.ReadFile(path)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		toks, perrs := preprocessor.Preprocess(path, string(src), dirResolver{filepath.Dir(path)})
		for _, e := range perrs {
			fmt.Printf("%s:%d:%d: error: %s\n", e.File, e.Line, e.Character, e.Message)
			bad = true
		}
		_, errs := parser.Parse(path, toks)
		for _, e := range errs {
			fmt.Printf("%s:%d:%d: error: %s\n", e.File, e.Line, e.Character, e.Message)
			bad = true
		}
	}
	if bad {
		os.Exit(1)
	}
}

// dirResolver finds an included file next to the file that includes it.
type dirResolver struct{ dir string }

func (r dirResolver) Resolve(included, _ string) (string, string, error) {
	p := filepath.Join(r.dir, included)
	b, err := os.ReadFile(p)
	return string(b), p, err
}
