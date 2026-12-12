// Command lrmsuite runs the LRM test suite (tests/) through every available
// parser and reports where each one disagrees with the standard.
//
//	lrmsuite run      [-tool t,...] [-chapter N] [-v]   run, write results/<tool>.tsv
//	lrmsuite check    [-tool t,...]                      fail if a tool differs from its baseline
//	lrmsuite coverage [-chapter N] [-missing]            clauses with and without a test
//	lrmsuite matrix                                      results/matrix.md from results/*.tsv
//	lrmsuite lint                                        validate every test header
//	lrmsuite clauses  [-v]                               the clause svparse2 cites against the test's
//
// Run it from the lrmsuite directory. A test file starts with comment lines
// "// key: value" (see README.md): lrm (clause, repeatable), expect (pass or
// error), kind (syntax or semantic, for expect: error), top, define.
package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		usage()
	}
	var err error
	switch os.Args[1] {
	case "run":
		err = cmdRun(os.Args[2:], false)
	case "check":
		err = cmdRun(os.Args[2:], true)
	case "coverage":
		err = cmdCoverage(os.Args[2:])
	case "matrix":
		err = cmdMatrix()
	case "lint":
		err = cmdLint()
	case "clauses":
		err = cmdClauses(os.Args[2:])
	default:
		usage()
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "lrmsuite:", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: lrmsuite run|check|coverage|matrix|lint|clauses [flags]")
	os.Exit(2)
}
