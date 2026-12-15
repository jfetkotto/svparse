package parser

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/jfetkotto/svparse/v2/preprocessor"
)

// corpusDir is the vendored sv-tests suite, which the compliance tool checks
// (see ../compliance). The tests here also use it as realistic source.
const corpusDir = "../compliance/suites/sv-tests"

// needCorpus skips a test where the suites are not, as in the released module.
func needCorpus(t testing.TB) {
	t.Helper()
	if _, err := os.Stat("../compliance"); err != nil {
		t.Skip("the compliance suites are not part of the released module")
	}
}

// corpusIncludeResolver resolves an `include path relative to the including
// file's own directory, rooted at corpusDir.
type corpusIncludeResolver struct{}

func (corpusIncludeResolver) Resolve(includedPath, fromFile string) (text, resolvedPath string, err error) {
	resolvedPath = filepath.Join(filepath.Dir(fromFile), includedPath)
	data, err := os.ReadFile(filepath.Join(corpusDir, resolvedPath))
	if err != nil {
		return "", "", err
	}
	return string(data), resolvedPath, nil
}

// parseSource parses src and counts what lexing and parsing report.
func parseSource(path, src string) (any, int) {
	toks, ppErrs := preprocessor.Preprocess(path, src, corpusIncludeResolver{})
	f, errs := Parse(path, toks)
	return f, len(ppErrs) + len(errs)
}
